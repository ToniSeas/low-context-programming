// Runs a finished program like its users do, and prints the names of the checks that fail as JSON.
// go run check.go <folder of the program> <number of requests made so far>
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

const program = "/tmp/expenses-to-check"
const dinner = "add Ana 30.00 Dinner Ana Ben Cem"

// What the program of the first request saved.
const firstFile = `[{"payer": "Ana", "cents": 3000, "what": "Dinner", "for": ["Ana", "Ben", "Cem"]},
	{"payer": "Ben", "cents": 1000, "what": "Taxi", "for": ["Cem", "Ana", "Ben"]}]`

type check struct {
	since, until int
	name         string
	saved        string
	commands     []string
	expected     string // the lines that the last command writes
}

var checks = []check{
	{1, 9, "the list shows an expense", "", []string{dinner, "list"}, "1. Ana paid 30.00 for Dinner (Ana, Ben, Cem)"},
	{1, 9, "the list keeps the order", "", []string{dinner, "add Ben 5 Bread Ben Ana", "list"}, "1. Ana paid 30.00 for Dinner (Ana, Ben, Cem)|2. Ben paid 5.00 for Bread (Ben, Ana)"},
	{1, 9, "a person who pays is owed the others' shares", "", []string{dinner, "balance"}, "Ana +20.00|Ben -10.00|Cem -10.00"},
	{1, 9, "a payer who doesn't share is owed everything", "", []string{"add Ana 12.50 Gift Ben", "balance"}, "Ana +12.50|Ben -12.50"},
	{1, 9, "somebody who is even has zero", "", []string{"add Ana 10 A Ben", "add Ben 10 B Ana", "balance"}, "Ana 0.00|Ben 0.00"},
	{1, 9, "less than a euro is written with its zero", "", []string{"add Ana 0.10 Gum Ana Ben", "balance"}, "Ana +0.05|Ben -0.05"},
	{1, 3, "a cent left over goes to the first person", "", []string{"add Ana 10.00 Taxi Ben Cem Ana", "balance"}, "Ana +6.67|Ben -3.34|Cem -3.33"},
	{1, 3, "two cents left over go to the first two", "", []string{"add Ana 0.05 Gum Ben Cem Ana", "balance"}, "Ana +0.04|Ben -0.02|Cem -0.02"},
	{2, 9, "a person can take two parts", "", []string{"add Ana 90.00 Flat Ana Ben:2", "balance"}, "Ana +60.00|Ben -60.00"},
	{2, 9, "the list shows the parts", "", []string{"add Ana 90.00 Flat Ana Ben:2", "list"}, "1. Ana paid 90.00 for Flat (Ana, Ben:2)"},
	{2, 3, "a cent left over between parts goes to the first person", "", []string{"add Ben 1.00 Gum Ana Ben:2", "balance"}, "Ana -0.34|Ben +0.34"},
	{2, 9, "a removed expense is gone and the others keep their numbers", "", []string{dinner, "add Ben 5 Bread Ben", "add Cem 6 Tea Cem", "remove 2", "list"}, "1. Ana paid 30.00 for Dinner (Ana, Ben, Cem)|3. Cem paid 6.00 for Tea (Cem)"},
	{2, 9, "a removed number isn't used again", "", []string{dinner, "add Ben 5 Bread Ben", "remove 2", "add Cem 6 Tea Cem", "list"}, "1. Ana paid 30.00 for Dinner (Ana, Ben, Cem)|3. Cem paid 6.00 for Tea (Cem)"},
	{2, 9, "a removed expense doesn't count", "", []string{dinner, "add Ben 5 Bread Ana", "remove 1", "balance"}, "Ana -5.00|Ben +5.00"},
	{2, 9, "expenses saved by the first version are listed", firstFile, []string{"list"}, "1. Ana paid 30.00 for Dinner (Ana, Ben, Cem)|2. Ben paid 10.00 for Taxi (Cem, Ana, Ben)"},
	{2, 3, "expenses saved by the first version count", firstFile, []string{"balance"}, "Ana +16.67|Ben -3.33|Cem -13.34"},
	{2, 9, "a file of the first version can be extended", firstFile, []string{"add Cem 6 Tea Cem:3", "remove 1", "list"}, "2. Ben paid 10.00 for Taxi (Cem, Ana, Ben)|3. Cem paid 6.00 for Tea (Cem:3)"},
	{3, 9, "the largest debt pays the largest credit first", "", []string{"add Ana 40 A Cem:3 Ben", "add Dan 15 D Ben", "settle"}, "Cem pays Ana 30.00|Ben pays Dan 15.00|Ben pays Ana 10.00"},
	{3, 9, "with equal debts the alphabet decides", "", []string{dinner, "settle"}, "Ben pays Ana 10.00|Cem pays Ana 10.00"},
	{3, 9, "with equal credits the alphabet decides", "", []string{"add Cem 10 C Dan", "add Ben 10 B Dan", "settle"}, "Dan pays Ben 10.00|Dan pays Cem 10.00"},
	{3, 9, "nobody owes anything", "", []string{"add Ana 10 A Ben", "add Ben 10 B Ana", "settle"}, "Everybody is even"},
	{3, 9, "without expenses everybody is even", "", []string{"settle"}, "Everybody is even"},
	{4, 9, "cents left over go to the payer", "", []string{"add Ana 0.05 Gum Ben Cem Ana", "balance"}, "Ana +0.02|Ben -0.01|Cem -0.01"},
	{4, 9, "cents left over go to the payer in saved expenses", firstFile, []string{"balance"}, "Ana +16.67|Ben -3.34|Cem -13.33"},
	{4, 9, "without the payer the first person gets the cent", "", []string{"add Ana 10.00 Taxi Ben Cem Dan", "balance"}, "Ana +10.00|Ben -3.34|Cem -3.33|Dan -3.33"},
}

// Each of these has to be refused.
var mistakes = map[string]int{
	"add Ana ten Dinner Ana": 1, "add Ana 30.00 Dinner": 1, "dance": 1,
	"add Ana 30.00 Dinner Ben:two": 2, "remove 7": 2, "remove one": 2,
}

func main() {
	done, _ := strconv.Atoi(os.Args[2])
	build := exec.Command("go", "build", "-o", program, ".")
	build.Dir = os.Args[1]
	if message, err := build.CombinedOutput(); err != nil {
		report([]string{"it builds: " + string(message)})
		return
	}
	failed := []string{}
	for _, c := range checks {
		if c.since <= done && done <= c.until && !passes(c, done) {
			failed = append(failed, c.name)
		}
	}
	for command, since := range mistakes {
		if since <= done && !refuses(command) {
			failed = append(failed, "refuses: "+command)
		}
	}
	report(failed)
}

func report(failed []string) {
	text, _ := json.Marshal(failed)
	fmt.Println(string(text))
}

func passes(c check, done int) bool {
	folder := newFolder(c.saved)
	defer os.RemoveAll(folder)
	output := ""
	for _, command := range c.commands {
		var code int
		if output, code = run(folder, command); code != 0 {
			return false
		}
	}
	expected := strings.ReplaceAll(c.expected, "|", "\n")
	if done >= 4 {
		expected = regexp.MustCompile(`\d+\.\d\d`).ReplaceAllString(expected, "€$0")
	}
	return output == expected
}

func refuses(command string) bool {
	folder := newFolder("")
	defer os.RemoveAll(folder)
	run(folder, dinner)
	before := saved(folder)
	_, code := run(folder, command)
	return code == 1 && reflect.DeepEqual(before, saved(folder))
}

func newFolder(content string) string {
	folder, _ := os.MkdirTemp("", "check")
	if content != "" {
		os.WriteFile(filepath.Join(folder, "expenses.json"), []byte(content), 0o644)
	}
	return folder
}

func saved(folder string) string {
	content, _ := os.ReadFile(filepath.Join(folder, "expenses.json"))
	return string(content)
}

func run(folder, command string) (string, int) {
	process := exec.Command(program, strings.Fields(command)...)
	process.Dir = folder
	output, _ := process.Output()
	return strings.TrimSpace(string(output)), process.ProcessState.ExitCode()
}

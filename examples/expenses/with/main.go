// The program is in commands; see README.md.
package main

import (
	"os"

	"expenses/commands"
)

func main() {
	os.Exit(commands.Run(os.Args[1:], os.Stdout, os.Stderr))
}

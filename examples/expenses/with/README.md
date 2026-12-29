# expenses

A command-line program for friends who share costs. It needs Go 1.25 and only the standard library.

    go build -o expenses .
    ./expenses add Ana 30.00 Dinner Ana Ben Cem
    ./expenses add Ana 90.00 Flat Ana Ben:2
    ./expenses list
    ./expenses balance
    ./expenses settle
    ./expenses remove 2

`Ben:2` means that Ben takes two parts of the expense; a person without a number takes one. `settle` says who pays whom to get even; it records no payment. `remove` takes the number that `list` shows; the other expenses keep theirs.

The expenses are saved in `expenses.json` in the current folder. All tests: `go test ./...`

## Modules

- `cli/`: the commands, and the words the program prints.
- `ledger/`: what a valid expense is, how it is shared, the balances, and who pays whom.
- `money/`: amounts as text and as cents.
- `store/`: reading and writing `expenses.json`.

`main.go`, `go.mod` and `.gitignore` are outside the modules because Go and Git need them there.

## Where to go to change

- a command or an output line: `cli/`
- how `NAME:PARTS` is typed and shown: `cli/person.go`
- which names, descriptions, parts or expenses are accepted, or how costs are split or settled: `ledger/`
- how amounts are written or read, or their limit: `money/`
- the saved file: `store/` (the field names are on `ledger.Expense` and on `record` in `store/`; files already saved must keep working)

## Left out on purpose

- There is no command to change an expense or to bring back a removed one. A removed expense stays in the file, marked `"removed":true`.
- A version from before parts and `remove` calls a file that uses them damaged, and leaves it as it is.
- An earlier version accepted names such as `Ben:2`. They stay names; to name such a person again, write `Ben:2:1`. `list` shows such a name like parts.
- `ana` and `Ana` are two people.
- Balances, and equal amounts in `settle`, are ordered without regard to case, but accented letters come after `z`.
- `settle` follows its simple rule even where another choice would need fewer payments.
- `add` and `remove` do not wait for another one that is running: they stop with an error. If a crash leaves `expenses.json.lock` behind, delete it.

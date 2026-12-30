# expenses

Keeps the costs that a group of friends share, in `expenses.json` in the current folder.

    go build -o expenses .
    ./expenses add Ana 30.00 Dinner Ana Ben Cem    # payer, amount, what, who shares
    ./expenses add Ana 90.00 Flat Ana Ben:2        # Ben takes two parts, so owes €60.00
    ./expenses remove 2                            # the number that list shows
    ./expenses list
    ./expenses balance
    ./expenses settle                              # who pays whom to get even

`go test ./...` runs every test.

## Modules

- `main.go`: the commands and what they write.
- `money/`: amounts as text and as cents.
- `expense/`: what a valid expense is, and the balances.
- `book/`: the saved file, `expenses.json`.
- `settle/`: who pays whom to get even.

## Where to change

- A command, how persons and parts are written, or the output: `main.go`.
- How amounts are read or written: `money/`.
- Who pays whom to get even: `settle/`.
- Which expenses are accepted, how costs are shared, the order of persons: `expense/`.
- The file, its format and how it is saved: `book/`.

## Rules for input

- An amount is digits with at most two decimals after a point (`30`, `30.5`, `30.00`), above 0 and at most 1000000000.00. It is typed without `€`, which the program puts before every amount it writes.
- Names and descriptions aren't empty, don't start or end with a space, and have no line breaks or other control characters.
- A person shares an expense once. The payer doesn't have to share it.
- `Ben:2` is Ben with 2 parts; without `:` it is 1 part, and at most 1000000. What follows the last `:` must be the parts, so a person named `Dr:Who` is added as `Dr:Who:1`. A payer is only a name.
- Each person owes their parts of the amount, rounded down. The cents left over all go to the payer; if the payer doesn't share the expense, one each to the first named. This also counts for expenses saved by an earlier version.
- A removed number is never used again. The removed expense stays in `expenses.json`, marked `"removed": true`; deleting that mark by hand brings it back.
- A file edited by hand must follow the same rules and have no other fields, or every command stops with an error and leaves it alone.

## Left out on purpose

- `Ana` and `ana` are two persons.
- The alphabetical order ignores case and the accents of Latin letters (`Émile` comes before `Eva`). It doesn't follow the rules of one language, such as Swedish putting `Å` after `Z`.
- A person saved by an earlier version with a name such as `Ben:2` keeps that name with 1 part, though `list` writes it like Ben with 2 parts.
- An earlier version of the program reads the file until it holds a removed expense or other parts than 1; then it calls it damaged and leaves it alone. Where it reads it, it can give the left cents to others.
- While one program saves, `expenses.json.lock` exists. If a program is killed at that moment, the file stays; the next `add` or `remove` says to delete it.

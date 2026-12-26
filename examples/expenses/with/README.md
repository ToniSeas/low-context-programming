# expenses

A command-line program for friends who share costs.

```
go build -o expenses .
./expenses add Ana 30.00 Dinner Ana Ben Cem
./expenses list
./expenses balance
./expenses settle                          # who pays whom to get even
./expenses add Ana 90.00 Flat Ana Ben:2    # Ben takes two parts, Ana one
./expenses remove 2                        # the number that list shows
```

It reads and writes `expenses.json` in the current folder. `go test ./...` runs every test.

## Modules

| Folder | What it is for |
|---|---|
| `commands` | The command line: arguments, output lines, errors |
| `ledger` | What a valid expense is, and who owes what |
| `money` | Amounts in cents: reading and writing them |
| `savedfile` | `expenses.json`: its format, and writing it safely |

`main.go` only starts `commands`. It is outside a folder because `go build .` needs it here.

## Usual changes

| Change | Where |
|---|---|
| A new command, or other output lines | `commands` |
| Other rules for a valid expense or for sharing | `ledger` |
| A new field of an expense | `ledger`, `savedfile/format.go`, `commands` |
| Other ways to write an amount | `money` |

Files saved by earlier versions must stay readable.

## Choices

- An amount is digits with up to two decimals, such as `30`, `30.5` or `30.00`, and more than 0.
- A name has no comma and no space around it, and is named once in an expense.
- Put a `what` or a name of several words in quotes: `"Pizza night"`.
- `add` and `remove` write nothing when they work.
- `Ben:2` is Ben with two parts; `Ben` is one part.
- Cents that can't be shared all go to the payer who shares the expense. If the payer doesn't, they go to the first persons named, one each. Parts don't matter for this. It holds for saved expenses too, as balances are not saved.
- The program writes amounts in euros, as `€30.00`, `+€20.00` and `-€10.00`. Type them without `€`.
- In `add`, what follows the last colon of a person is the parts. A saved person whose name has a colon, such as `Room:2`, is written with them: `Room:2:1`.
- A removed expense is deleted from the file, and `null` keeps its place, so that no number changes or comes back. It can't be undone.
- Alphabetical order ignores upper and lower case, and accents on Latin letters: `Émil` comes before `Zoe`.

## Left out

- `settle` follows its rule, which doesn't always give the fewest payments.
- `Ana` and `ana` are two persons.
- Alphabetical order doesn't follow one language. In Swedish, `Åsa` would come after `Zoe`. Other scripts sort by character code.
- Without quotes, `Pizza night` saves `night` as a person, which the program can't tell apart.
- There is no command to correct an expense. Remove it and add it again, which gives it a new number.
- The payer takes no parts: `add Ana:2 ...` names a payer called `Ana:2`.
- A saved name such as `Room:2` is listed like `Room` with two parts.
- An earlier version of the program refuses a file that has parts or a removed expense, and leaves it as it is.
- An `add` or `remove` that is killed leaves `expenses.json.lock`. The next one says to delete it.
- Two computers that write to copies of the file, as synced folders do, are not merged.

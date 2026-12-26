# Requests

Each request goes to a new session, with the environment after it.

## Environment

It is a Go 1.25 program in this folder, with only the standard library. `go build -o expenses .` has to build it. There is no network, and nobody can answer questions.

## Request 1

Make a command-line program `expenses` for a group of friends who share costs.

- `expenses add Ana 30.00 Dinner Ana Ben Cem` saves that Ana paid 30.00 for the dinner, shared equally by Ana, Ben and Cem.
- `expenses list` writes one line for each expense, in the order they were added, such as `1. Ana paid 30.00 for Dinner (Ana, Ben, Cem)`.
- `expenses balance` writes one line for each person, in alphabetical order, such as `Ana +20.00`, `Ben -10.00` or `Cem 0.00`.
- Cents that can't be shared equally go one each to the first persons named. All balances together are always zero.
- The expenses are saved in `expenses.json` in the current folder, as a list such as `[{"payer": "Ana", "cents": 3000, "what": "Dinner", "for": ["Ana", "Ben", "Cem"]}]`.
- When something is wrong, such as an amount that isn't a number, the program says so on stderr and ends with code 1, and the file stays as it was.

## Request 2

Not everybody takes the same part of an expense. `expenses add Ana 90.00 Flat Ana Ben:2` means that Ben takes two parts and Ana one, so Ben owes 60.00. The list shows it as `(Ana, Ben:2)`. Cents left over go as before.

`expenses remove 2` removes the expense with the number 2. The others keep their numbers, and a removed number isn't used again.

We already use the program, so the expenses that we saved have to keep working.

## Request 3

`expenses settle` tells us how to get even, with lines such as `Ben pays Ana 10.00`. The person who owes the most pays the person who is owed the most, as much as possible, and so on until nobody owes anything. With equal amounts, the first in the alphabet comes first. When nobody owes anything, it writes `Everybody is even`. It changes nothing in the file.

## Request 4

Two changes. Every amount that the program writes gets the euro sign: `€30.00`, and in the balance `+€20.00`, `-€10.00` and `€0.00`. And the cents that can't be shared equally all go to the person who paid, also in the expenses that we already have. If that person doesn't share the expense, they go as before.

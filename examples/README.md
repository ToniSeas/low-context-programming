# Examples

Two small programs, each made twice from the same requests by the same AI: once with [LCP](../LCP.md) and once with nothing. In both, the later requests change what the earlier ones asked for, because that is where a program shows how easy it is to change.

| Example | What it is | Made with |
|---|---|---|
| [expenses](expenses/requests.md) | A command-line program for friends who share costs, with saved data that has to survive the changes | Go |
| [website](website/requests.md) | The site of a bakery in two languages, with an order form | Astro, TypeScript |

They have little in common, on purpose. LCP doesn't know any technology, and the page was the same for both.

## See for yourself

Read `without/` and `with/` of an example side by side. A good exercise: find every place to change if the discount of the bakery becomes 20 %, first in one, then in the other.

To run the checks and the programs' own tests, you need only Docker:

```bash
cd examples/expenses     # or examples/website
docker build -t lcp-expenses .
docker run --rm --network none lcp-expenses
```

## How they were made

- Each request went to a new session of Claude Code 2.1.358 with the model `claude-sonnet-5-6`, which remembered nothing of the session before. No plugins and no personal settings were loaded.
- The only difference between the two groups is the file `AGENTS.md` with the page.
- Every program was made three times. `without/` and `with/` are the first try of each group, chosen before anybody saw them, and they are as the AI left them. `results.json` has the numbers of all three.
- The checks in `check.go` and `check.mjs` were written from the requests, before the first try. No session read them. Their folder is hidden from the sessions, but it wasn't yet when the programs without LCP were made. One check was wrong: it took the English title of a news post for an English opening day. It was corrected, and all sites were checked again.
- Nobody answered the AI. With LCP it asks you to confirm its list of behaviours, and here it had to go on alone.

What you can repeat, and what you can't:

| Part | Repeatable |
|---|---|
| The checks and the programs' own tests | Yes, with only Docker. The images of the containers are fixed to one exact version |
| The measures | Yes, from the finished programs, with the tools in [measuring/](../CONTRIBUTING.md#changing-the-page) |
| Making the programs | The same way, but not the same programs: an AI never writes one twice. It needs an AI that costs money, and it runs outside the container, because it needs your login and the network. The commands that it gives run inside, without network |

`results.json` says for each session which version of the agent and which model made it.

## What is measured

| Measure | How |
|---|---|
| Checks that fail | The hidden checks, on the finished program |
| Breaks that its own tests miss | The finished program is broken in up to 20 places, one at a time: a `<` becomes `<=`, a number changes. Of the breaks that the hidden checks notice, how many do the program's own tests not notice? |
| Lines to read for the last change | All lines in the code files that the last request changed, because a person has to open them. The tests don't count here. With the changed tests, the averages are 633 lines without LCP and 481 with it in Go, and 271 with and without it on the website |
| Code in functions with over 10 branches | Counted by [lizard](https://github.com/terryyin/lizard), which doesn't read the `.astro` files |
| Cost of the AI | What the four sessions cost, in the prices of the interface for programs |
| Characters that the AI looked at | The text that its tools gave it and its subagents, such as files and the output of commands |
| Lines of code | Lines that aren't empty, without tests |

## What this doesn't show

- **Big programs and long lives.** These have a few hundred lines and four requests.
- **Time.** It isn't in the results, because it depends on the computer and on how busy the AI service is.
- **People.** Lines to read stand in for the effort of a person. Nobody was timed.
- **Other models.** Only one was tried.
- **Certainty.** Three tries for each group show large differences and miss small ones.

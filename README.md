# Low-context programming

One page of rules for software that a person can still understand, whoever wrote it: a person, an AI, or both together.

Your AI can hold a whole codebase in its context. You can hold [about four things](https://journals.sagepub.com/doi/abs/10.1177/0963721409359277) in yours. Low-context programming (LCP) is for the one with four. Everybody who works on the software follows the same page: you when you write by yourself, and an AI when it helps you.

> [!NOTE]
> This project is research. I'm trying to prove that what I call low-context programming makes sense, at least for someone like me, who wants a balance between what an AI makes and what a person makes. If you only want the final result, and an AI will keep maintaining it, LCP is probably not a good fit for you: it costs more, and [so far](#does-it-work) it hasn't made later changes cheaper for the AI.

## Why

I like standards and good practices. So it hurts to open a project that was generated with AI. It often works, and it's a mess: the same rule in three places, folders that say nothing, tests for things that can't happen, and an evening of reading before a small change. The AI doesn't mind. It reads everything again tomorrow, without getting tired and without remembering today. The person who maintains the project does mind.

I don't want to write everything by hand again, and I don't want to maintain that mess either. LCP is the balance I was looking for: whoever writes, what is left behind is made for people.

Nothing in it is new, on purpose. LCP takes practices that were proven long before generative AI and fits them on [one page](LCP.md) that people and AI follow alike, and that you can read in ten minutes:

| Practice | In LCP |
|---|---|
| Single responsibility, information hiding | A module is one job in one folder, and others use only its interface (rules 1 and 2) |
| Modules inside modules | A large module is made of smaller ones, so each level is a short list (rule 3) |
| Package by feature | Folders say what the project does, and each has its code, tests and texts, in the usual structure of what the project is built with (rule 4) |
| Behaviour-driven development, test-driven development, design by contract | The names of its tests say what a module does. A list of behaviours comes before the code (rules 5 to 7) |
| Refactoring first | Tidy, then change, then remove what became obsolete (rule 8) |
| YAGNI | Nothing for a case that nobody can cause (rule 10) |
| KISS, Clean Code | The simplest code that does the job, in small functions with names that say it (rules 13 to 16) |
| DRY | Each fact is written in one place (rule 18) |
| Strangler fig | An existing project moves one module at a time |

[SOURCES.md](SOURCES.md) has the source of every rule, and also what speaks against LCP.

## Does it work?

The same AI got the same requests, with LCP and without it, three times each. There are two small programs, a command-line program in Go and a website in Astro, and four requests for each. The later ones change what the earlier ones asked for. You can [read them side by side and run them](examples/README.md).

| Average | expenses, without | expenses, with | website, without | website, with | Result |
| --- | --- | --- | --- | --- | --- |
| Checks that fail | 0.0 | 0.0 | 0.0 | 0.0 | no difference (chance 1.00) |
| Breaks that its own tests miss | 4% | 2% | 39% | 5% | no difference (chance 0.26) |
| Lines to read for the last change, without tests | 427 | 198 | 148 | 126 | better (chance 0.03) |
| Code in functions with over 10 branches | 18% | 5% | 0% | 0% | better (chance 0.10) |
| Cost of the AI | $0.70 | $1.81 | $1.21 | $1.71 | worse (chance 0.01) |
| Characters that the AI looked at | 99,362 | 235,525 | 120,186 | 178,631 | worse (chance 0.01) |
| Lines of code, without tests | 427 | 558 | 402 | 490 | worse (chance 0.01) |

Less is better in every row, and the result is that of LCP. The chance says how often such a difference appears when the programs are shuffled between the two groups.

**What you get**

- Less code to read, when the program gives the AI a reason to make a heap. In Go, the version without LCP is one file with everything, and you open all of it for every change. With LCP you open less than half as much code, and 14 % less if you also read the tests.
- Functions that fit in your head. In Go, 5 % of the code is in very complex functions, and without LCP 18 %.
- Fewer places to forget. In the published website with LCP, the discount is written in one file, and its sentences take it from there. Without LCP it is also in four sentences. The opening hours are written once with LCP, and without it once for each language.
- Perhaps tests that notice more. On the website, the tests missed 39 % of the mistakes that were put in on purpose, and with LCP 5 %. But one of the three sites without LCP missed none, so this can still be chance.
- A first page that says where to go for each usual change, and often what was left out.

**What you pay**

- More money: 2.6 times as much in Go and 1.4 times on the website. You also wait longer.
- More code: 31 % more in Go and 22 % more on the website, in more files. A strict AI also covers more cases than you may want in a small tool.
- Many more tests: 2.5 times as many lines in Go, and almost seven times on the website.
- Your attention before the code. The list of behaviours only helps if you read it.

**What it didn't change**

- Whether the program works. Without LCP, all programs passed the hidden checks too.
- How much of the website you read for a change: 126 lines of code instead of 148. If you also read the tests, it is more with LCP, 241 lines instead of 192. The site was already well divided without LCP, because Astro asks for small files, and nothing in it was complex.
- The price of a later change. I hoped that LCP would cost more at the beginning and save money afterwards. In Go, the extra does get smaller, from 4.4 times for the first request to 1.8 for the fourth. On the website it stays at 1.4. No later change was cheaper than without LCP. An AI doesn't mind the mess.

So LCP isn't worth it for a script that you throw away next week. It is for what somebody still has to understand next year. That is also the part that isn't shown yet: these are small programs with four changes, one AI model and no people with a stopwatch. If you try it on something bigger, [tell me](https://github.com/ToniSeas/low-context-programming/issues), also when it went badly.

## Use it

LCP says how software is divided, tested and changed. Your language, your commands and your taste aren't in it. So it stays in a file of its own that you never edit, and your own rules stay in yours.

### 1. Get the page

In the main folder of your project:

```bash
curl -fsSLo LCP.md https://raw.githubusercontent.com/ToniSeas/low-context-programming/v2.1.0/LCP.md
```

In PowerShell on Windows:

```powershell
irm https://raw.githubusercontent.com/ToniSeas/low-context-programming/v2.1.0/LCP.md -OutFile LCP.md
```

Commit it. To update, run the same command with the new version and read the diff. Nothing changes until you do that, and your own rules aren't touched.

### 2. Read it, and have your AI read it

Without an AI, that's all: read the page once, and keep it open for your first changes. The list of behaviours before the code is then a note to yourself, or a question to whoever the software is for.

An AI needs the page in its context from the start of each session, also after a long one was compacted, and in its subagents. How to do that is up to you: use what your coding agent recommends for instructions that always apply. Its documentation calls them rules, instructions or memory.

To check it, ask in a new session, and again after a long one was compacted:

> Without opening any file: what does rule 13 of LCP say?

### 3. Write your own rules beside it

What LCP leaves open goes in your own file, and so do your exceptions. This is also the place for the structure you want, if it isn't the usual one. The rules have numbers, so an exception can name the one it changes:

```markdown
# Rules of this project

Where these rules and LCP differ, these win.

- Python 3.14. `uv run pytest` runs every test, and `ruff format` decides the style.
- LCP rule 4: all tests are in `tests/`, not beside the code.
- LCP rule 6: don't wait for my confirmation when a change is under ten lines.
```

Don't write again what LCP already says. Two texts about the same thing drift apart, and who reads both can follow either one.

### Other ways to use it

| You have | Do this |
|---|---|
| A project that already exists | The same three steps. Nothing has to be converted: the first page gets a list of the old code, new features go in modules, and you decide what else moves, one module at a time |
| Your own set of rules, or a plugin | Make LCP its core: ship the page as it is, load it before your own rules at the start of each session, after the context is compacted and in each subagent, and say in your rules that they are more specific |
| A technology with its own ways, such as a game engine | Write a second page that says what a module, an interface and a test are there. LCP doesn't change |
| Only one rule that you like | Take it. The license doesn't ask for anything |

### What you'll notice

1. **Before the code** there is a list of behaviours, each with an example and its result. An AI gives it to you and waits. This is the part to read slowly. Correct it, then confirm it. Without an AI, you write it yourself, and it finds the questions before the code does.
2. **Then** each behaviour gets a test, and after it the code.
3. **Afterwards**, the names of the tests say what the program does, and the first page of the project says where to go for the usual changes.

## What is in this repository

| Place | What it is for |
|---|---|
| [LCP.md](LCP.md) | The page. `examples/*/with/` have the copy that they were made with, and a test compares them |
| [AGENTS.md](AGENTS.md) | The rules of this repository, beside the page. It is also an example of how to use it |
| [SOURCES.md](SOURCES.md) | Who defined each rule, and what speaks against it |
| [examples/](examples/README.md) | The programs made with and without LCP, their hidden checks and their results |
| [measuring/](measuring/README.md) | Makes the programs of the examples, measures them and compares two pages |

To change a rule, publish a version or add an example, see [CONTRIBUTING.md](CONTRIBUTING.md).

## How this was made

LCP is an experiment, built on practices that others proved long ago. It started with what went wrong in my own projects, and every rule had to have a known source or earn its place in a test. What didn't help was left out.

I made it the way it recommends: I decided, and an AI, Claude, helped me with the research, the writing and the tests. Claude also made the example programs, in separate sessions that knew nothing about this project. You can [run them yourself](examples/README.md).

## Maintainer

[Toni Seas](https://github.com/ToniSeas)

## Contributing

Questions, ideas and results that contradict these are welcome in the [issues](https://github.com/ToniSeas/low-context-programming/issues). A change of the page has to show that it makes LCP better, and [CONTRIBUTING.md](CONTRIBUTING.md) says how that is measured.

## License

[MIT No Attribution](LICENSE). Copy the page into your projects, change it, and you don't have to mention me.

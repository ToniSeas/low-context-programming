# Low-context programming

One page of rules for software that a person can still understand after an AI has written it.

Your AI can hold a whole codebase in its context. You can hold [about four things](https://journals.sagepub.com/doi/abs/10.1177/0963721409359277) in yours. Low-context programming (LCP) is for the one with four.

## Why

I like standards and good practices. So it hurts to open a project that was generated with AI. It often works, and it's a mess: the same rule in three places, folders that say nothing, tests for things that can't happen, and an evening of reading before a small change. The AI doesn't mind. It reads everything again tomorrow, without getting tired and without remembering today. The person who maintains the project does mind.

I don't want to write everything by hand again, and I don't want to maintain that mess either. LCP is the balance I was looking for: the AI writes, and what it leaves behind is made for people.

Nothing in it is new, on purpose. LCP takes practices that were proven long before generative AI and fits them on [one page](LCP.md) that an AI follows and a person can read in ten minutes:

| Practice | In LCP |
|---|---|
| Single responsibility, information hiding | A module is one job in one folder, and others use only its interface (rules 1 to 3) |
| Package by feature | Folders say what the project does, and each has its code, tests and texts (rule 4) |
| Behaviour-driven development, test-driven development, design by contract | You read what a module does in the names of its tests. You confirm a list of behaviours before the code is written (rules 5 to 7) |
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
| Breaks that its own tests miss | 2% | 2% | 21% | 3% | no difference (chance 0.16) |
| Lines to read for the last change, without tests | 430 | 215 | 155 | 141 | better (chance 0.03) |
| Code in functions with over 10 branches | 23% | 3% | 0% | 0% | better (chance 0.10) |
| Cost of the AI | $0.76 | $2.05 | $1.23 | $2.14 | worse (chance 0.01) |
| Characters that the AI looked at | 97,595 | 276,775 | 126,902 | 257,741 | worse (chance 0.01) |
| Lines of code, without tests | 430 | 623 | 404 | 508 | worse (chance 0.01) |

Less is better in every row, and the result is that of LCP. The chance says how often such a difference appears when the programs are shuffled between the two groups.

**What you get**

- Less code to read, when the program gives the AI a reason to make a heap. In Go, the version without LCP is one file with everything, and you open all of it for every change. With LCP you open half as much code.
- Functions that fit in your head. In Go, 3 % of the code is in very complex functions, and without LCP 23 %.
- Fewer places to forget. In the published website with LCP, the new discount is one line of code. Without LCP it is in three places. It isn't perfect: the opening hours are in two places in both.
- A first page that says where to go for each usual change, and lists what was assumed and what was left out.

**What you pay**

- 1.7 to 2.7 times the money, and about three to four times the wait. LCP makes the AI try its own work with a second pair of eyes, and that costs.
- More code: 26 % more on the website and 45 % more in Go, in more files. A strict AI also covers more cases than you may want in a small tool.
- Three to four times as many lines of tests. If you also read the tests that a change touches, there is hardly less to read than without LCP.
- Your attention before the code. The list of behaviours only helps if you read it.

**What it didn't change**

- Whether the program works. Without LCP, all programs passed the hidden checks too.
- In Go, the tests noticed almost every mistake that was put in on purpose, with and without LCP. On the website, they missed a fifth without LCP and almost none with it, but with three tries each that may still be chance.
- The website was already well divided without LCP, because Astro asks for small files. There was hardly less to read, and nothing complex in either version.

So LCP isn't worth it for a script that you throw away next week. It is for what somebody still has to understand next year. That is also the part that isn't shown yet: these are small programs with four changes, one AI model and no people with a stopwatch. If you try it on something bigger, [tell me](https://github.com/ToniSeas/low-context-programming/issues), also when it went badly.

## Install

LCP is a page of text. Your AI only has to have it in its context, always, and making sure of that is up to you. There is no plugin for each coding agent, because most of them already load a file by themselves: [`AGENTS.md`](https://agents.md). The whole page goes in there, not a link to it: a link is something that an agent can decide not to open.

### Copy it

In the main folder of your project:

```bash
curl -fsSL https://raw.githubusercontent.com/ToniSeas/low-context-programming/v1.0.0/LCP.md >> AGENTS.md
```

In PowerShell on Windows, where `curl` is another command:

```powershell
irm https://raw.githubusercontent.com/ToniSeas/low-context-programming/v1.0.0/LCP.md | Add-Content AGENTS.md
```

This is enough to try it, or for one project that seldom changes its rules.

### Or install it as a version

Copying by hand gets risky when there is a new version. [APM](https://github.com/microsoft/apm), a package manager for the files of coding agents, replaces only LCP and leaves your own rules alone. Say in `AGENTS.md` where LCP goes:

```markdown
<!-- apm:start -->
<!-- apm:end -->
```

Name the version in `apm.yml`:

```yaml
name: my-project
version: 1.0.0
targets: [codex, opencode] # they write only AGENTS.md, which Claude Code reads too. With claude, it would get the page twice
compilation:
  agents_md:
    mode: managed_section
dependencies:
  apm:
    - ToniSeas/low-context-programming#v1.0.0
```

Then run `apm install` and `apm compile`, and commit the result. To update, change the version, run both again, and read in the diff what is new. Nothing changes until you do that. `apm audit --ci` fails when somebody edited the page in your project.

### Which file your agent loads

| Agent | One project | All your projects |
|---|---|---|
| Claude Code | `AGENTS.md`, from version 2.1.277. If the project has a `CLAUDE.md`, that one is loaded instead: add the line `@AGENTS.md` to it | `~/.claude/CLAUDE.md` |
| Codex | `AGENTS.md` | `~/.codex/AGENTS.md` |
| OpenCode | `AGENTS.md` | `~/.config/opencode/AGENTS.md` |
| Another one | Look for "rules" or "instructions" in its documentation | |

This was tried by hiding a word in the page and asking for it, with `AGENTS.md` in a project, in Claude Code 2.1.358, Codex 0.180.0 and OpenCode 2.6.7, the last two with a stand-in for the model that recorded what it was sent. In all three the page was there in a new session, in a resumed one, after the context was compacted, and in a subagent. The files for all projects were tried the same way with Codex and OpenCode, but not with Claude Code.

### Checking that it's there

Ask in a new session, and again after a long one was compacted:

> Without opening any file: what does rule 13 of LCP say?

## Usage

Ask for what you want, as always. What changes is what comes back:

1. **Before the code**, the AI gives you a list of behaviours, each with an example and its result. This is the part to read slowly. Correct it, then confirm it.
2. **The AI writes** a test for each behaviour, and then the code.
3. **Afterwards**, you read the names of the tests to see what the program does. The first page of the project says where to go for the usual changes.

In a project that already exists, nothing has to be converted. The AI lists the folders with old code, new features go in modules, and you decide what else moves, one module at a time.

LCP doesn't depend on a language, a framework or an AI. Your own rules, such as the style of a language, go beside it.

## What is in this repository

| Place | What it is for |
|---|---|
| [LCP.md](LCP.md) | The page. `AGENTS.md`, `.apm/` and `examples/*/with/` have copies of it, and a test compares them |
| [SOURCES.md](SOURCES.md) | Who defined each rule, and what speaks against it |
| [examples/](examples/README.md) | The programs made with and without LCP, their hidden checks and their results |
| [measuring/](CONTRIBUTING.md#changing-the-page) | Makes the programs of the examples, measures them and compares two pages |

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

# Contributing

Questions and ideas go in [issues](https://github.com/ToniSeas/low-context-programming/issues). Pull requests are welcome. This repository follows [LCP](LCP.md) itself, and `uvx --with lizard pytest` runs every test. It needs [uv](https://docs.astral.sh/uv/) and Docker.

## Changing the page

An improvement to `LCP.md` has to be shown, not felt. The page has fooled us before: a rule that told the AI what to read looked obvious, was measured, changed nothing, and went.

1. **Find who defined it.** A rule is a known practice with a source in [SOURCES.md](SOURCES.md). LCP doesn't invent rules or numbers that somebody else has already worked out.
2. **Say what should change, before measuring.** Write in the pull request which measure should get better, and why.
3. **Make the same programs with both pages.** Each example is made three times with the old page and three times with the new one, by new AI sessions:

   ```bash
   cd measuring
   uv run python make.py expenses ~/lcp-runs before=../LCP.md after=../my-page.md
   uv run python make.py website ~/lcp-runs before=../LCP.md after=../my-page.md
   uv run python compare.py before after ~/lcp-runs/expenses.json ~/lcp-runs/website.json
   ```

   It needs Docker, [uv](https://docs.astral.sh/uv/) and Claude Code. If you have no AI to spend, send the first two steps, and we measure it.
4. **The comparison decides.** It looks at the measures in this order, and the first one that differs settles it:

   | Order | Measure | Differs from |
   |---|---|---|
   | 1 | Checks that fail | one more or one less, on average |
   | 2 | Breaks put in on purpose that the program's own tests miss | 20 % |
   | 3 | Lines in the files that a person opens for the last change | 20 % |
   | 4 | Code in functions with over ten branches | 20 % |
   | 5 | Cost | 20 % |
   | 6 | Characters that the AI looked at | 20 % |

   Worse counts at once. Better counts only if shuffling the runs gives such a difference in at most one case of ten. When nothing differs, the change stays only if it makes the page shorter or corrects a mistake.
5. **Publish what came out.** With a new page, the examples are made again: run 0 of each group goes in `examples/<example>/with` or `without`, and all numbers in its `results.json`. Run 0, also when it is the ugly one. Tests fail while the examples come from another page than `LCP.md`, or the table in the README has other numbers.

The limits are fixed here so that nobody chooses them after seeing the numbers. To change one, change it in a pull request of its own. A check that turns out to be wrong is corrected, and then all programs of both groups are checked again, whichever group it helps.

## Publishing a version

A version is a tag such as `v1.2.0`, numbered as [Semantic Versioning](https://semver.org) says. For a page of rules that means:

| Number | Changes when |
|---|---|
| First | code that followed the page may not follow it any more |
| Second | the page asks for something new, and older code still follows it |
| Third | only the wording changes |

Write the new number in `apm.yml` and in the commands of the README, and copy the page to `AGENTS.md` and `.apm/instructions/`. The tests name what you forgot. Then push the tag, and write in its release what changed and what a project has to do.

## Adding an example

An example is one folder in `examples/` with `requests.md`, a `Dockerfile`, and a `check.sh` that runs the checks and the program's own tests. Any technology that runs in a container works. Write the checks before the first run, from the requests alone, and don't show them to the AI.

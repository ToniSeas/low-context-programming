# Contributing

Questions and ideas go in [issues](https://github.com/ToniSeas/low-context-programming/issues). Pull requests are welcome. This repository follows [LCP](LCP.md) itself, and `uvx --with lizard==1.26.2 pytest` runs every test. It needs [uv](https://docs.astral.sh/uv/) and Docker.

## Changing the page

An improvement to `LCP.md` has to be shown, not felt. It is easy to be fooled: a rule about what to read before a change looked obvious, was measured, changed nothing, and went.

1. **Find who defined it.** A rule is a known practice with a source in [SOURCES.md](SOURCES.md). People and AI read the same page, so each sentence has to make sense for somebody who writes alone, and for an AI that helps. LCP doesn't invent rules or numbers that somebody else has already worked out.
2. **Say what should change, before measuring.** Write in the pull request which measure should get better, and why.
3. **Make the same programs with both pages.** Each example is made three times with the old page and three times with the new one, by new AI sessions:

   ```bash
   cd measuring
   uv run python -m make expenses ~/lcp-runs before=../LCP.md after=../my-page.md
   uv run python -m make website ~/lcp-runs before=../LCP.md after=../my-page.md
   uv run python -m compare before after ~/lcp-runs/expenses.json ~/lcp-runs/website.json
   ```

   [measuring/](measuring/README.md) says what that needs. If you have no AI to spend, send the first two steps, and I'll measure it.
4. **The comparison decides.** It looks at the measures in this order, and the first one that differs settles it:

   | Order | Measure | Differs from |
   |---|---|---|
   | 1 | Checks that fail | one more or one less, on average |
   | 2 | Breaks that its own tests miss | 20 % |
   | 3 | Lines to read for the last change, without tests | 20 % |
   | 4 | Code in functions with over 10 branches | 20 % |
   | 5 | Cost of the AI | 20 % |
   | 6 | Characters that the AI looked at | 20 % |
   | 7 | Lines of code, without tests | 20 % |

   A difference counts only if shuffling the programs between the groups gives such a difference in at most one case of ten. When nothing differs, the change stays only if it makes the page shorter or corrects a mistake.
5. **Publish what came out.** With a new page, the examples are made again: run 0 of each group goes in `examples/<example>/with` or `without`, and all numbers in its `results.json`. Run 0, also when it is the ugly one. Tests fail while the examples come from another page than `LCP.md`, or the table in the README has other numbers.

The limits are fixed here so that nobody chooses them after seeing the numbers. To change one, change it in a pull request of its own, and say why. It has happened once: at first, every large rise counted as worse, but then a third of the comparisons between two equal pages called one of them worse. A check that turns out to be wrong is corrected, and then all programs of both groups are checked again, whichever group it helps.

## Publishing a version

A version is a tag such as `v1.2.0`, numbered as [Semantic Versioning](https://semver.org) says. For a page of rules that means:

| Number | Changes when |
|---|---|
| First | code that followed the page may not follow it any more |
| Second | the page asks for something new, and older code still follows it |
| Third | only the wording changes |

Write the new number in the title of `LCP.md` and in the commands of the README. The tests name what you forgot. Then push the tag, and write in its release what changed and what a project has to do.

## Adding an example

An example is one folder in `examples/` with `requests.md`, a `Dockerfile`, and a `check.sh` that runs the checks and the program's own tests. Any technology that runs in a container works. Write the checks before the first run, from the requests alone, and don't show them to the AI.

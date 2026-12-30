# Measuring

Makes the programs of the [examples](../examples/README.md), measures them, and says whether one page of rules is better than another. [CONTRIBUTING.md](../CONTRIBUTING.md#changing-the-page) says when to do that, and with which limits.

```bash
uv run python -m make expenses ~/lcp-runs before=../LCP.md after=../my-page.md
uv run python -m compare before after ~/lcp-runs/expenses.json
```

Three programs are made at the same time, and each container can take up to 3 GB of memory. With less, add `--at-once 1`.

It needs [uv](https://docs.astral.sh/uv/), Docker, and Claude Code with a login. `uv run pytest` runs the tests of this folder.

| Module | What it is for |
|---|---|
| `make/` | Makes a program, one request for each new session. Inside, `agent/` talks with the coding agent |
| `measures/` | Measures a finished program. Inside, `breaks/` breaks it on purpose, and `code/` tells its code from its tests |
| `compare/` | Says whether one group of programs is better than another |
| `example/` | Knows the requests and the checks of an example |
| `container/` | Runs what an AI wrote, without network |
| `repository/` | Keeps a program in Git, with one commit for each request |

`make` and `measures` use the last three. `compare` only reads the numbers that `make` saved.

| To change | Go to |
|---|---|
| The coding agent or the model | `make/agent/` |
| What is measured | `measures/`, and its row in `compare/` |
| A limit, or the order of the measures | `compare/`, and the table in CONTRIBUTING.md. A test compares them |
| Which languages can be measured | `measures/code/` |

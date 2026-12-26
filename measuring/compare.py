"""Says whether the programs of one group are better than those of another. CONTRIBUTING.md explains the limits.

python compare.py <group before> <group after> <results of an example>...
"""

import json
import sys
from itertools import combinations, product
from pathlib import Path
from statistics import mean

# In the order in which they decide: what is measured, and how it is written. For all of them, less is better.
MEASURES = {
    "Checks that fail": (lambda run: len(run["sessions"][-1]["failed"]), "{:.1f}"),
    "Breaks that its own tests miss": (
        lambda run: 1 - run["breaks"]["noticed"] / (run["breaks"]["real"] or 1),
        "{:.0%}",
    ),
    "Lines to read for the last change, without tests": (
        lambda run: run["lines to read for the last change"],
        "{:.0f}",
    ),
    "Code in functions with over 10 branches": (lambda run: run["complex code"], "{:.0%}"),
    "Cost of the AI": (lambda run: sum(session["cost"] for session in run["sessions"]), "${:.2f}"),
    "Characters that the AI looked at": (lambda run: sum(s["characters"] for s in run["sessions"]), "{:,.0f}"),
    "Lines of code, without tests": (lambda run: run["lines"], "{:.0f}"),
}
ONE_CHECK = 1
SHARE = 0.2
CHANCE = 0.1

Values = list[tuple[list[float], list[float]]]  # for each example, the runs before and after


def main() -> None:
    before, after, *files = sys.argv[1:]
    lines, result = compare(before, after, [Path(file).expanduser() for file in files])
    print(f"{lines}\n\n{result}")


def compare(before: str, after: str, files: list[Path]) -> tuple[str, str]:
    """A table with the average of the runs in Markdown, and what it means for the page."""
    examples = {
        file.parent.name if file.stem == "results" else file.stem: json.loads(file.read_text(encoding="utf-8"))
        for file in files
    }
    groups = [f"{example}, {group}" for example in examples for group in (before, after)]
    rows = [["Average", *groups, "Result"], ["---"] * (len(groups) + 2)]
    found = {}
    for name, (measure, form) in MEASURES.items():
        values = [([measure(run) for run in e[before]], [measure(run) for run in e[after]]) for e in examples.values()]
        found[name] = judge(name, values)
        averages = [form.format(mean(runs)) for pair in values for runs in pair]
        rows.append([name, *averages, f"{found[name]} (chance {chance(values):.2f})"])
    return "\n".join(f"| {' | '.join(row)} |" for row in rows), verdict(found)


def judge(name: str, values: Values) -> str:
    """A difference has to be large enough to count, and unlikely to come from chance."""
    before, after = mean(mean(a) for a, _ in values), mean(mean(b) for _, b in values)
    limit = ONE_CHECK if name == "Checks that fail" else SHARE * before
    if before == after or abs(after - before) < limit or chance(values) > CHANCE:
        return "no difference"
    return "better" if after < before else "worse"


def verdict(found: dict[str, str]) -> str:
    for name, result in found.items():
        if result != "no difference":
            return f"{'Keep' if result == 'better' else 'Drop'} the change: {name} got {result}."
    return "No difference: keep the change only if it makes the page shorter or corrects a mistake in it."


def chance(values: Values) -> float:
    """How often a difference this large appears when the runs of each example are shuffled between the groups."""
    found = abs(sum(mean(a) - mean(b) for a, b in values))
    splits = [[difference(a + b, set(pick)) for pick in combinations(range(len(a + b)), len(a))] for a, b in values]
    shuffled = [abs(sum(split)) for split in product(*splits)]
    return sum(value >= found - 1e-12 for value in shuffled) / len(shuffled)


def difference(runs: list[float], pick: set[int]) -> float:
    return mean(run for n, run in enumerate(runs) if n in pick) - mean(
        run for n, run in enumerate(runs) if n not in pick
    )


if __name__ == "__main__":
    main()

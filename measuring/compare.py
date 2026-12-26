"""Says whether the programs of one group are better than those of another. CONTRIBUTING.md explains the limits.

python compare.py <group before> <group after> <results of an example>...
"""

import json
import sys
from itertools import combinations, product
from pathlib import Path
from statistics import mean

# In the order in which they decide. For all of them, less is better.
MEASURES = {
    "checks that fail": lambda run: len(run["sessions"][-1]["failed"]),
    "breaks that its own tests miss": lambda run: 1 - run["breaks"]["noticed"] / (run["breaks"]["real"] or 1),
    "lines to read for the last change": lambda run: run["lines to read for the last change"],
    "code in functions with over 10 branches": lambda run: run["complex code"],
    "cost in dollars": lambda run: sum(session["cost"] for session in run["sessions"]),
    "characters the AI looked at": lambda run: sum(session["characters"] for session in run["sessions"]),
}
ONE_CHECK = 1
SHARE = 0.2
CHANCE = 0.1

Values = list[tuple[list[float], list[float]]]  # for each example, the runs before and after


def main() -> None:
    before, after, *files = sys.argv[1:]
    examples = [json.loads(Path(file).read_text(encoding="utf-8")) for file in files]
    found = {}
    for name, measure in MEASURES.items():
        values = [([measure(run) for run in e[before]], [measure(run) for run in e[after]]) for e in examples]
        found[name] = judge(name, values)
        print(f"{name}: {found[name]} (chance {chance(values):.2f})")
        for file, (a, b) in zip(files, values, strict=True):
            print(f"  {Path(file).stem:10} {before} {show(a)}   {after} {show(b)}")
    print(f"\n{verdict(found)}")


def judge(name: str, values: Values) -> str:
    """Worse needs only a difference that counts. Better must also be unlikely to come from chance."""
    before, after = mean(mean(a) for a, _ in values), mean(mean(b) for _, b in values)
    limit = ONE_CHECK if name == "checks that fail" else SHARE * before
    if after > before and after - before >= limit:
        return "worse"
    if after < before and before - after >= limit and chance(values) <= CHANCE:
        return "better"
    return "no difference"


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


def show(values: list[float]) -> str:
    return " ".join(f"{value:.4g}" for value in values)


if __name__ == "__main__":
    main()

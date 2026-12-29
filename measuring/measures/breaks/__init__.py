"""Breaks a program on purpose, to see what its own tests notice."""

import random
import re
import shutil
import tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import example
import repository
from measures.code import code_files

BREAKS = 20
OPPOSITE = {"<": "<=", "<=": "<", ">": ">=", ">=": ">", "==": "!=", "!=": "==", "===": "!==", "!==": "==="}
OPPOSITE |= {"&&": "||", "||": "&&", "+": "-", "-": "+"}
BREAKABLE = re.compile(r"(?<= )(?:[<>]=?|[!=]==?|&&|\|\||[+-])(?= )|(?<![\w.#-])\d+(?![\w.%-])")


def breaks(image: str, program: Path) -> dict:
    """Break the finished program in some places, one at a time, and count what its own tests notice.

    Only breaks that the checks of the example notice count, because the others may change nothing for a user.
    A program that no longer builds is left out too: nobody needs a test to notice that.
    """
    own_tests = example.own_tests(image, program)
    if own_tests != "pass":
        return {"own tests": own_tests, "real": 0, "noticed": 0}
    last = repository.requests(program)
    known = set(example.failed_checks(image, program, last))
    places = [
        (file, match.span())
        for file in code_files(program)
        for match in breakable((program / file).read_text(encoding="utf-8"))
    ]
    chosen = random.Random(1).sample(places, min(BREAKS, len(places)))
    with ThreadPoolExecutor(2) as pool:
        found = list(pool.map(lambda place: try_break(image, program, *place, last, known), chosen))
    noticed = [is_noticed for real, is_noticed in found if real]
    return {"own tests": own_tests, "real": len(noticed), "noticed": sum(noticed)}


def try_break(
    image: str, program: Path, file: Path, span: tuple[int, int], last: int, known: set[str]
) -> tuple[bool, bool]:
    with tempfile.TemporaryDirectory() as folder:
        copy = Path(folder) / "program"
        shutil.copytree(program, copy, ignore=shutil.ignore_patterns(".git", "node_modules", "dist"))
        text = (copy / file).read_text(encoding="utf-8")
        (copy / file).write_text(break_at(text, span), encoding="utf-8", newline="\n")
        new = set(example.failed_checks(image, copy, last)) - known
        if not new or any(name.startswith("it builds") for name in new):
            return False, False
        return True, example.own_tests(image, copy) != "pass"


def breakable(text: str) -> list[re.Match]:
    """The places outside comments and imports where an operator or a number can be exchanged."""
    skipped = [m.span() for m in re.finditer(r"^\s*(?://|/?\*|#|import\b).*$|<style.*?</style>|<!--.*?-->", text, re.M)]
    skipped += [m.span() for m in re.finditer(r"<style.*?</style>", text, re.S)]
    return [m for m in BREAKABLE.finditer(text) if not any(start <= m.start() < end for start, end in skipped)]


def break_at(text: str, span: tuple[int, int]) -> str:
    start, end = span
    old = text[start:end]
    return text[:start] + (OPPOSITE.get(old) or str(int(old) + 1)) + text[end:]

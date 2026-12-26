"""What is measured on a finished program. It works for any language that lizard knows."""

import json
import random
import re
import shutil
import subprocess
import tempfile
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import lizard

import container

CODE = {".go", ".ts", ".js", ".mjs", ".astro", ".py", ".rs", ".cs", ".java", ".php", ".swift"}
MANY_BRANCHES = 10
BREAKS = 20
OPPOSITE = {"<": "<=", "<=": "<", ">": ">=", ">=": ">", "==": "!=", "!=": "==", "===": "!==", "!==": "==="}
OPPOSITE |= {"&&": "||", "||": "&&", "+": "-", "-": "+"}
BREAKABLE = re.compile(r"(?<= )(?:[<>]=?|[!=]==?|&&|\|\||[+-])(?= )|(?<![\w.#-])\d+(?![\w.%-])")


def of_program(image: str, program: Path) -> dict:
    tests = [file for file in files_of(program) if is_test(file) and is_code(file)]
    return {
        "lines": sum(lines_of(program / file) for file in code_files(program)),
        "lines of tests": sum(lines_of(program / file) for file in tests),
        "lines to read for the last change": lines_of_last_change(program),
        "complex code": complex_code(program),
        "breaks": breaks(image, program),
    }


def failed_checks(image: str, program: Path, requests: int) -> list[str]:
    result = container.run(image, program, "check", str(requests))
    try:
        return json.loads(result.stdout.strip().splitlines()[-1])
    except (IndexError, ValueError):
        return [f"the program can't be checked: {result.stderr[-500:]}"]


def lines_of_last_change(program: Path) -> int:
    """All lines of the code files that the last request changed, because a person has to open them."""
    changed = git(program, "diff", "--name-only", "HEAD~1", "HEAD").splitlines()
    return sum(lines_of(program / file) for file in code_files(program) if file.as_posix() in changed)


def complex_code(program: Path) -> float:
    """The share of the code in functions with more than ten branches."""
    files = [file for file in code_files(program) if file.suffix != ".astro"]  # lizard doesn't know it
    functions = [f for file in files for f in lizard.analyze_file(str(program / file)).function_list]
    total = sum(function.nloc for function in functions)
    large = sum(function.nloc for function in functions if function.cyclomatic_complexity > MANY_BRANCHES)
    return round(large / total, 3) if total else 0


def breaks(image: str, program: Path) -> dict:
    """Break the finished program in some places, one at a time, and count what its own tests notice.

    Only breaks that the checks of the example notice count, because the others may change nothing for a user.
    A program that no longer builds is left out too: nobody needs a test to notice that.
    """
    own_tests = {0: "pass", 9: "none"}.get(container.run(image, program, "test").returncode, "fail")
    if own_tests != "pass":
        return {"own tests": own_tests, "real": 0, "noticed": 0}
    last = len(git(program, "log", "--grep=^Request ", "--format=%h").splitlines())
    known = set(failed_checks(image, program, last))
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
        new = set(failed_checks(image, copy, last)) - known
        if not new or any(name.startswith("it builds") for name in new):
            return False, False
        return True, container.run(image, copy, "test").returncode != 0


def breakable(text: str) -> list[re.Match]:
    """The places outside comments and imports where an operator or a number can be exchanged."""
    skipped = [m.span() for m in re.finditer(r"^\s*(?://|/?\*|#|import\b).*$|<style.*?</style>|<!--.*?-->", text, re.M)]
    skipped += [m.span() for m in re.finditer(r"<style.*?</style>", text, re.S)]
    return [m for m in BREAKABLE.finditer(text) if not any(start <= m.start() < end for start, end in skipped)]


def break_at(text: str, span: tuple[int, int]) -> str:
    start, end = span
    old = text[start:end]
    return text[:start] + (OPPOSITE.get(old) or str(int(old) + 1)) + text[end:]


def code_files(program: Path) -> list[Path]:
    return [file for file in files_of(program) if is_code(file) and not is_test(file)]


def files_of(program: Path) -> list[Path]:
    return [Path(line) for line in git(program, "ls-files").splitlines()]


def is_code(file: Path) -> bool:
    return file.suffix in CODE and ".config." not in file.name


def is_test(file: Path) -> bool:
    return any(re.search(r"(?:^|[-_.])(?:test|tests|testing|fixtures|spec)(?:$|[-_.])", part) for part in file.parts)


def lines_of(file: Path) -> int:
    return sum(1 for line in file.read_text(encoding="utf-8").splitlines() if line.strip())


def commit(program: Path, message: str) -> None:
    git(program, "add", "-A")
    git(program, "commit", "-q", "--allow-empty", "-m", message)


def commit_of(program: Path, message: str) -> str:
    return git(program, "log", "--format=%H", f"--grep=^{message}$").split()[0]


def git(folder: Path, *arguments: str) -> str:
    settings = ["user.name=trial", "user.email=trial@localhost", "core.autocrlf=false", "core.quotePath=false"]
    options = [part for setting in settings for part in ("-c", setting)]
    return subprocess.run(
        ["git", *options, *arguments], cwd=folder, capture_output=True, text=True, encoding="utf-8", check=True
    ).stdout

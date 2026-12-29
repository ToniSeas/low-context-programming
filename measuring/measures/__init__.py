"""Measures a finished program, in any language that lizard knows."""

from pathlib import Path

import lizard

import repository
from measures.breaks import breaks
from measures.code import code_files, test_files

MANY_BRANCHES = 10


def of_program(image: str, program: Path) -> dict:
    return {
        "lines": sum(lines_of(program / file) for file in code_files(program)),
        "lines of tests": sum(lines_of(program / file) for file in test_files(program)),
        "lines to read for the last change": lines_of_last_change(program),
        "complex code": complex_code(program),
        "breaks": breaks(image, program),
    }


def lines_of_last_change(program: Path) -> int:
    """All lines of the code files that the last request changed, because a person has to open them."""
    changed = repository.files_of_last_request(program)
    return sum(lines_of(program / file) for file in code_files(program) if file in changed)


def complex_code(program: Path) -> float:
    """The share of the code in functions with more than ten branches."""
    files = [file for file in code_files(program) if file.suffix != ".astro"]  # lizard doesn't know it
    functions = [f for file in files for f in lizard.analyze_file(str(program / file)).function_list]
    total = sum(function.nloc for function in functions)
    large = sum(function.nloc for function in functions if function.cyclomatic_complexity > MANY_BRANCHES)
    return round(large / total, 3) if total else 0


def lines_of(file: Path) -> int:
    return sum(1 for line in file.read_text(encoding="utf-8").splitlines() if line.strip())

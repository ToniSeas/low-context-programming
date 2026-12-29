"""Says which files of a program are its code, and which are the code of its tests."""

import re
from pathlib import Path

import repository

LANGUAGES = {".go", ".ts", ".js", ".mjs", ".astro", ".py", ".rs", ".cs", ".java", ".php", ".swift"}


def code_files(program: Path) -> list[Path]:
    return [file for file in repository.files(program) if is_code(file) and not is_test(file)]


def test_files(program: Path) -> list[Path]:
    return [file for file in repository.files(program) if is_code(file) and is_test(file)]


def is_code(file: Path) -> bool:
    return file.suffix in LANGUAGES and ".config." not in file.name


def is_test(file: Path) -> bool:
    return any(re.search(r"(?:^|[-_.])(?:test|tests|testing|fixtures|spec)(?:$|[-_.])", part) for part in file.parts)

"""Keeps a program in Git, with one commit for each request."""

import subprocess
from pathlib import Path


def start(program: Path) -> None:
    git(program, "init", "-q")
    commit(program, "Start")


def commit_request(program: Path, number: int) -> None:
    commit(program, f"Request {number}")


def back_to_request(program: Path, number: int) -> None:
    """Undo everything that came after a request."""
    commit_id = git(program, "log", "--format=%H", f"--grep=^Request {number}$").split()[0]
    git(program, "reset", "-q", "--hard", commit_id)
    git(program, "clean", "-fdq")


def requests(program: Path) -> int:
    """How many requests the program has got."""
    return len(git(program, "log", "--grep=^Request ", "--format=%h").splitlines())


def files(program: Path) -> list[Path]:
    return [Path(line) for line in git(program, "ls-files").splitlines()]


def files_of_last_request(program: Path) -> list[Path]:
    return [Path(line) for line in git(program, "diff", "--name-only", "HEAD~1", "HEAD").splitlines()]


def commit(program: Path, message: str) -> None:
    git(program, "add", "-A")
    git(program, "commit", "-q", "--allow-empty", "-m", message)


def git(folder: Path, *arguments: str) -> str:
    settings = ["user.name=trial", "user.email=trial@localhost", "core.autocrlf=false", "core.quotePath=false"]
    options = [part for setting in settings for part in ("-c", setting)]
    return subprocess.run(
        ["git", *options, *arguments], cwd=folder, capture_output=True, text=True, encoding="utf-8", check=True
    ).stdout

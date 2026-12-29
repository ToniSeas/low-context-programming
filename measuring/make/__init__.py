"""Makes the program of an example, one request for each new AI session, and measures the result."""

import json
import os
import shutil
import stat
from collections.abc import Callable, Iterator
from pathlib import Path

import example
import measures
import repository
from container import Container
from make.agent import session

COMMANDS = "\n\nCommands run only as `docker exec {container} <command>`, where this folder is the working directory."


def finished(folder: Path, image: str, program: Path, page: str) -> dict:
    """The measures of a program, which is made first if it isn't finished yet."""
    record = program.with_name(f"{program.name}.json")
    result = json.loads(record.read_text(encoding="utf-8")) if record.exists() else {"sessions": []}
    if "breaks" not in result:
        for sessions in make(folder, image, program, page, result["sessions"]):
            result["sessions"] = sessions
            save(record, result)
        result |= measures.of_program(image, program)
        save(record, result)
        print(program.name, json.dumps(result, ensure_ascii=False), flush=True)
    return result


def make(folder: Path, image: str, program: Path, page: str, sessions: list[dict]) -> Iterator[list[dict]]:
    """Give each request that is left to a new session, and hand over all sessions after each one."""
    if sessions:
        repository.back_to_request(program, len(sessions))
    else:
        start(program, page)
    environment, requests = example.requests_of(folder)
    with Container(image, program) as container:
        for number, request in enumerate(requests[len(sessions) :], len(sessions) + 1):
            answer = session(program, f"{request}\n\n{environment}{COMMANDS.format(container=container)}", container)
            repository.commit_request(program, number)
            program.with_name(f"{program.name}-answer-{number}.md").write_text(answer["result"], encoding="utf-8")
            failed = example.failed_checks(image, program, number)
            measured = {name: answer[name] for name in ("made by", "cost", "characters")}
            sessions = [*sessions, measured | {"failed": failed}]
            yield sessions


def start(program: Path, page: str) -> None:
    if program.exists():
        shutil.rmtree(program, onexc=remove_read_only)
    program.mkdir()
    if page:
        shutil.copy(page, program / "AGENTS.md")
    repository.start(program)


def remove_read_only(remove: Callable, path: str, _: Exception) -> None:
    """Git writes its objects as read-only files, which Windows doesn't delete."""
    os.chmod(path, stat.S_IWRITE)
    remove(path)


def save(record: Path, result: dict) -> None:
    record.write_text(json.dumps(result, indent=1, ensure_ascii=False) + "\n", encoding="utf-8")

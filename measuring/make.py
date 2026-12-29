"""Makes the program of an example, one request for each new AI session, and measures the result.

python make.py <example> <work> <group>=<page>... [--runs 3]

A group is a name with the page of rules that its sessions get as AGENTS.md, such as `with=LCP.md`.
A group without a page, such as `without=`, gets nothing. The work folder has to be outside every repository, because
a session also reads the AGENTS.md of the folders above it. It gets each program and `<example>.json`, which
compare.py reads. After an interruption, the same command goes on after the last finished request.
"""

import argparse
import json
import os
import re
import shutil
import stat
import subprocess
from collections.abc import Callable, Iterator
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import measures
from container import Container, build

EXAMPLES = Path(__file__).parents[1] / "examples"
COMMANDS = "\n\nCommands run only as `docker exec {container} <command>`, where this folder is the working directory."
MODEL = "claude-sonnet-5-6"
TRANSCRIPTS = Path.home() / ".claude/projects"
AT_ONCE = 3  # more can overload Docker, and then the sessions wait for their commands


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("example")
    parser.add_argument("work", type=Path)
    parser.add_argument("groups", nargs="+", metavar="group=page")
    parser.add_argument("--runs", type=int, default=3)
    options = parser.parse_args()
    example, work = EXAMPLES / options.example, options.work.expanduser().resolve() / options.example
    work.mkdir(parents=True, exist_ok=True)
    image = build(example)
    groups = dict(group.split("=", 1) for group in options.groups)
    with ThreadPoolExecutor(AT_ONCE) as pool:
        jobs = {
            group: [pool.submit(finished, example, image, work / f"{group}-{run}", page) for run in range(options.runs)]
            for group, page in groups.items()
        }
        results = {group: [job.result() for job in started] for group, started in jobs.items()}
    record = work.parent / f"{options.example}.json"
    earlier = json.loads(record.read_text(encoding="utf-8")) if record.exists() else {}
    save(record, earlier | results)


def finished(example: Path, image: str, program: Path, page: str) -> dict:
    """The measures of a program, which is made first if it isn't finished yet."""
    record = program.with_name(f"{program.name}.json")
    result = json.loads(record.read_text(encoding="utf-8")) if record.exists() else {"sessions": []}
    if "breaks" not in result:
        for sessions in make(example, image, program, page, result["sessions"]):
            result["sessions"] = sessions
            save(record, result)
        result |= measures.of_program(image, program)
        save(record, result)
        print(program.name, json.dumps(result, ensure_ascii=False), flush=True)
    return result


def make(example: Path, image: str, program: Path, page: str, sessions: list[dict]) -> Iterator[list[dict]]:
    """Give each request that is left to a new session, and hand over all sessions after each one."""
    if sessions:
        measures.git(program, "reset", "-q", "--hard", measures.commit_of(program, f"Request {len(sessions)}"))
        measures.git(program, "clean", "-fdq")
    else:
        start(program, page)
    environment, *requests = requests_of(example)
    with Container(image, program) as container:
        for number, request in enumerate(requests[len(sessions) :], len(sessions) + 1):
            answer = session(program, f"{request}\n\n{environment}{COMMANDS.format(container=container)}", container)
            measures.commit(program, f"Request {number}")
            program.with_name(f"{program.name}-answer-{number}.md").write_text(answer["result"], encoding="utf-8")
            failed = measures.failed_checks(image, program, number)
            measured = {name: answer[name] for name in ("made by", "cost", "characters")}
            sessions = [*sessions, measured | {"failed": failed}]
            yield sessions


def start(program: Path, page: str) -> None:
    if program.exists():
        shutil.rmtree(program, onexc=remove_read_only)
    program.mkdir()
    if page:
        shutil.copy(page, program / "AGENTS.md")
    measures.git(program, "init", "-q")
    measures.commit(program, "Start")


def remove_read_only(remove: Callable, path: str, _: Exception) -> None:
    """Git writes its objects as read-only files, which Windows doesn't delete."""
    os.chmod(path, stat.S_IWRITE)
    remove(path)


def save(record: Path, result: dict) -> None:
    record.write_text(json.dumps(result, indent=1, ensure_ascii=False) + "\n", encoding="utf-8")


def requests_of(example: Path) -> list[str]:
    """The environment, and then each request."""
    text = (example / "requests.md").read_text(encoding="utf-8")
    return [part.split("\n", 1)[1].strip() for part in re.split(r"^## ", text, flags=re.M)[1:]]


def session(program: Path, prompt: str, container: str) -> dict:
    """Give a prompt to a new session of Claude Code without plugins. For another agent, change only this."""
    command = ["claude", "-p", "--setting-sources", "project", "--disable-slash-commands", "--strict-mcp-config"]
    command += ["--model", MODEL, "--output-format", "json", "--max-budget-usd", "4"]
    command += ["--permission-mode", "acceptEdits", "--permission-prompts", "none"]
    command += ["--allowedTools", f"Bash(docker exec {container} *),Read,Edit,Write,Glob,Grep"]
    env = {name: value for name, value in os.environ.items() if name not in ("CLAUDECODE", "VIRTUAL_ENV")}
    env["MSYS_NO_PATHCONV"] = "1"  # Git Bash would rewrite the paths of the container
    process = subprocess.run(
        command, input=prompt, cwd=program, env=env, capture_output=True, text=True, encoding="utf-8", timeout=3000
    )
    answer = json.loads(process.stdout)
    if answer["is_error"]:
        raise RuntimeError(f"The session failed: {process.stdout[:2000]}")
    return {
        "result": answer["result"],
        "made by": made_by(answer["session_id"]),
        "cost": round(answer["total_cost_usd"], 4),
        "characters": characters_read(answer["session_id"]),
    }


def made_by(session_id: str, transcripts: Path = TRANSCRIPTS) -> str:
    """The version and the model that a session really had, as its transcript says."""
    [transcript] = transcripts.glob(f"*/{session_id}.jsonl")
    entries = [json.loads(line) for line in transcript.read_text(encoding="utf-8").splitlines()]
    answered = next(entry for entry in entries if (entry.get("message") or {}).get("model"))
    return f"Claude Code {answered['version']}, {answered['message']['model']}"


def characters_read(session_id: str, transcripts: Path = TRANSCRIPTS) -> int:
    """How much text a session and its subagents got from their tools: files, and output of commands."""
    [transcript] = transcripts.glob(f"*/{session_id}.jsonl")
    subagents = transcript.with_suffix("").glob("subagents/**/*.jsonl")
    return sum(characters_in(file) for file in [transcript, *subagents])


def characters_in(transcript: Path) -> int:
    sizes = {}  # by the id of the call, because a transcript can repeat a result
    for line in transcript.read_text(encoding="utf-8").splitlines():
        content = (json.loads(line).get("message") or {}).get("content")
        for block in content if isinstance(content, list) else []:
            if block.get("type") == "tool_result":
                parts = block["content"] if isinstance(block["content"], list) else [{"text": block["content"]}]
                sizes[block["tool_use_id"]] = sum(len(part.get("text") or "") for part in parts)
    return sum(sizes.values())


if __name__ == "__main__":
    main()

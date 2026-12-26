"""Makes the program of an example, one request for each new AI session, and measures the result.

python make.py <example> <work> <group>=<page>... [--runs 3]

A group is a name with the page of rules that its sessions get as AGENTS.md, such as `with=LCP.md`.
A group without a page, such as `without=`, gets nothing. The work folder has to be outside every repository, because
a session also reads the AGENTS.md of the folders above it. It gets each program and `<example>.json`, which
compare.py reads. After an interruption, the same command makes the programs that are missing.
"""

import argparse
import json
import os
import re
import shutil
import subprocess
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

import measures
from container import Container, build

EXAMPLES = Path(__file__).parents[1] / "examples"
COMMANDS = "\n\nCommands run only as `docker exec {container} <command>`, where this folder is the working directory."
AT_ONCE = 6


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("example")
    parser.add_argument("work", type=Path)
    parser.add_argument("groups", nargs="+", metavar="group=page")
    parser.add_argument("--runs", type=int, default=3)
    options = parser.parse_args()
    example, work = EXAMPLES / options.example, options.work.resolve() / options.example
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
    record.write_text(json.dumps(earlier | results, indent=1, ensure_ascii=False) + "\n", encoding="utf-8")


def finished(example: Path, image: str, program: Path, page: str) -> dict:
    """The measures of a program, which is made first if it isn't there yet."""
    record = program.with_name(f"{program.name}.json")
    if not record.exists():
        shutil.rmtree(program, ignore_errors=True)
        sessions = make(example, image, program, page)
        result = {"sessions": sessions} | measures.of_program(image, program)
        record.write_text(json.dumps(result, indent=1, ensure_ascii=False), encoding="utf-8")
        print(program.name, json.dumps(result, ensure_ascii=False), flush=True)
    return json.loads(record.read_text(encoding="utf-8"))


def make(example: Path, image: str, program: Path, page: str) -> list[dict]:
    program.mkdir()
    if page:
        shutil.copy(page, program / "AGENTS.md")
    measures.git(program, "init", "-q")
    measures.commit(program, "Start")
    environment, *requests = requests_of(example)
    sessions = []
    with Container(image, program) as container:
        for number, request in enumerate(requests, 1):
            answer = session(program, f"{request}\n\n{environment}{COMMANDS.format(container=container)}", container)
            measures.commit(program, f"Request {number}")
            program.with_name(f"{program.name}-answer-{number}.md").write_text(answer["result"], encoding="utf-8")
            failed = measures.failed_checks(image, program, number)
            sessions.append({"cost": answer["cost"], "characters": answer["characters"], "failed": failed})
    return sessions


def requests_of(example: Path) -> list[str]:
    """The environment, and then each request."""
    text = (example / "requests.md").read_text(encoding="utf-8")
    return [part.split("\n", 1)[1].strip() for part in re.split(r"^## ", text, flags=re.M)[1:]]


def session(program: Path, prompt: str, container: str) -> dict:
    """Give a prompt to a new session of Claude Code without plugins. For another agent, change only this."""
    command = ["claude", "-p", "--setting-sources", "project", "--disable-slash-commands", "--strict-mcp-config"]
    command += ["--model", "sonnet", "--output-format", "json", "--max-budget-usd", "4"]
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
    characters = characters_read(answer["session_id"])
    return {"result": answer["result"], "cost": round(answer["total_cost_usd"], 4), "characters": characters}


def characters_read(session_id: str) -> int:
    """How much text the session got from its tools: files, and output of commands."""
    [transcript] = (Path.home() / ".claude/projects").glob(f"*/{session_id}.jsonl")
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

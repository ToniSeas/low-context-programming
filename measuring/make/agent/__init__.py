"""Gives a prompt to a new session of the coding agent, Claude Code. For another agent, change only this."""

import json
import os
import subprocess
from pathlib import Path

MODEL = "claude-sonnet-5-6"
TRANSCRIPTS = Path.home() / ".claude/projects"


def session(program: Path, prompt: str, container: str) -> dict:
    """The session has no plugins, and its commands run only in the container."""
    command = ["claude", "-p", "--setting-sources", "project", "--disable-slash-commands", "--strict-mcp-config"]
    command += ["--model", MODEL, "--output-format", "json", "--max-budget-usd", "4"]
    command += ["--permission-mode", "acceptEdits", "--permission-prompts", "none"]
    command += ["--allowedTools", f"Bash(docker exec {container} *),Read,Edit,Write,Glob,Grep"]
    env = {name: value for name, value in os.environ.items() if name not in ("CLAUDECODE", "VIRTUAL_ENV")}
    env["MSYS_NO_PATHCONV"] = "1"  # Git Bash would rewrite the paths of the container
    process = subprocess.run(
        command,
        input=prompt,
        cwd=program,
        env=env,
        capture_output=True,
        text=True,
        encoding="utf-8",
        timeout=3000,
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

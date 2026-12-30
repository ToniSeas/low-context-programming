"""Gives a prompt to a new session of the coding agent, Claude Code. For another agent, change only this."""

import json
import os
import subprocess
from pathlib import Path

MODEL = "claude-sonnet-5-6"
TRANSCRIPTS = Path.home() / ".claude/projects"
LOGIN = {"CLAUDE_CONFIG_DIR", "CLAUDE_CODE_OAUTH_TOKEN"}


def session(program: Path, prompt: str, container: str) -> dict:
    """The session has no plugins, personal settings or memory, and its commands run only in the container."""
    command = ["claude", "-p", "--setting-sources", "project", "--disable-slash-commands", "--strict-mcp-config"]
    command += ["--model", MODEL, "--output-format", "json", "--max-budget-usd", "4"]
    command += ["--permission-mode", "acceptEdits", "--permission-prompts", "none"]
    command += ["--allowedTools", f"Bash(docker exec {container} *),Read,Edit,Write,Glob,Grep"]
    process = subprocess.run(
        command,
        input=prompt,
        cwd=program,
        env=clean_environment(),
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


def clean_environment() -> dict[str, str]:
    """The variables of the computer, without what another session of Claude Code, such as one around this, sets."""
    env = {name: value for name, value in os.environ.items() if not name.startswith("CLAUDE") or name in LOGIN}
    for name in ("AI_AGENT", "VIRTUAL_ENV"):
        env.pop(name, None)
    # Git Bash would rewrite the paths of the container.
    return env | {"CLAUDE_CODE_DISABLE_AUTO_MEMORY": "1", "MSYS_NO_PATHCONV": "1"}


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

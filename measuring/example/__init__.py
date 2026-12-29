"""Knows an example: its requests, its checks, and how the tests of its programs are run."""

import json
import re
from pathlib import Path

import container

EXAMPLES = Path(__file__).parents[2] / "examples"


def requests_of(example: Path) -> tuple[str, list[str]]:
    """What every session has to know, and the requests."""
    text = (example / "requests.md").read_text(encoding="utf-8")
    environment, *requests = [part.split("\n", 1)[1].strip() for part in re.split(r"^## ", text, flags=re.M)[1:]]
    return environment, requests


def failed_checks(image: str, program: Path, requests: int) -> list[str]:
    result = container.run(image, program, f"sh /example/check.sh check /tmp/program {requests}")
    try:
        return json.loads(result.stdout.strip().splitlines()[-1])
    except (IndexError, ValueError):
        return [f"the program can't be checked: {result.stderr[-500:]}"]


def own_tests(image: str, program: Path) -> str:
    """Whether the tests that a program brings pass, fail, or there are none."""
    result = container.run(image, program, "sh /example/check.sh test /tmp/program")
    return {0: "pass", 9: "none"}.get(result.returncode, "fail")

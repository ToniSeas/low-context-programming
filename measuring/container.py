"""Containers without network, for everything that an AI wrote."""

import os
import subprocess
import uuid
from pathlib import Path

LIMITS = ["--network", "none", "--cpus", "2", "--memory", "3g"]
DOCKER_FAILED = 125
# On Linux, what a container makes as root can't be changed outside it. On Windows, Docker Desktop takes care of that.
SAME_USER = ["--user", f"{os.getuid()}:{os.getgid()}", "--env", "HOME=/tmp"] if hasattr(os, "getuid") else []


def docker(*arguments: str) -> subprocess.CompletedProcess:
    result = subprocess.run(["docker", *arguments], capture_output=True, text=True, encoding="utf-8")
    if result.returncode == DOCKER_FAILED or "error during connect" in result.stderr:
        raise RuntimeError(result.stderr)
    return result


def build(example: Path) -> str:
    image = f"lcp-{example.name}"
    result = docker("build", "-q", "-t", image, str(example))
    if result.returncode:
        raise RuntimeError(result.stderr)
    return image


def run(image: str, program: Path, *check: str) -> subprocess.CompletedProcess:
    """Run check.sh of an example on a copy of a program: `check <number of requests>` or `test`."""
    verb, *rest = check
    script = f"cp -r /program /tmp/program && sh /example/check.sh {verb} /tmp/program {' '.join(rest)}"
    mount = f"{program}:/program:ro"
    return docker("run", "--rm", *LIMITS, "-v", mount, image, "timeout", "600", "sh", "-c", script)


class Container:
    """A container that has the program as its working directory, for the commands of a session.

    The folder of the example is empty in it, because the checks and the finished programs are there.
    """

    def __init__(self, image: str, program: Path):
        self.image, self.program, self.name = image, program, f"lcp-{uuid.uuid4().hex[:10]}"

    def __enter__(self) -> str:
        mount = f"{self.program}:/work"
        result = docker(
            "run",
            "-d",
            "--name",
            self.name,
            *LIMITS,
            *SAME_USER,
            "--tmpfs",
            "/example",
            "-v",
            mount,
            self.image,
            "sleep",
            "infinity",
        )
        if result.returncode:
            raise RuntimeError(result.stderr)
        return self.name

    def __exit__(self, *_: object) -> None:
        docker("rm", "-f", self.name)

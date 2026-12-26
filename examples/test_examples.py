"""Runs what a visitor runs: the checks and the own tests of every finished program, in its container."""

import subprocess
from pathlib import Path

import pytest

EXAMPLES = sorted(path.parent for path in Path(__file__).parent.glob("*/Dockerfile"))


@pytest.mark.parametrize("example", EXAMPLES, ids=lambda path: path.name)
def test_both_versions_do_what_was_asked(example):
    image = f"lcp-{example.name}"
    subprocess.run(["docker", "build", "-q", "-t", image, str(example)], check=True, capture_output=True)
    command = ["docker", "run", "--rm", "--network", "none", image]
    output = subprocess.run(command, check=True, capture_output=True, text=True, encoding="utf-8").stdout
    assert output.count("Checks that fail: []") == 2, output
    assert "with LCP\nChecks that fail: []\nIts own tests pass" in output, output

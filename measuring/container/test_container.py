import shutil
from pathlib import Path

import pytest

from container import Container, build, docker

EXAMPLES = Path(__file__).parents[2] / "examples"


@pytest.mark.parametrize(("name", "command"), [("expenses", "go build -o expenses ."), ("website", "astro build")])
def test_a_program_can_be_built_in_the_container_and_changed_outside_it(tmp_path, name, command):
    program = tmp_path / "program"
    shutil.copytree(EXAMPLES / name / "with", program)
    with Container(build(EXAMPLES / name), program) as container:
        built = docker("exec", container, "sh", "-c", f"{command} && mkdir made && touch made/file")
    assert built.returncode == 0, built.stdout + built.stderr
    (program / "made/file").write_text("changed outside")
    shutil.rmtree(program)


def test_a_session_does_not_see_the_checks(tmp_path):
    with Container(build(EXAMPLES / "expenses"), tmp_path) as container:
        assert docker("exec", container, "ls", "-A", "/example").stdout == ""

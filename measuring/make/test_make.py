import example
import make


def test_an_interrupted_program_goes_on_after_its_last_finished_request(tmp_path, monkeypatch):
    folder, program = tmp_path / "example", tmp_path / "without-0"
    folder.mkdir()
    requests = "# Requests\n\n## Environment\n\nGo.\n\n## Request 1\n\nfirst\n\n## Request 2\n\nsecond\n"
    (folder / "requests.md").write_text(requests)

    given = []

    def session(program, prompt, container):
        given.append(prompt.split()[0])
        (program / f"{prompt.split()[0]}.go").write_text("x\n")
        return {"result": "done", "made by": "an agent", "cost": 1, "characters": 2}

    monkeypatch.setattr(make, "session", session)
    monkeypatch.setattr(make, "Container", NoContainer)
    monkeypatch.setattr(example, "failed_checks", lambda image, program, number: [])

    [finished, *_] = make.make(folder, "image", program, "", [])
    (program / "half.go").write_text("left by the interrupted session\n")
    given.clear()
    [both] = make.make(folder, "image", program, "", finished)

    assert given == ["second"]
    assert len(both) == 2
    assert sorted(file.name for file in program.glob("*.go")) == ["first.go", "second.go"]


def test_a_program_interrupted_in_its_first_request_starts_again(tmp_path):
    program = tmp_path / "without-0"
    make.start(program, "")
    (program / "half.go").write_text("left by the interrupted session\n")
    make.start(program, "")
    assert [file.name for file in program.iterdir()] == [".git"]


class NoContainer:
    def __init__(self, image, program):
        pass

    def __enter__(self):
        return "name"

    def __exit__(self, *_):
        pass

import json

import make
import measures


def result(call: str, text: str) -> str:
    return json.dumps({"message": {"content": [{"type": "tool_result", "tool_use_id": call, "content": text}]}}) + "\n"


def test_the_text_that_subagents_read_counts_too(tmp_path):
    subagents = tmp_path / "project/s1/subagents"
    subagents.mkdir(parents=True)
    (tmp_path / "project/s1.jsonl").write_text(result("a", "12345") + result("a", "12345"))
    (subagents / "agent-1.jsonl").write_text(result("b", "123"))
    assert make.characters_read("s1", tmp_path) == 8


def test_the_record_says_which_agent_and_model_made_it(tmp_path):
    (tmp_path / "project").mkdir()
    answer = {"version": "2.1.358", "message": {"model": "claude-sonnet-5-6", "content": []}}
    (tmp_path / "project/s1.jsonl").write_text(json.dumps({"type": "mode"}) + "\n" + json.dumps(answer) + "\n")
    assert make.made_by("s1", tmp_path) == "Claude Code 2.1.358, claude-sonnet-5-6"


def test_an_interrupted_program_goes_on_after_its_last_finished_request(tmp_path, monkeypatch):
    example, program = tmp_path / "example", tmp_path / "without-0"
    example.mkdir()
    requests = "# Requests\n\n## Environment\n\nGo.\n\n## Request 1\n\nfirst\n\n## Request 2\n\nsecond\n"
    (example / "requests.md").write_text(requests)

    given = []

    def session(program, prompt, container):
        given.append(prompt.split()[0])
        (program / f"{prompt.split()[0]}.go").write_text("x\n")
        return {"result": "done", "made by": "an agent", "cost": 1, "characters": 2}

    monkeypatch.setattr(make, "session", session)
    monkeypatch.setattr(make, "Container", NoContainer)
    monkeypatch.setattr(measures, "failed_checks", lambda image, program, number: [])

    [finished, *_] = make.make(example, "image", program, "", [])
    (program / "half.go").write_text("left by the interrupted session\n")
    given.clear()
    [both] = make.make(example, "image", program, "", finished)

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

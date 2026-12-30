import json

from make import agent


def result(call: str, text: str) -> str:
    return json.dumps({"message": {"content": [{"type": "tool_result", "tool_use_id": call, "content": text}]}}) + "\n"


def test_the_text_that_subagents_read_counts_too(tmp_path):
    subagents = tmp_path / "project/s1/subagents"
    subagents.mkdir(parents=True)
    (tmp_path / "project/s1.jsonl").write_text(result("a", "12345") + result("a", "12345"))
    (subagents / "agent-1.jsonl").write_text(result("b", "123"))
    assert agent.characters_read("s1", tmp_path) == 8


def test_the_record_says_which_agent_and_model_made_it(tmp_path):
    (tmp_path / "project").mkdir()
    answer = {"version": "2.1.358", "message": {"model": "claude-sonnet-5-6", "content": []}}
    (tmp_path / "project/s1.jsonl").write_text(json.dumps({"type": "mode"}) + "\n" + json.dumps(answer) + "\n")
    assert agent.made_by("s1", tmp_path) == "Claude Code 2.1.358, claude-sonnet-5-6"


def test_a_session_gets_nothing_from_the_session_around_it(monkeypatch):
    monkeypatch.setenv("CLAUDE_EFFORT", "high")
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", "/login")
    env = agent.clean_environment()
    assert "CLAUDE_EFFORT" not in env
    assert env["CLAUDE_CONFIG_DIR"] == "/login"
    assert env["CLAUDE_CODE_DISABLE_AUTO_MEMORY"] == "1"

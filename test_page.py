"""The page has copies, links and sources in this repository, and this keeps them true."""

import re
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).parent
sys.path.append(str(ROOT / "measuring"))
from compare import CHANCE, MEASURES, ONE_CHECK, SHARE, compare

PAGE = (ROOT / "LCP.md").read_text(encoding="utf-8")
SOURCES = (ROOT / "SOURCES.md").read_text(encoding="utf-8")
DOCUMENTS = [path for path in ROOT.glob("**/*.md") if not {".venv", "with", "without"} & {*path.parts}]


def test_the_page_stands_alone():
    links = re.findall(r"\]\(|https?://|`[^`]+\.md`", PAGE)
    assert links == [], "LCP.md is copied into projects without the rest of this repository, so it can't point to anything"


@pytest.mark.parametrize("example", ["website", "expenses"])
def test_the_examples_were_made_with_the_page(example):
    copy = f"examples/{example}/with/AGENTS.md"
    same = (ROOT / copy).read_text(encoding="utf-8") == PAGE
    assert same, (
        f"{copy} isn't LCP.md. After a change of the page, CONTRIBUTING.md says how the examples are made again"
    )


def test_the_readme_gets_the_version_of_the_page():
    [version] = re.findall(r"^# .+ (\d+\.\d+\.\d+)$", PAGE, re.M)
    commands = re.findall(r"low-context-programming/v([\d.]+)/", (ROOT / "README.md").read_text(encoding="utf-8"))
    assert commands and {*commands} == {version}, f"README.md gets {commands}, and the title of LCP.md says {version}"


def test_the_limits_of_a_comparison_are_those_of_the_tool():
    text = (ROOT / "CONTRIBUTING.md").read_text(encoding="utf-8")
    rows = re.findall(r"^   \| \d \| (.+?) \| (.+?) \|$", text, re.M)
    limits = [f"{SHARE:.0%}".replace("%", " %")] * (len(MEASURES) - 1)
    assert [name for name, _ in rows] == list(MEASURES), "CONTRIBUTING.md and measuring/compare have other measures"
    assert [limit for _, limit in rows] == ["one more or one less, on average", *limits] and ONE_CHECK == 1
    assert "one case of ten" in text and CHANCE == 0.1


def test_the_readme_has_the_results_of_the_examples():
    table, _ = compare("without", "with", [ROOT / f"examples/{name}/results.json" for name in ("expenses", "website")])
    assert table in (ROOT / "README.md").read_text(encoding="utf-8"), f"README.md should have this table:\n{table}"


def test_every_rule_has_a_source():
    rules = re.findall(r"^(\d+)\. ", PAGE, re.M)
    rows = re.findall(r"^\| ([\w, ]+) \|", SOURCES, re.M)
    sourced = {number for row in rows for number in re.findall(r"\d+", row)}
    assert set(rules) - sourced == set(), "SOURCES.md has no row for these rules"


@pytest.mark.parametrize("document", DOCUMENTS, ids=lambda path: path.relative_to(ROOT).as_posix())
def test_links_inside_the_repository_lead_somewhere(document):
    links = re.findall(r"\]\((?!https?://|#)([^)#]+)", document.read_text(encoding="utf-8"))
    assert [link for link in links if not (document.parent / link).exists()] == []

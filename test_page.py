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


@pytest.mark.parametrize("copy", ["AGENTS.md", "examples/website/with/AGENTS.md", "examples/expenses/with/AGENTS.md"])
def test_every_copy_is_the_page(copy):
    same = (ROOT / copy).read_text(encoding="utf-8") == PAGE
    assert same, (
        f"{copy} isn't LCP.md. After a change of the page, CONTRIBUTING.md says how the examples are made again"
    )


def test_the_package_is_the_page():
    _, _, text = (ROOT / ".apm/instructions/lcp.instructions.md").read_text(encoding="utf-8").split("---\n", 2)
    assert text.strip() == PAGE.strip(), "Below its heading, .apm/instructions/lcp.instructions.md isn't LCP.md"


def test_the_readme_installs_the_version_of_the_package():
    [version] = re.findall(r"^version: (.+)$", (ROOT / "apm.yml").read_text(encoding="utf-8"), re.M)
    installed = re.findall(r"low-context-programming[/#]v([\d.]+)", (ROOT / "README.md").read_text(encoding="utf-8"))
    assert installed and {*installed} == {version}, f"README.md installs {installed}, and apm.yml says {version}"


def test_the_limits_of_a_comparison_are_those_of_the_tool():
    text = (ROOT / "CONTRIBUTING.md").read_text(encoding="utf-8")
    rows = re.findall(r"^   \| \d \| (.+?) \| (.+?) \|$", text, re.M)
    limits = [f"{SHARE:.0%}".replace("%", " %")] * (len(MEASURES) - 1)
    assert [name for name, _ in rows] == list(MEASURES), "CONTRIBUTING.md and compare.py have other measures"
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

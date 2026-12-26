from pathlib import Path

import measures


def broken(text: str) -> list[str]:
    return [measures.break_at(text, match.span()) for match in measures.breakable(text)]


def test_an_operator_is_exchanged_for_one_that_differs_at_the_limit():
    assert broken("if total >= limit {") == ["if total > limit {"]


def test_a_number_grows_by_one():
    assert broken("const from = 12;") == ["const from = 13;"]


def test_comments_imports_and_styles_are_not_broken():
    assert broken('// at most 5\nimport x from "y2";\n<style>\na { margin: 0 }\n</style>') == []


def test_tests_and_settings_are_no_code_of_the_program():
    assert measures.is_test(Path("src/order/order.test.ts"))
    assert measures.is_test(Path("ledger/ledger_test.go"))
    assert measures.is_test(Path("src/news/fixtures/post.ts"))
    assert not measures.is_test(Path("src/order/latest.ts"))
    assert not measures.is_code(Path("astro.config.mjs"))


def test_only_the_code_files_that_the_last_change_touched_are_read(tmp_path):
    measures.git(tmp_path, "init", "-q")
    (tmp_path / "a.go").write_text("one\ntwo\n\n")
    (tmp_path / "b.go").write_text("one\n")
    measures.commit(tmp_path, "Request 1")
    (tmp_path / "a.go").write_text("one\ntwo\n\nthree\n")
    (tmp_path / "a_test.go").write_text("one\n")
    (tmp_path / "README.md").write_text("one\n")
    measures.commit(tmp_path, "Request 2")
    assert measures.lines_of_last_change(tmp_path) == 3


def test_code_in_functions_with_more_than_ten_branches_is_complex(tmp_path):
    measures.git(tmp_path, "init", "-q")
    branches = "\n".join(f"\tif x == {n} {{ return {n} }}" for n in range(11))
    (tmp_path / "a.go").write_text(f"package a\n\nfunc f(x int) int {{\n{branches}\n\treturn 0\n}}\n")
    measures.commit(tmp_path, "Request 1")
    assert measures.complex_code(tmp_path) == 1

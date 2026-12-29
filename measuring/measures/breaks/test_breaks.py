from measures.breaks import break_at, breakable


def broken(text: str) -> list[str]:
    return [break_at(text, match.span()) for match in breakable(text)]


def test_an_operator_is_exchanged_for_one_that_differs_at_the_limit():
    assert broken("if total >= limit {") == ["if total > limit {"]


def test_a_number_grows_by_one():
    assert broken("const from = 12;") == ["const from = 13;"]


def test_comments_imports_and_styles_are_not_broken():
    assert broken('// at most 5\nimport x from "y2";\n<style>\na { margin: 0 }\n</style>') == []

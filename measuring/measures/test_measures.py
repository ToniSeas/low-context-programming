import measures
import repository


def test_only_the_code_files_that_the_last_change_touched_are_read(tmp_path):
    repository.start(tmp_path)
    (tmp_path / "a.go").write_text("one\ntwo\n\n")
    (tmp_path / "b.go").write_text("one\n")
    repository.commit_request(tmp_path, 1)
    (tmp_path / "a.go").write_text("one\ntwo\n\nthree\n")
    (tmp_path / "a_test.go").write_text("one\n")
    (tmp_path / "README.md").write_text("one\n")
    repository.commit_request(tmp_path, 2)
    assert measures.lines_of_last_change(tmp_path) == 3


def test_code_in_functions_with_more_than_ten_branches_is_complex(tmp_path):
    repository.start(tmp_path)
    branches = "\n".join(f"\tif x == {n} {{ return {n} }}" for n in range(11))
    (tmp_path / "a.go").write_text(f"package a\n\nfunc f(x int) int {{\n{branches}\n\treturn 0\n}}\n")
    repository.commit_request(tmp_path, 1)
    assert measures.complex_code(tmp_path) == 1

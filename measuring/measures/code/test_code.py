from pathlib import Path

from measures.code import is_code, is_test


def test_tests_and_settings_are_no_code_of_the_program():
    assert is_test(Path("src/order/order.test.ts"))
    assert is_test(Path("ledger/ledger_test.go"))
    assert is_test(Path("src/news/fixtures/post.ts"))
    assert not is_test(Path("src/order/latest.ts"))
    assert not is_code(Path("astro.config.mjs"))

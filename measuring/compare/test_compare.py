from compare import chance, judge, verdict

LINES = "Lines to read for the last change, without tests"
CHECKS = "Checks that fail"


def test_groups_that_never_overlap_differ_rarely_by_chance():
    assert chance([([1, 2, 3], [7, 8, 9])]) == 0.1  # 2 of the 20 ways to split six programs


def test_equal_groups_differ_always_by_chance():
    assert chance([([1, 1], [1, 1])]) == 1


def test_a_large_drop_that_chance_rarely_gives_is_better():
    assert judge(LINES, [([100, 110, 120], [60, 70, 80])]) == "better"


def test_a_large_drop_that_chance_often_gives_is_no_difference():
    assert judge(LINES, [([50, 60, 190], [60, 70, 80])]) == "no difference"


def test_a_large_rise_that_chance_rarely_gives_is_worse():
    assert judge(LINES, [([60, 70, 80], [100, 110, 120])]) == "worse"


def test_a_large_rise_that_chance_often_gives_is_no_difference():
    assert judge(LINES, [([60, 70, 80], [50, 60, 190])]) == "no difference"


def test_nothing_that_stays_at_zero_differs():
    assert judge(LINES, [([0, 0, 0], [0, 0, 0])]) == "no difference"


def test_a_difference_below_a_fifth_does_not_count():
    assert judge(LINES, [([100, 100, 100], [85, 85, 85])]) == "no difference"


def test_one_more_failing_check_on_average_is_worse():
    assert judge(CHECKS, [([0, 0, 0], [1, 1, 1])]) == "worse"
    assert judge(CHECKS, [([0, 0, 0], [0, 1, 1])]) == "no difference"


def test_the_first_measure_that_differs_decides():
    assert verdict({CHECKS: "no difference", LINES: "better", "cost": "worse"}).startswith("Keep")
    assert verdict({CHECKS: "worse", LINES: "better"}).startswith("Drop")


def test_a_change_without_effect_has_to_shorten_or_correct_the_page():
    assert "only if" in verdict({CHECKS: "no difference", LINES: "no difference"})

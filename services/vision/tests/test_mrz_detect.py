import datetime as dt

from tests.fixtures import td1_lines
from vision.mrz_detect import find_td1, looks_legacy_cni, score
from vision.ocr import Line

TODAY = dt.date(2026, 10, 6)


def _lines(texts, conf=0.9):
    return [Line(t, conf) for t in texts]


def test_finds_mrz_among_noise():
    l1, l2, l3 = td1_lines()
    noise = ["REPUBLIQUE FRANCAISE", "<<", "ABC<DEF"]
    cand = find_td1(_lines([*noise, l1, l2, l3, "X"]), today=TODAY)
    assert cand is not None
    assert cand.td1.check_ratio == 1
    assert cand.td1.last_name == "DUPONT"
    assert cand.ocr_confidence == 0.9


def test_fits_spaced_long_and_short_lines():
    l1, l2, l3 = td1_lines()
    spaced = " ".join([l1[:10], l1[10:]])
    cand = find_td1(_lines(["KK" + spaced, l2 + "<<<", l3[:27]]), today=TODAY)
    assert cand is not None
    assert cand.td1.check_ratio == 1
    assert cand.td1.first_names == "JEANNE MARIE"


def test_prefers_best_window():
    good = td1_lines()
    bad = td1_lines(birth="950413")
    bad[1] = "950413" + good[1][6:]
    cand = find_td1(_lines([*bad, *good]), today=TODAY)
    assert cand.td1.check_ratio == 1
    assert score(cand) > 10


def test_none_when_absent():
    assert find_td1(_lines(["HELLO", "WORLD"])) is None
    assert find_td1(_lines(["X<" * 15] * 3)) is None


def test_legacy_cni_detection():
    legacy = "IDFRADUPONT<<<<<<<<<<<<<<<<<<<<<<<<<"
    assert looks_legacy_cni(_lines([legacy, "8806923102858CORINNE<<<<<<<6512068F4"]))
    assert not looks_legacy_cni(_lines(td1_lines()))

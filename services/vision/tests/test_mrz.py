import datetime as dt

import pytest

from tests.fixtures import td1_lines
from vision import mrz

TODAY = dt.date(2026, 10, 6)


@pytest.mark.parametrize(
    ("data", "digit"), [("L898902C3", "6"), ("740812", "2"), ("120415", "9"), ("<<<", "0")]
)
def test_check_digit_icao_examples(data, digit):
    assert mrz.check_digit(data) == digit


def test_parse_valid_td1():
    td1 = mrz.parse_td1(td1_lines(), today=TODAY)
    assert td1.document_code == "ID"
    assert td1.issuer == "FRA"
    assert td1.document_number == "X4RTBPFW4"
    assert td1.last_name == "DUPONT"
    assert td1.first_names == "JEANNE MARIE"
    assert td1.birth_date == dt.date(1995, 4, 12)
    assert td1.expiry_date == dt.date(2033, 1, 1)
    assert td1.sex == "F"
    assert td1.nationality == "FRA"
    assert td1.check_ratio == 1


def test_parse_corrects_letter_digit_confusions():
    l1, l2, l3 = td1_lines()
    l2 = l2.replace("950412", "95O4I2", 1)
    l3 = l3.replace("DUPONT", "DUP0NT")
    td1 = mrz.parse_td1([l1, l2, l3], today=TODAY)
    assert td1.birth_date == dt.date(1995, 4, 12)
    assert td1.last_name == "DUPONT"
    assert td1.checks["birth_date"]


def test_parse_reports_check_failures():
    l1, l2, l3 = td1_lines()
    l2 = "950413" + l2[6:]
    td1 = mrz.parse_td1([l1, l2, l3], today=TODAY)
    assert not td1.checks["birth_date"]
    assert not td1.checks["composite"]
    assert td1.check_ratio == 0.5


def test_parse_unknown_sex_and_bad_dates():
    l1, l2, l3 = td1_lines(birth="991399")
    l2 = l2[:7] + "X" + l2[8:]
    td1 = mrz.parse_td1([l1, l2, l3], today=TODAY)
    assert td1.sex == "<"
    assert td1.birth_date is None


@pytest.mark.parametrize("lines", [[], ["A" * 30] * 2, ["A" * 30, "A" * 29, "A" * 30]])
def test_parse_rejects_bad_shape(lines):
    with pytest.raises(ValueError, match="TD1"):
        mrz.parse_td1(lines)


@pytest.mark.parametrize(
    ("raw", "future", "expected"),
    [
        ("950412", False, dt.date(1995, 4, 12)),
        ("100101", False, dt.date(2010, 1, 1)),
        ("300101", False, dt.date(1930, 1, 1)),
        ("330101", True, dt.date(2033, 1, 1)),
        ("700101", True, dt.date(2070, 1, 1)),
        ("12345", False, None),
        ("12AB56", False, None),
        ("951341", False, None),
    ],
)
def test_parse_date(raw, future, expected):
    assert mrz.parse_date(raw, future=future, today=TODAY) == expected


def test_parse_date_defaults_to_today():
    assert mrz.parse_date("000101", future=False) == dt.date(2000, 1, 1)


def test_parse_date_far_past_expiry_moves_forward():
    assert mrz.parse_date("200101", future=True, today=dt.date(2090, 1, 1)) == dt.date(2120, 1, 1)


def test_normalize_line():
    assert mrz.normalize_line("id fra«x4 \u2039é") == "IDFRA<<X4<<"


def test_fix_name_fillers():
    assert mrz.fix_name_fillers("DUPONT<<JEANNE<<KK<K<<") == "DUPONT<<JEANNE<<<<<<<<"
    assert mrz.fix_name_fillers("NOVAK<<ERIK<<<") == "NOVAK<<ERIK<<<"
    assert mrz.fix_name_fillers("KKK") == "KKK"
    assert mrz.fix_name_fillers("ERIK<KK<") == "ERIK<<<<"


def test_char_value():
    assert mrz.char_value("7") == 7
    assert mrz.char_value("A") == 10
    assert mrz.char_value("Z") == 35
    assert mrz.char_value("<") == 0

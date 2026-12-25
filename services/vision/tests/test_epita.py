import datetime as dt
import time

import pytest

from vision import epita
from vision.ocr import Line

TODAY = dt.date(2026, 10, 6)


def _lines(*texts, conf=0.8):
    return [Line(t, conf) for t in texts]


def test_detects_card_keywords():
    assert epita.is_epita_card(_lines("École EPITA", "x"))
    assert epita.is_epita_card(_lines("Carte d'étudiant"))
    assert not epita.is_epita_card(_lines("Bibliothèque"))


def test_labelled_fields():
    res = epita.extract(
        _lines("EPITA", "Nom : Durand", "Prénom: Élodie", "Né le 03/07/2004"), today=TODAY
    )
    assert (res.first_name, res.last_name) == ("Élodie", "Durand")
    assert res.birth_date == dt.date(2004, 7, 3)
    assert res.confidence["birth_date"] == 0.85 * 0.8
    assert res.confidence["last_name"] == 0.85 * 0.8


def test_first_last_line():
    res = epita.extract(_lines("EPITA", "Jean-Luc MARTIN", "2025-2026"), today=TODAY)
    assert (res.first_name, res.last_name) == ("Jean-Luc", "MARTIN")
    assert res.birth_date is None
    assert res.confidence["first_name"] == 0.6 * 0.8


def test_last_first_line_and_unlabelled_date():
    res = epita.extract(_lines("LE GOFF Anne", "12.01.2003", "valide 01/09/2026"), today=TODAY)
    assert (res.first_name, res.last_name) == ("Anne", "LE GOFF")
    assert res.birth_date == dt.date(2003, 1, 12)
    assert res.confidence["birth_date"] == 0.5 * 0.8


def test_two_capitalised_words_fallback():
    res = epita.extract(_lines("EPITA PARIS", "Lucie Bernard"), today=TODAY)
    assert (res.first_name, res.last_name) == ("Lucie", "Bernard")
    assert res.confidence["first_name"] == 0.4 * 0.8


def test_label_with_partial_fallback():
    res = epita.extract(_lines("Nom: Petit", "Paul ROUX"), today=TODAY)
    assert res.last_name == "Petit"
    assert res.first_name == "Paul"


def test_rejects_stopwords_and_bad_dates():
    res = epita.extract(_lines("Carte Etudiant", "Nom: EPITA", "31/02/2004", "01/01/1900"))
    assert res.first_name is None
    assert res.last_name is None
    assert res.birth_date is None


@pytest.mark.parametrize(
    ("line", "first", "last"),
    [
        ("Jean Luc DE LA TOUR", "Jean Luc", "DE LA TOUR"),
        ("DE LA TOUR Jean-Luc Marie", "Jean-Luc Marie", "DE LA TOUR"),
        ("O'NEIL McKenzie", "McKenzie", "O'NEIL"),
        ("A- B- CD", "A- B-", "CD"),  # A word fitting both parts goes to the first one.
        ("Jean MARTIN 2025", None, None),
        ("Jean", None, None),
        ("jean MARTIN", None, None),
    ],
)
def test_name_lines(line, first, last):
    res = epita.extract(_lines(line), today=TODAY)
    assert (res.first_name, res.last_name) == (first, last)


@pytest.mark.parametrize(
    "line",
    [
        "A" * 5000 + " " + "a" * 5000 + "!",
        "Ab" * 5000 + "!",
        "Ab " * 5000 + "!",
        "AB " * 5000 + "!",
        "A- " * 5000 + "!",
        "NOM" + " " * 5000 + ":",
    ],
)
def test_long_lines_are_matched_in_linear_time(line):
    start = time.perf_counter()
    epita.extract(_lines("EPITA", line), today=TODAY)
    assert time.perf_counter() - start < 1

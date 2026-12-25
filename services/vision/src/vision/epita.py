"""EPITA student card heuristics (no MRZ).

The real card layout has not been sampled yet: every layout assumption lives in
`Layout` so it can be tuned once anonymised sample cards are available.
"""

import datetime as dt
import itertools
import re
import unicodedata
from dataclasses import dataclass, field

from vision.ocr import Line

_DATE = re.compile(r"\b(\d{1,2})\s?[/.\-]\s?(\d{1,2})\s?[/.\-]\s?(\d{4})\b")
_NAME_WORD = r"[A-ZÀ-Ý][A-Za-zÀ-ÿ'\-]+"
_FIRST_WORD = re.compile(r"(?:[A-ZÀ-Ý][a-zà-ÿ'\-]+)+")
_LAST_WORD = re.compile(r"[A-ZÀ-Ý'\-]{2,}")
_TWO_WORDS = re.compile(rf"^({_NAME_WORD})\s+({_NAME_WORD})$")


@dataclass(frozen=True)
class Layout:
    """Tunable assumptions about the EPITA student card.

    Attributes:
        keywords: Accent-free uppercase markers identifying the card.
        last_name_labels: Regexes capturing the last name after its label.
        first_name_labels: Regexes capturing the first name after its label.
        birth_labels: Accent-free uppercase markers of the birth date line.
        stopwords: Accent-free uppercase words that are never names.
        min_age: Minimum plausible age of a student.
        max_age: Maximum plausible age of a student.
    """

    keywords: tuple[str, ...] = ("EPITA", "IONIS", "CARTE ETUDIANT", "CARTE D'ETUDIANT")
    last_name_labels: tuple[str, ...] = (r"^(?:NOM|LAST\s*NAME|SURNAME)\s*[:.\-]?\s*(.+)$",)
    first_name_labels: tuple[str, ...] = (
        r"^(?:PRENOMS?|FIRST\s*NAMES?|GIVEN\s*NAMES?)\s*[:.\-]?\s*(.+)$",
    )
    birth_labels: tuple[str, ...] = ("NE LE", "NEE LE", "NAISSANCE", "BIRTH", "DOB")
    stopwords: frozenset[str] = field(
        default_factory=lambda: frozenset(
            {
                "EPITA",
                "IONIS",
                "CARTE",
                "ETUDIANT",
                "STUDENT",
                "CARD",
                "ECOLE",
                "SCHOOL",
                "INGENIEURS",
                "INFORMATIQUE",
                "ANNEE",
                "VALIDE",
                "VALIDITE",
                "PROMO",
                "PROMOTION",
                "KREMLIN",
                "BICETRE",
                "PARIS",
                "LYON",
                "RENNES",
                "TOULOUSE",
                "STRASBOURG",
            }
        )
    )
    min_age: int = 14
    max_age: int = 80


@dataclass
class Result:
    """Fields extracted from the card, each with a confidence in [0, 1]."""

    first_name: str | None = None
    last_name: str | None = None
    birth_date: dt.date | None = None
    confidence: dict[str, float] = field(default_factory=dict)


def fold(text: str) -> str:
    """Uppercases and strips accents (for keyword matching only)."""
    nfkd = unicodedata.normalize("NFKD", text)
    return "".join(c for c in nfkd if not unicodedata.combining(c)).upper()


def is_epita_card(lines: list[Line], layout: Layout = Layout()) -> bool:
    """Reports whether any card keyword appears in the OCR text."""
    text = " ".join(fold(ln.text) for ln in lines)
    return any(k in text for k in layout.keywords)


def _is_name(text: str, layout: Layout) -> bool:
    words = fold(text).replace("-", " ").split()
    return bool(words) and not any(w in layout.stopwords for w in words)


def _labelled(lines: list[Line], patterns: tuple[str, ...]) -> tuple[str, float] | None:
    for ln in lines:
        folded = fold(ln.text.strip())
        for pat in patterns:
            m = re.match(pat, folded)
            if m:
                start = len(folded) - len(m.group(1))
                return ln.text.strip()[start:].strip(" :.-"), ln.confidence
    return None


def _split_words(text: str, head: re.Pattern, tail: re.Pattern) -> tuple[str, str] | None:
    """Splits text into the most words matching head, then words matching tail.

    Linear in the length of text: a single regex for the whole line backtracks exponentially.
    """
    words = text.split()
    heads = sum(1 for _ in itertools.takewhile(head.fullmatch, words))
    tails = sum(1 for _ in itertools.takewhile(tail.fullmatch, reversed(words)))
    cut = min(heads, len(words) - 1)
    if cut < 1 or cut + tails < len(words):
        return None
    return " ".join(words[:cut]), " ".join(words[cut:])


def _full_name(text: str) -> tuple[str, str, float] | None:
    """Returns the first name, last name and confidence factor of a line that looks like a name."""
    if m := _split_words(text, _FIRST_WORD, _LAST_WORD):
        return m[0], m[1], 0.6
    if m := _split_words(text, _LAST_WORD, _FIRST_WORD):
        return m[1], m[0], 0.6
    if m := _TWO_WORDS.match(text):
        return m[1], m[2], 0.4
    return None


def _names(lines: list[Line], layout: Layout, res: Result) -> None:
    last = _labelled(lines, layout.last_name_labels)
    first = _labelled(lines, layout.first_name_labels)
    if last and _is_name(last[0], layout):
        res.last_name, res.confidence["last_name"] = last[0], 0.85 * last[1]
    if first and _is_name(first[0], layout):
        res.first_name, res.confidence["first_name"] = first[0], 0.85 * first[1]
    if res.last_name and res.first_name:
        return
    for ln in lines:
        text = " ".join(ln.text.split())
        if not _is_name(text, layout):
            continue
        if name := _full_name(text):
            first_name, last_name, factor = name
            if not res.first_name:
                res.first_name, res.confidence["first_name"] = first_name, factor * ln.confidence
            if not res.last_name:
                res.last_name, res.confidence["last_name"] = last_name, factor * ln.confidence
            return


def _birth_date(lines: list[Line], layout: Layout, today: dt.date, res: Result) -> None:
    best: tuple[float, dt.date] | None = None
    for ln in lines:
        labelled = any(lbl in fold(ln.text) for lbl in layout.birth_labels)
        for d, m, y in _DATE.findall(ln.text):
            try:
                date = dt.date(int(y), int(m), int(d))
            except ValueError:
                continue
            age = (today - date).days / 365.25
            if not layout.min_age <= age <= layout.max_age:
                continue
            score = (0.85 if labelled else 0.5) * ln.confidence
            if best is None or score > best[0]:
                best = (score, date)
    if best:
        res.confidence["birth_date"], res.birth_date = best


def extract(lines: list[Line], layout: Layout = Layout(), today: dt.date | None = None) -> Result:
    """Extracts names and birth date from OCR lines of an EPITA card.

    Args:
        lines: OCR lines in reading order.
        layout: Layout assumptions.
        today: Reference date (for tests).

    Returns:
        The extracted fields (missing ones are None).
    """
    res = Result()
    _names(lines, layout, res)
    _birth_date(lines, layout, today or dt.date.today(), res)
    return res

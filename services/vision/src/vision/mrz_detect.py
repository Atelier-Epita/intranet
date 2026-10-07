"""Locates a TD1 MRZ among OCR lines and picks the best-validating candidate."""

import datetime as dt
from dataclasses import dataclass

from vision import mrz
from vision.ocr import Line

_MIN_LEN = 24
_MAX_LEN = 36
_LEGACY_LEN = 36


@dataclass(frozen=True)
class Candidate:
    """A parsed MRZ with the OCR lines it came from.

    Attributes:
        td1: Parsed MRZ.
        lines: Source OCR lines (line 1, 2, 3).
    """

    td1: mrz.TD1
    lines: tuple[Line, Line, Line]

    @property
    def ocr_confidence(self) -> float:
        """Mean OCR confidence of the three lines."""
        return sum(ln.confidence for ln in self.lines) / 3


def _fit(s: str, first: bool) -> str:
    if first:
        for start in ("IDFRA", "ID", "I<"):
            idx = s.find(start)
            if 0 < idx <= len(s) - mrz.TD1_LEN:
                s = s[idx:]
                break
    while len(s) > mrz.TD1_LEN and s.endswith("<"):
        s = s[:-1]
    return s[: mrz.TD1_LEN].ljust(mrz.TD1_LEN, "<")


def _plausible(s: str) -> bool:
    return _MIN_LEN <= len(s) <= _MAX_LEN and "<" in s


def find_td1(lines: list[Line], today: dt.date | None = None) -> Candidate | None:
    """Returns the best TD1 candidate among consecutive plausible OCR lines.

    Args:
        lines: OCR lines in reading order.
        today: Reference date for century resolution.

    Returns:
        The candidate with the most validated check digits, or None.
    """
    norm = [(mrz.normalize_line(ln.text), ln) for ln in lines]
    plausible = [(s, ln) for s, ln in norm if _plausible(s)]
    best: Candidate | None = None
    for i in range(len(plausible) - 2):
        window = plausible[i : i + 3]
        fitted = [_fit(s, idx == 0) for idx, (s, _) in enumerate(window)]
        if not fitted[0].startswith("I"):
            continue
        td1 = mrz.parse_td1(fitted, today=today)
        cand = Candidate(td1, (window[0][1], window[1][1], window[2][1]))
        if best is None or score(cand) > score(best):
            best = cand
    return best


def score(c: Candidate) -> float:
    """Ranks candidates: validated check digits first, then OCR confidence."""
    return c.td1.check_ratio * 10 + c.ocr_confidence


def looks_legacy_cni(lines: list[Line]) -> bool:
    """Detects the pre-2021 French CNI MRZ (2 lines x 36 characters, "IDFRA...")."""
    norm = [mrz.normalize_line(ln.text) for ln in lines]
    return any(s.startswith("IDFRA") and len(s) >= _LEGACY_LEN - 2 for s in norm)

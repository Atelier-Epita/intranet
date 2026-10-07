"""ICAO 9303 TD1 machine readable zone parsing (3 lines x 30 characters)."""

import datetime as dt
from dataclasses import dataclass, field

TD1_LEN = 30
_WEIGHTS = (7, 3, 1)
# Common OCR confusions, applied according to the expected character class.
_TO_DIGIT = str.maketrans("OQDUIZSBGLA", "00001258614")
_TO_ALPHA = str.maketrans("012586", "OIZSBG")


def char_value(c: str) -> int:
    """Returns the ICAO value of an MRZ character."""
    if c.isdigit():
        return int(c)
    if "A" <= c <= "Z":
        return ord(c) - ord("A") + 10
    return 0


def check_digit(data: str) -> str:
    """Computes the ICAO 9303 check digit of data."""
    return str(sum(char_value(c) * _WEIGHTS[i % 3] for i, c in enumerate(data)) % 10)


def _digits(s: str) -> str:
    return s.translate(_TO_DIGIT)


def _alpha(s: str) -> str:
    return s.translate(_TO_ALPHA)


@dataclass
class TD1:
    """Parsed TD1 MRZ.

    Attributes:
        document_code: Two letters, "ID" for identity cards.
        issuer: Issuing state (ISO 3166-1 alpha-3, "FRA").
        document_number: Document number (fillers removed).
        birth_date: Birth date, None when invalid.
        expiry_date: Expiry date, None when invalid.
        sex: "M", "F" or "<".
        nationality: Nationality code.
        last_name: Surname(s), space separated.
        first_names: Given names, space separated.
        checks: Name of each check digit -> whether it validated.
    """

    document_code: str
    issuer: str
    document_number: str
    birth_date: dt.date | None
    expiry_date: dt.date | None
    sex: str
    nationality: str
    last_name: str
    first_names: str
    checks: dict[str, bool] = field(default_factory=dict)

    @property
    def check_ratio(self) -> float:
        """Fraction of check digits that validated."""
        return sum(self.checks.values()) / len(self.checks) if self.checks else 0.0


def parse_date(yymmdd: str, *, future: bool, today: dt.date | None = None) -> dt.date | None:
    """Parses an MRZ YYMMDD date.

    Args:
        yymmdd: Six digits.
        future: True for expiry dates (century chosen forward), False for birth dates.
        today: Reference date (for tests).

    Returns:
        The date, or None when malformed.
    """
    if len(yymmdd) != 6 or not yymmdd.isdigit():
        return None
    today = today or dt.date.today()
    yy, mm, dd = int(yymmdd[:2]), int(yymmdd[2:4]), int(yymmdd[4:])
    century = today.year // 100 * 100
    year = century + yy
    if not future and year > today.year:
        year -= 100
    if future and year < today.year - 50:
        year += 100
    try:
        return dt.date(year, mm, dd)
    except ValueError:
        return None


def _names(line3: str) -> tuple[str, str]:
    surname, _, given = line3.partition("<<")
    clean = lambda s: " ".join(p for p in s.replace("<", " ").split() if p)  # noqa: E731
    return clean(_alpha(surname)), clean(_alpha(given))


def normalize_line(raw: str) -> str:
    """Uppercases, drops spaces and maps look-alike filler characters to "<"."""
    s = raw.upper().replace(" ", "").replace("«", "<<")
    return "".join(c if c.isascii() and (c.isalnum() or c == "<") else "<" for c in s)


def fix_name_fillers(line3: str) -> str:
    """Repairs trailing fillers misread as "K" (e.g. "JEANNE<<KK<K<<" -> "JEANNE<<<<<<<<").

    Only the trailing run of "K"/"<" is rewritten, after its first "<", so a genuine
    name ending with K is kept.
    """
    stripped = line3.rstrip("K<")
    tail = line3[len(stripped) :]
    first = tail.find("<")
    if first < 0:
        return line3
    return stripped + tail[:first] + "<" * (len(tail) - first)


def parse_td1(lines: list[str], today: dt.date | None = None) -> TD1:
    """Parses and validates a TD1 MRZ.

    Args:
        lines: The three MRZ lines (already normalised, 30 characters each).
        today: Reference date for century resolution.

    Returns:
        The parsed MRZ, with check digit results.

    Raises:
        ValueError: If the lines do not have the TD1 shape.
    """
    if len(lines) != 3 or any(len(ln) != TD1_LEN for ln in lines):
        raise ValueError("TD1 needs 3 lines of 30 characters")
    l1, l2, l3 = lines
    doc_code, issuer = _alpha(l1[0:2]), _alpha(l1[2:5])
    number, number_cd = l1[5:14], _digits(l1[14])
    birth, birth_cd = _digits(l2[0:6]), _digits(l2[6])
    sex = l2[7]
    expiry, expiry_cd = _digits(l2[8:14]), _digits(l2[14])
    nationality = _alpha(l2[15:18])
    composite = l1[5:14] + number_cd + l1[15:30] + birth + birth_cd + expiry + expiry_cd + l2[18:29]
    checks = {
        "document_number": check_digit(number) == number_cd,
        "birth_date": check_digit(birth) == birth_cd,
        "expiry_date": check_digit(expiry) == expiry_cd,
        "composite": check_digit(composite) == _digits(l2[29]),
    }
    last, first = _names(fix_name_fillers(l3))
    return TD1(
        document_code=doc_code,
        issuer=issuer,
        document_number=number.replace("<", ""),
        birth_date=parse_date(birth, future=False, today=today),
        expiry_date=parse_date(expiry, future=True, today=today),
        sex=sex if sex in ("M", "F") else "<",
        nationality=nationality,
        last_name=last,
        first_names=first,
        checks=checks,
    )

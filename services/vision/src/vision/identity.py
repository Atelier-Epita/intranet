"""Identity document extraction: French CNI (TD1 MRZ) and EPITA student cards."""

import datetime as dt
from dataclasses import asdict, dataclass, field
from enum import StrEnum

from PIL import Image

from vision import epita, images, mrz_detect
from vision.ocr import MRZ_WHITELIST, Line, Tesseract

FIELDS = ("first_name", "last_name", "birth_date")
# (kept height ratio, rotation, OCR width): tried in order until all check digits pass.
_MRZ_ATTEMPTS = ((0.5, 0, 1200), (1.0, 0, 1200), (0.5, 0, 800), (0.5, 180, 1200))


class Kind(StrEnum):
    """Requested document kind."""

    AUTO = "auto"
    FR_ID_CARD = "fr_id_card"
    EPITA_CARD = "epita_card"


@dataclass
class Extraction:
    """Extraction result returned to the caller (never stored nor logged)."""

    document_type: str = "unknown"
    first_name: str | None = None
    last_name: str | None = None
    birth_date: str | None = None
    confidence: float = 0.0
    fields_confidence: dict[str, float] = field(default_factory=lambda: dict.fromkeys(FIELDS, 0.0))
    warnings: list[str] = field(default_factory=list)

    def to_dict(self) -> dict:
        """Returns the JSON-serialisable representation."""
        return asdict(self)


def _round(x: float) -> float:
    return round(min(1.0, max(0.0, x)), 3)


class IdentityExtractor:
    """Runs the MRZ and card heuristics pipelines."""

    def __init__(
        self,
        tesseract: Tesseract,
        mrz_lang: str,
        text_lang: str,
        layout: epita.Layout | None = None,
    ) -> None:
        """Creates an extractor.

        Args:
            tesseract: OCR runner.
            mrz_lang: Tesseract language for MRZ lines.
            text_lang: Tesseract languages for generic text.
            layout: EPITA card layout assumptions.
        """
        self.tess = tesseract
        self.mrz_lang = mrz_lang
        self.text_lang = text_lang
        self.layout = layout or epita.Layout()

    def extract(self, img: Image.Image, kind: Kind, today: dt.date | None = None) -> Extraction:
        """Extracts identity fields from a document photo.

        Args:
            img: Decoded RGB image.
            kind: Requested document kind.
            today: Reference date (for tests).

        Returns:
            The extraction; unrecognised documents yield document_type "unknown".
        """
        out = Extraction()
        if kind in (Kind.AUTO, Kind.FR_ID_CARD):
            if self._fr_id_card(img, out, today):
                return out
            if kind is Kind.FR_ID_CARD:
                return out
        lines = self.tess.lines(images.for_ocr(img), self.text_lang, psm=3)
        if kind is Kind.EPITA_CARD or epita.is_epita_card(lines, self.layout):
            self._epita(lines, out, today)
            if not epita.is_epita_card(lines, self.layout):
                out.warnings.append("epita_keywords_not_found")
        elif "fr_id_card_pre_2021_not_supported" not in out.warnings:
            out.warnings.append("document_not_recognized")
        return out

    def _find_mrz(
        self, img: Image.Image, today: dt.date | None
    ) -> tuple[mrz_detect.Candidate | None, bool]:
        best, legacy = None, False
        for ratio, angle, width in _MRZ_ATTEMPTS:
            band = img.rotate(angle, expand=True) if angle else img
            band = images.for_ocr(images.bottom_band(band, ratio) if ratio < 1 else band, width)
            lines = self.tess.lines(band, self.mrz_lang, psm=6, whitelist=MRZ_WHITELIST)
            cand = mrz_detect.find_td1(lines, today=today)
            if cand and (best is None or mrz_detect.score(cand) > mrz_detect.score(best)):
                best = cand
            legacy = legacy or mrz_detect.looks_legacy_cni(lines)
            if best and best.td1.check_ratio == 1:
                break
        return best, legacy

    def _fr_id_card(self, img: Image.Image, out: Extraction, today: dt.date | None) -> bool:
        best, legacy = self._find_mrz(img, today)
        if best is None or best.td1.check_ratio < 0.5:
            out.warnings.append("fr_id_card_pre_2021_not_supported" if legacy else "mrz_not_found")
            return False
        td1 = best.td1
        out.document_type = (
            "fr_id_card" if td1.issuer == "FRA" and td1.document_code == "ID" else "unknown"
        )
        if out.document_type == "unknown":
            out.warnings.append("mrz_not_fr_id_card")
        out.first_name = td1.first_names or None
        out.last_name = td1.last_name or None
        out.birth_date = td1.birth_date.isoformat() if td1.birth_date else None
        name_conf = best.lines[2].confidence
        birth_ok = td1.checks["birth_date"] and td1.birth_date is not None
        out.fields_confidence = {
            "first_name": _round(name_conf if out.first_name else 0),
            "last_name": _round(name_conf if out.last_name else 0),
            "birth_date": _round(best.lines[1].confidence if birth_ok else 0.2),
        }
        out.confidence = _round(0.6 * td1.check_ratio + 0.4 * best.ocr_confidence)
        if not all(td1.checks.values()):
            out.warnings.append("mrz_check_digit_mismatch")
        if td1.expiry_date and td1.expiry_date < (today or dt.date.today()):
            out.warnings.append("document_expired")
        out.warnings.append("names_not_checksummed")
        return out.document_type == "fr_id_card"

    def _epita(self, lines: list[Line], out: Extraction, today: dt.date | None) -> None:
        res = epita.extract(lines, self.layout, today=today)
        out.document_type = "epita_card"
        out.warnings = []
        out.first_name, out.last_name = res.first_name, res.last_name
        out.birth_date = res.birth_date.isoformat() if res.birth_date else None
        out.fields_confidence = {f: _round(res.confidence.get(f, 0.0)) for f in FIELDS}
        found = [out.fields_confidence[f] for f in FIELDS if getattr(out, f)]
        names = [out.fields_confidence[f] for f in ("first_name", "last_name")]
        out.confidence = _round(0.9 * sum(names) / 2) if found else 0.0
        if out.birth_date is None:
            out.warnings.append("birth_date_not_found")
        if not (out.first_name and out.last_name):
            out.warnings.append("name_not_found")

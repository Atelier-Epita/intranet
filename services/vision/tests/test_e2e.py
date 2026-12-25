"""End-to-end tests with the real Tesseract binary on synthetic images."""

import datetime as dt
import shutil

import pytest

from tests.conftest import auth_headers
from tests.fixtures import encode, render_lines, td1_lines
from vision import ocr
from vision.identity import IdentityExtractor, Kind

pytestmark = pytest.mark.skipif(shutil.which("tesseract") is None, reason="tesseract missing")


def _extractor() -> IdentityExtractor:
    tess = ocr.Tesseract()
    langs = tess.languages()
    return IdentityExtractor(
        tess, ocr.pick_mrz_lang("auto", langs), ocr.pick_text_lang("fra+eng", langs)
    )


def test_synthetic_cni_mrz():
    img = render_lines(td1_lines(), header=["REPUBLIQUE FRANCAISE", "CARTE NATIONALE D IDENTITE"])
    out = _extractor().extract(img, Kind.AUTO, today=dt.date(2026, 10, 6))
    assert out.document_type == "fr_id_card"
    assert out.last_name == "DUPONT"
    assert out.first_name == "JEANNE MARIE"
    assert out.birth_date == "1995-04-12"
    assert out.confidence > 0.3


def test_synthetic_epita_card():
    img = render_lines(["EPITA", "Nom : Durand", "Prenom : Paul", "Ne le 03/07/2004"], size=40)
    out = _extractor().extract(img, Kind.AUTO, today=dt.date(2026, 10, 6))
    assert out.document_type == "epita_card"
    assert out.last_name == "Durand"
    assert out.birth_date == "2004-07-03"


def test_http_round_trip(make_client):
    client = make_client(ocr.Tesseract())
    img = render_lines(td1_lines())
    resp = client.post(
        "/v1/extract/identity",
        files={"image": ("cni.jpg", encode(img, "JPEG"), "image/jpeg")},
        data={"kind": "fr_id_card"},
        headers=auth_headers(kind="service", kid="borrowing", sub="borrowing"),
    )
    assert resp.status_code == 200
    assert resp.json()["last_name"] == "DUPONT"

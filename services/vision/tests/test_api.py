import threading
import time

import pytest
from PIL import Image

from tests.conftest import FakeTesseract, auth_headers
from tests.fixtures import encode, qr_image, td1_lines
from vision import images
from vision.ocr import Line

PNG = encode(Image.new("RGB", (300, 200), "white"))
EPITA_TEXT = ["EPITA", "Nom : Durand", "Prénom : Élodie", "Né le 03/07/2004"]


def _identity(client, kind=None, data=PNG, headers=None):
    form = {"kind": kind} if kind else {}
    return client.post(
        "/v1/extract/identity",
        files={"image": ("doc.png", data, "image/png")},
        data=form,
        headers=auth_headers() if headers is None else headers,
    )


def test_probes(make_client):
    client = make_client()
    assert client.get("/healthz").json() == {"status": "ok"}
    assert client.get("/readyz").json() == {"status": "ready"}
    client.get("/nope")
    metrics = client.get("/metrics").text
    assert "vision_http_requests_total" in metrics


def test_readyz_fails_without_tesseract(make_client):
    resp = make_client(FakeTesseract(fail=True)).get("/readyz")
    assert resp.status_code == 503
    assert resp.headers["content-type"] == "application/problem+json"


def test_cni_extraction(make_client):
    tess = FakeTesseract(mrz=["NOISE", *td1_lines()], langs=["fra", "ocrb"])
    body = _identity(make_client(tess)).json()
    assert body["document_type"] == "fr_id_card"
    assert (body["first_name"], body["last_name"]) == ("JEANNE MARIE", "DUPONT")
    assert body["birth_date"] == "1995-04-12"
    assert body["confidence"] == pytest.approx(0.96)
    assert body["fields_confidence"]["birth_date"] == pytest.approx(0.9)
    assert body["warnings"] == ["names_not_checksummed"]
    assert tess.calls[0][0] == "ocrb"
    assert len(tess.calls) == 1


def test_cni_with_bad_check_digit_and_expired(make_client):
    l1, l2, l3 = td1_lines(expiry="200101")
    l2 = "950413" + l2[6:]
    tess = FakeTesseract(mrz=[l1, l2, l3])
    body = _identity(make_client(tess), "fr_id_card").json()
    assert body["document_type"] == "fr_id_card"
    assert body["fields_confidence"]["birth_date"] == 0.2
    assert "mrz_check_digit_mismatch" in body["warnings"]
    assert "document_expired" in body["warnings"]
    assert len(tess.calls) == 4


def test_foreign_td1_is_unknown(make_client):
    tess = FakeTesseract(mrz=td1_lines(issuer="D<<", code="ID"))
    body = _identity(make_client(tess), "fr_id_card").json()
    assert body["document_type"] == "unknown"
    assert body["last_name"] == "DUPONT"
    assert "mrz_not_fr_id_card" in body["warnings"]


def test_cni_kind_without_mrz(make_client):
    body = _identity(make_client(FakeTesseract(text=EPITA_TEXT)), "fr_id_card").json()
    assert body["document_type"] == "unknown"
    assert body["warnings"] == ["mrz_not_found"]


def test_legacy_cni(make_client):
    legacy = ["IDFRADUPONT<<<<<<<<<<<<<<<<<<<<<<<<<", "8806923102858CORINNE<<<<<<<6512068F4"]
    body = _identity(make_client(FakeTesseract(mrz=legacy, text=["CARTE"]))).json()
    assert body["document_type"] == "unknown"
    assert body["warnings"] == ["fr_id_card_pre_2021_not_supported"]


def test_auto_falls_back_to_epita(make_client):
    tess = FakeTesseract(text=EPITA_TEXT)
    body = _identity(make_client(tess)).json()
    assert body["document_type"] == "epita_card"
    assert (body["first_name"], body["last_name"]) == ("Élodie", "Durand")
    assert body["birth_date"] == "2004-07-03"
    assert body["warnings"] == []
    assert body["confidence"] == pytest.approx(0.689, abs=1e-3)


def test_epita_kind_without_keywords(make_client):
    tess = FakeTesseract(text=[Line("Jean MARTIN", 0.5)])
    body = _identity(make_client(tess), "epita_card").json()
    assert body["document_type"] == "epita_card"
    assert body["birth_date"] is None
    assert body["warnings"] == ["birth_date_not_found", "epita_keywords_not_found"]
    assert not any(c[2] for c in tess.calls)


def test_epita_without_fields(make_client):
    body = _identity(make_client(FakeTesseract(text=["EPITA"])), "epita_card").json()
    assert body["confidence"] == 0
    assert body["warnings"] == ["birth_date_not_found", "name_not_found"]


def test_unrecognized(make_client):
    body = _identity(make_client(FakeTesseract(text=["hello"]))).json()
    assert body == {
        "document_type": "unknown",
        "first_name": None,
        "last_name": None,
        "birth_date": None,
        "confidence": 0.0,
        "fields_confidence": {"first_name": 0.0, "last_name": 0.0, "birth_date": 0.0},
        "warnings": ["mrz_not_found", "document_not_recognized"],
    }


def test_ocr_failure_is_503(make_client):
    tess = FakeTesseract()
    client = make_client(tess)
    tess.fail = True
    resp = _identity(client)
    assert resp.status_code == 503
    assert resp.json()["code"] == "ocr_unavailable"


@pytest.mark.parametrize(
    ("headers", "detail"),
    [({}, "missing principal token"), ({"X-Atl-Principal": "x.y.z"}, "invalid principal token")],
)
def test_unauthenticated(make_client, headers, detail):
    resp = _identity(make_client(), headers=headers)
    assert resp.status_code == 401
    assert resp.headers["content-type"] == "application/problem+json"
    assert resp.headers["www-authenticate"] == "Bearer"
    assert resp.json() == {
        "title": "Unauthorized",
        "status": 401,
        "code": "unauthenticated",
        "detail": detail,
    }


def test_invalid_kind_and_missing_file(make_client):
    client = make_client()
    resp = _identity(client, kind="passport")
    assert resp.status_code == 422
    assert resp.json()["code"] == "validation_failed"
    resp = client.post("/v1/extract/identity", headers=auth_headers())
    assert resp.status_code == 422


def test_upload_limits(make_client):
    client = make_client(max_upload_bytes=2000, max_qr_images=1)
    assert _identity(client, data=PNG + b"\0" * 2000).status_code == 413
    big = PNG + b"\0" * 30_000
    resp = _identity(client, data=big)
    assert resp.status_code == 413
    assert resp.json()["code"] == "payload_too_large"
    resp = _identity(client, data=b"\0" * 100_000)
    assert resp.status_code == 413
    assert resp.json()["detail"] == "request body too large"


def test_streamed_body_limit(make_client):
    client = make_client(max_upload_bytes=1000, max_qr_images=1)

    def chunks():
        yield b'--b\r\nContent-Disposition: form-data; name="image"; filename="a.png"\r\n\r\n'
        for _ in range(100):
            yield b"x" * 1000
        yield b"\r\n--b--\r\n"

    resp = client.post(
        "/v1/extract/identity",
        content=chunks(),
        headers={**auth_headers(), "content-type": "multipart/form-data; boundary=b"},
    )
    assert resp.status_code == 413


def test_unsupported_media(make_client):
    gif = encode(Image.new("RGB", (4, 4)), "GIF")
    resp = _identity(make_client(), data=gif)
    assert resp.status_code == 415


def test_qr_detection(make_client):
    client = make_client()
    files = [
        ("images", ("a.png", encode(qr_image(["https://intranet/i/01JA", "01JB"])), "image/png")),
        ("images", ("b.png", PNG, "image/png")),
        ("images", ("c.jpg", encode(qr_image(["01JC"]), "JPEG"), "image/jpeg")),
    ]
    resp = client.post("/v1/detect/qr", files=files, headers=auth_headers())
    assert resp.status_code == 200
    codes = resp.json()["codes"]
    assert {(c["image_index"], c["text"]) for c in codes} == {
        (0, "https://intranet/i/01JA"),
        (0, "01JB"),
        (2, "01JC"),
    }
    assert all(c["format"] == "QRCode" for c in codes)


def test_qr_too_many_images(make_client):
    files = [("images", (f"{i}.png", PNG, "image/png")) for i in range(3)]
    resp = make_client(max_qr_images=2).post("/v1/detect/qr", files=files, headers=auth_headers())
    assert resp.status_code == 400
    assert resp.json()["code"] == "too_many_images"


def test_qr_requires_auth(make_client):
    files = [("images", ("a.png", PNG, "image/png"))]
    assert make_client().post("/v1/detect/qr", files=files).status_code == 401


def test_not_found_is_problem(make_client):
    resp = make_client().get("/v1/unknown")
    assert resp.status_code == 404
    assert resp.json()["code"] == "not_found"
    assert make_client().get("/v1/detect/qr").json()["code"] == "method_not_allowed"


def test_unhandled_error_is_500(make_client, monkeypatch):
    from vision import qr  # noqa: PLC0415

    monkeypatch.setattr(qr, "detect", lambda *a: 1 / 0)
    client = make_client()
    client_no_raise = type(client)(client.app, raise_server_exceptions=False)
    files = [("images", ("a.png", PNG, "image/png"))]
    resp = client_no_raise.post("/v1/detect/qr", files=files, headers=auth_headers())
    assert resp.status_code == 500
    assert resp.json() == {"title": "Internal Server Error", "status": 500, "code": "internal"}


@pytest.mark.parametrize("path", ["/v1/extract/identity", "/v1/detect/qr"])
def test_decode_does_not_block_probes_and_is_bounded(make_client, monkeypatch, path):
    lock, started, release = threading.Lock(), threading.Event(), threading.Event()
    running, peak, real = 0, 0, images.decode

    def slow_decode(*args):
        nonlocal running, peak
        with lock:
            running += 1
            peak = max(peak, running)
        started.set()
        release.wait(5)
        with lock:
            running -= 1
        return real(*args)

    monkeypatch.setattr(images, "decode", slow_decode)
    client = make_client(max_concurrency=2)
    field = "image" if path.endswith("identity") else "images"
    statuses = []

    def upload():
        files = {field: ("a.png", PNG, "image/png")}
        statuses.append(client.post(path, files=files, headers=auth_headers()).status_code)

    uploads = [threading.Thread(target=upload) for _ in range(4)]
    for t in uploads:
        t.start()
    assert started.wait(5)
    begin = time.perf_counter()
    assert client.get("/healthz").status_code == 200
    elapsed = time.perf_counter() - begin
    time.sleep(0.2)  # Lets the other uploads reach the limit.
    release.set()
    for t in uploads:
        t.join(10)
    assert elapsed < 2
    assert statuses == [200] * 4
    assert peak == 2

"""Shared test helpers: principal tokens and a scriptable fake Tesseract."""

import base64
import time

import jwt
import pytest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from fastapi.testclient import TestClient

from vision import config
from vision.app import create_app
from vision.ocr import Line, OCRError

DEV_PUBLIC_KEY = "Y4UZIWZQa9/4q4wnuiWStDqLvrpaKIr8hZPgNyzq2uE="
DEV_SEED = base64.b64decode("ZGV2LW9ubHktZWQyNTUxOS1zZWVkLTMyLWJ5dGVzISE=")
PRIVATE_KEY = Ed25519PrivateKey.from_private_bytes(DEV_SEED)


def token(key: Ed25519PrivateKey = PRIVATE_KEY, kid: str | None = None, **overrides) -> str:
    """Signs a principal token like the gateway does, or the service named by kid."""
    now = int(time.time())
    claims = {
        "sub": "01JTESTUSER",
        "kind": "user",
        "iss": "atl-gateway",
        "aud": ["atl-internal"],
        "iat": now,
        "exp": now + 120,
    }
    claims.update(overrides)
    claims = {k: v for k, v in claims.items() if v is not None}
    return jwt.encode(claims, key, algorithm="EdDSA", headers={"kid": kid} if kid else None)


def auth_headers(**overrides) -> dict[str, str]:
    """Returns a valid X-Atl-Principal header."""
    return {"X-Atl-Principal": token(**overrides)}


class FakeTesseract:
    """Returns scripted lines: `mrz` for whitelisted calls, `text` otherwise."""

    def __init__(self, mrz=None, text=None, langs=("eng", "fra"), fail=False):
        self.mrz = mrz or []
        self.text = text or []
        self.langs = list(langs)
        self.fail = fail
        self.calls = []

    def languages(self):
        if self.fail:
            raise OCRError("down")
        return self.langs

    def version(self):
        if self.fail:
            raise OCRError("down")
        return "tesseract 5.5.3"

    def lines(self, img, lang, psm=6, whitelist=None):
        self.calls.append((lang, psm, bool(whitelist), img.size))
        if self.fail:
            raise OCRError("down")
        src = self.mrz if whitelist else self.text
        return [Line(t, 0.9) if isinstance(t, str) else t for t in src]


def make_settings(**overrides) -> config.Settings:
    """Settings with the dev public key."""
    return config.Settings(principal_public_key=DEV_PUBLIC_KEY, **overrides)


@pytest.fixture
def make_client():
    """Factory building a TestClient around a fake Tesseract."""
    clients = []

    def _make(tess=None, **settings) -> TestClient:
        client = TestClient(create_app(make_settings(**settings), tess or FakeTesseract()))
        client.__enter__()
        clients.append(client)
        return client

    yield _make
    for c in clients:
        c.__exit__(None, None, None)

import base64

import pytest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

from tests.conftest import DEV_PUBLIC_KEY, token
from vision import auth, problems

VERIFIER = auth.Verifier(DEV_PUBLIC_KEY)


def test_valid_token():
    p = VERIFIER.verify(token(rid="req-1"))
    assert p == auth.Principal(id="01JTESTUSER", kind="user", request_id="req-1")


def test_other_kinds():
    assert VERIFIER.verify(token(kind="api_key", kid="gateway")).kind == "api_key"
    # Development: the services sign with the key of the gateway.
    assert (
        VERIFIER.verify(token(kind="service", kid="borrowing", sub="borrowing")).id == "borrowing"
    )


BORROWING, EVENTS = Ed25519PrivateKey.generate(), Ed25519PrivateKey.generate()


def _public(key):
    return base64.b64encode(key.public_key().public_bytes_raw()).decode()


SERVICE_KEYS = f"borrowing={_public(BORROWING)}, events={_public(EVENTS)}"


def test_services_only_prove_themselves():
    v = auth.Verifier(DEV_PUBLIC_KEY, SERVICE_KEYS)
    service = {"kind": "service", "sub": "borrowing"}
    assert v.verify(token(BORROWING, kid="borrowing", **service)).id == "borrowing"
    assert v.verify(token()).kind == "user"
    for tok in (
        token(kid="borrowing", **service),  # gateway key
        token(EVENTS, kid="borrowing", **service),
        token(EVENTS, kid="events", **service),
        token(BORROWING, kid="borrowing"),  # a user
        token(BORROWING, **service),
        token(BORROWING, kid="unknown", **service),
        token(BORROWING, kid="borrowing", adm=True, **service),
        token(**service),
    ):
        with pytest.raises(problems.ProblemError) as exc:
            v.verify(tok)
        assert exc.value.status == 401


@pytest.mark.parametrize(
    "keys",
    [
        "borrowing",
        "borrowing=AAAA",
        f"gateway={_public(EVENTS)}",
        f"borrowing={DEV_PUBLIC_KEY}",
        f"borrowing={_public(EVENTS)},events={_public(EVENTS)}",
        f"events={_public(EVENTS)},events={_public(BORROWING)}",
    ],
)
def test_invalid_service_keys(keys):
    with pytest.raises(ValueError, match="PRINCIPAL_SERVICE_KEYS"):
        auth.Verifier(DEV_PUBLIC_KEY, keys)


@pytest.mark.parametrize(
    ("tok", "detail"),
    [
        (None, "missing principal token"),
        ("", "missing principal token"),
        ("garbage", "invalid principal token"),
        (token(key=Ed25519PrivateKey.generate()), "invalid principal token"),
        (token(iss="evil"), "invalid principal token"),
        (token(aud="other"), "invalid principal token"),
        (token(exp=1), "invalid principal token"),
        (token(exp=None), "invalid principal token"),
        (token(kind="anonymous"), "principal kind not allowed"),
        (token(kind=None), "principal kind not allowed"),
        (token(sub=None), "missing principal subject"),
        (token(sub=""), "missing principal subject"),
    ],
)
def test_rejected_tokens(tok, detail):
    with pytest.raises(problems.ProblemError) as exc:
        VERIFIER.verify(tok)
    assert exc.value.status == 401
    assert exc.value.detail == detail


def test_hs256_token_rejected():
    import jwt  # noqa: PLC0415

    tok = jwt.encode({"sub": "x", "kind": "user"}, "secret-secret-secret-secret-1234", "HS256")
    with pytest.raises(problems.ProblemError):
        VERIFIER.verify(tok)


@pytest.mark.parametrize("key", ["", "!!!", "AAAA"])
def test_invalid_public_key(key):
    with pytest.raises(ValueError, match="PRINCIPAL_PUBLIC_KEY"):
        auth.Verifier(key)

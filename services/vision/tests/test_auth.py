import pytest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

from tests.conftest import DEV_PUBLIC_KEY, token
from vision import auth, problems

VERIFIER = auth.Verifier(DEV_PUBLIC_KEY)


def test_valid_token():
    p = VERIFIER.verify(token(rid="req-1"))
    assert p == auth.Principal(id="01JTESTUSER", kind="user", request_id="req-1")


@pytest.mark.parametrize("kind", ["api_key", "service"])
def test_other_kinds(kind):
    assert VERIFIER.verify(token(kind=kind)).kind == kind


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

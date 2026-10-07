"""Verification of the gateway-signed principal token (X-Atl-Principal)."""

import base64
import binascii
from dataclasses import dataclass

import jwt
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey

from vision import problems

HEADER = "X-Atl-Principal"
ISSUER = "atl-gateway"
AUDIENCE = "atl-internal"
KINDS = frozenset({"user", "api_key", "service"})
LEEWAY_SECONDS = 5


@dataclass(frozen=True)
class Principal:
    """Authenticated caller.

    Attributes:
        id: Subject (Keycloak user ID, API key ID or service name).
        kind: One of user, api_key, service.
        request_id: Gateway request ID, if any.
    """

    id: str
    kind: str
    request_id: str = ""


class Verifier:
    """Validates EdDSA principal tokens issued by the gateway."""

    def __init__(self, public_key_b64: str) -> None:
        """Creates a verifier.

        Args:
            public_key_b64: Standard base64 of the raw 32-byte Ed25519 public key.

        Raises:
            ValueError: If the key is missing or malformed.
        """
        try:
            raw = base64.b64decode(public_key_b64, validate=True)
        except binascii.Error as exc:
            raise ValueError("PRINCIPAL_PUBLIC_KEY is not valid base64") from exc
        if len(raw) != 32:
            raise ValueError("PRINCIPAL_PUBLIC_KEY must be a 32-byte Ed25519 key")
        self._key = Ed25519PublicKey.from_public_bytes(raw)

    def verify(self, token: str | None) -> Principal:
        """Verifies a token.

        Args:
            token: Raw header value.

        Returns:
            The authenticated principal.

        Raises:
            ProblemError: 401 when the token is missing or invalid.
        """
        if not token:
            raise problems.unauthorized("missing principal token")
        try:
            claims = jwt.decode(
                token,
                self._key,
                algorithms=["EdDSA"],
                audience=AUDIENCE,
                issuer=ISSUER,
                leeway=LEEWAY_SECONDS,
                options={"require": ["exp", "iss", "aud"]},
            )
        except jwt.PyJWTError as exc:
            raise problems.unauthorized("invalid principal token") from exc
        kind, sub = claims.get("kind"), claims.get("sub")
        if kind not in KINDS:
            raise problems.unauthorized("principal kind not allowed")
        if not isinstance(sub, str) or not sub:
            raise problems.unauthorized("missing principal subject")
        return Principal(id=sub, kind=kind, request_id=str(claims.get("rid", "")))

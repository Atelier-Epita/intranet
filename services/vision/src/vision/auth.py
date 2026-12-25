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
GATEWAY = "gateway"
# Claims only the gateway may assert: step-up, admin mode, bearer sessions and API key owners.
_USER_CLAIMS = ("acr", "auth_time", "adm", "bearer", "owk", "owid")


def _public_key(name: str, b64: str) -> Ed25519PublicKey:
    try:
        raw = base64.b64decode(b64, validate=True)
    except binascii.Error as exc:
        raise ValueError(f"{name} is not valid base64") from exc
    if len(raw) != 32:
        raise ValueError(f"{name} must be a 32-byte Ed25519 key")
    return Ed25519PublicKey.from_public_bytes(raw)


def _service_keys(entries: str, gateway: str) -> dict[str, Ed25519PublicKey]:
    keys, used = {}, {gateway}
    for entry in filter(None, (e.strip() for e in entries.split(","))):
        name, _, b64 = (part.strip() for part in entry.partition("="))
        if not name or name == GATEWAY or name in keys or b64 in used:
            raise ValueError("PRINCIPAL_SERVICE_KEYS: names and keys must be distinct")
        keys[name] = _public_key("PRINCIPAL_SERVICE_KEYS", b64)
        used.add(b64)
    return keys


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
    """Validates EdDSA principal tokens: a service only proves its own identity."""

    def __init__(self, public_key_b64: str, service_keys: str = "") -> None:
        """Creates a verifier.

        Args:
            public_key_b64: Standard base64 of the raw 32-byte Ed25519 public key of the gateway.
            service_keys: Keys of the services, as "name=key,name=key". When empty (development),
                every service signs with the key of the gateway.

        Raises:
            ValueError: If a key is missing, malformed or used twice.
        """
        self._gateway = _public_key("PRINCIPAL_PUBLIC_KEY", public_key_b64)
        self._services = _service_keys(service_keys, public_key_b64)

    def _key(self, signer: object) -> Ed25519PublicKey:
        if signer == GATEWAY or not self._services:
            return self._gateway
        if isinstance(signer, str) and signer in self._services:
            return self._services[signer]
        raise problems.unauthorized("invalid principal token")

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
            signer = jwt.get_unverified_header(token).get("kid", GATEWAY)
            claims = jwt.decode(
                token,
                self._key(signer),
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
        if signer != (sub if kind == "service" else GATEWAY):
            raise problems.unauthorized("signer may not assert this principal")
        if kind == "service" and any(claims.get(c) for c in _USER_CLAIMS):
            raise problems.unauthorized("a service cannot hold user claims")
        return Principal(id=sub, kind=kind, request_id=str(claims.get("rid", "")))

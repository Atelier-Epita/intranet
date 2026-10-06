"""RFC 9457 problem details responses."""

from http import HTTPStatus

from fastapi.responses import JSONResponse

MEDIA_TYPE = "application/problem+json"


class ProblemError(Exception):
    """An error rendered as application/problem+json.

    Attributes:
        status: HTTP status code.
        code: Stable machine-readable error code.
        detail: Human-readable explanation, never containing PII.
    """

    def __init__(self, status: int, code: str, detail: str = "") -> None:
        super().__init__(code)
        self.status = status
        self.code = code
        self.detail = detail


def response(status: int, code: str, detail: str = "", headers: dict | None = None) -> JSONResponse:
    """Builds a problem+json response.

    Args:
        status: HTTP status code.
        code: Stable error code.
        detail: Optional explanation.
        headers: Optional extra headers.

    Returns:
        The JSON response.
    """
    body = {"title": HTTPStatus(status).phrase, "status": status, "code": code}
    if detail:
        body["detail"] = detail
    return JSONResponse(body, status_code=status, media_type=MEDIA_TYPE, headers=headers)


def unauthorized(detail: str) -> ProblemError:
    """Returns a 401 problem."""
    return ProblemError(401, "unauthenticated", detail)


def bad_request(code: str, detail: str) -> ProblemError:
    """Returns a 400 problem."""
    return ProblemError(400, code, detail)


def too_large(detail: str) -> ProblemError:
    """Returns a 413 problem."""
    return ProblemError(413, "payload_too_large", detail)


def unsupported_media(detail: str) -> ProblemError:
    """Returns a 415 problem."""
    return ProblemError(415, "unsupported_media_type", detail)

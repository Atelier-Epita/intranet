"""Service configuration, read from environment variables only."""

import os
from dataclasses import dataclass

_MIB = 1024 * 1024


def _int(name: str, default: int) -> int:
    raw = os.environ.get(name, "").strip()
    if not raw:
        return default
    try:
        value = int(raw)
    except ValueError as exc:
        raise ValueError(f"{name} must be an integer") from exc
    if value <= 0:
        raise ValueError(f"{name} must be positive")
    return value


def _str(name: str, default: str) -> str:
    return os.environ.get(name, "").strip() or default


@dataclass(frozen=True)
class Settings:
    """Runtime settings.

    Attributes:
        port: HTTP listen port.
        host: HTTP listen address.
        max_upload_bytes: Maximum size of a single uploaded image.
        max_qr_images: Maximum number of images in one QR detection request.
        max_image_pixels: Decompression bomb guard (pixels per image).
        max_concurrency: Maximum number of concurrent CPU-heavy jobs.
        principal_public_key: Base64 Ed25519 public key of the gateway.
        principal_service_keys: Public keys of the services, as "name=key,name=key".
        tesseract_cmd: Tesseract executable.
        tesseract_timeout: Timeout of a single Tesseract run, in seconds.
        mrz_lang: Tesseract language for the MRZ ("auto" picks mrz, ocrb, eng or fra).
        text_lang: Tesseract languages for generic text (EPITA cards).
        log_level: Python logging level name.
        otel_endpoint: OTLP endpoint; tracing is disabled when empty.
    """

    port: int = 8090
    host: str = "0.0.0.0"  # noqa: S104 - containerised internal service.
    max_upload_bytes: int = 10 * _MIB
    max_qr_images: int = 10
    max_image_pixels: int = 40_000_000
    max_concurrency: int = 2
    principal_public_key: str = ""
    principal_service_keys: str = ""
    tesseract_cmd: str = "tesseract"
    tesseract_timeout: int = 20
    mrz_lang: str = "auto"
    text_lang: str = "fra+eng"
    log_level: str = "INFO"
    otel_endpoint: str = ""

    @property
    def max_request_bytes(self) -> int:
        """Maximum multipart body size (all images plus form overhead)."""
        return self.max_upload_bytes * self.max_qr_images + 64 * 1024


def load() -> Settings:
    """Builds settings from the environment.

    Returns:
        The validated settings.

    Raises:
        ValueError: If a variable is malformed, or missing in production.
    """
    service_keys = _str("PRINCIPAL_SERVICE_KEYS", "")
    if not service_keys and _str("APP_ENV", "") == "production":
        raise ValueError("PRINCIPAL_SERVICE_KEYS is required in production")
    return Settings(
        port=_int("HTTP_PORT", 8090),
        host=_str("HTTP_HOST", "0.0.0.0"),  # noqa: S104
        max_upload_bytes=_int("MAX_UPLOAD_BYTES", 10 * _MIB),
        max_qr_images=_int("MAX_QR_IMAGES", 10),
        max_image_pixels=_int("MAX_IMAGE_PIXELS", 40_000_000),
        max_concurrency=_int("MAX_CONCURRENCY", 2),
        principal_public_key=_str("PRINCIPAL_PUBLIC_KEY", ""),
        principal_service_keys=service_keys,
        tesseract_cmd=_str("TESSERACT_CMD", "tesseract"),
        tesseract_timeout=_int("TESSERACT_TIMEOUT_SECONDS", 20),
        mrz_lang=_str("TESSERACT_MRZ_LANG", "auto"),
        text_lang=_str("TESSERACT_TEXT_LANG", "fra+eng"),
        log_level=_str("LOG_LEVEL", "INFO").upper(),
        otel_endpoint=_str("OTEL_EXPORTER_OTLP_ENDPOINT", ""),
    )

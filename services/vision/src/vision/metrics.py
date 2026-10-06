"""Prometheus metrics."""

from prometheus_client import Counter, Histogram

REQUESTS = Counter("vision_http_requests_total", "HTTP requests.", ["route", "method", "status"])
LATENCY = Histogram(
    "vision_http_request_duration_seconds",
    "HTTP request latency.",
    ["route"],
    buckets=(0.05, 0.1, 0.25, 0.5, 1, 2, 4, 8, 16, 32),
)
IDENTITY = Counter("vision_identity_extractions_total", "Identity extractions.", ["document_type"])
QR_CODES = Counter("vision_qr_codes_detected_total", "QR codes detected.")

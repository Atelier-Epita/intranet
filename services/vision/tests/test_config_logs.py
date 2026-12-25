import json
import logging

import pytest

from vision import config, logs, telemetry


def test_defaults(monkeypatch):
    for var in ("HTTP_PORT", "MAX_UPLOAD_BYTES", "LOG_LEVEL", "PRINCIPAL_PUBLIC_KEY"):
        monkeypatch.delenv(var, raising=False)
    s = config.load()
    assert s.port == 8090
    assert s.max_upload_bytes == 10 * 1024 * 1024
    assert s.max_request_bytes == s.max_upload_bytes * 10 + 64 * 1024
    assert s.mrz_lang == "auto"


def test_env_overrides(monkeypatch):
    monkeypatch.setenv("HTTP_PORT", "9000")
    monkeypatch.setenv("MAX_UPLOAD_BYTES", "1024")
    monkeypatch.setenv("LOG_LEVEL", "debug")
    monkeypatch.setenv("TESSERACT_CMD", "/opt/tess")
    s = config.load()
    assert (s.port, s.max_upload_bytes, s.log_level, s.tesseract_cmd) == (
        9000,
        1024,
        "DEBUG",
        "/opt/tess",
    )


@pytest.mark.parametrize("value", ["abc", "0", "-5"])
def test_invalid_int(monkeypatch, value):
    monkeypatch.setenv("HTTP_PORT", value)
    with pytest.raises(ValueError, match="HTTP_PORT"):
        config.load()


def test_service_keys_required_in_production(monkeypatch):
    monkeypatch.delenv("PRINCIPAL_SERVICE_KEYS", raising=False)
    monkeypatch.setenv("APP_ENV", "production")
    with pytest.raises(ValueError, match="PRINCIPAL_SERVICE_KEYS"):
        config.load()
    monkeypatch.setenv("PRINCIPAL_SERVICE_KEYS", "borrowing=k")
    assert config.load().principal_service_keys == "borrowing=k"


def test_json_formatter():
    fmt = logs.JSONFormatter()
    rec = logging.LogRecord("vision", logging.INFO, "f", 1, "hello %s", ("x",), None)
    rec.document_type = "fr_id_card"
    out = json.loads(fmt.format(rec))
    assert out["msg"] == "hello x"
    assert out["document_type"] == "fr_id_card"
    assert out["level"] == "INFO"
    try:
        raise RuntimeError("boom")
    except RuntimeError:
        import sys  # noqa: PLC0415

        rec = logging.LogRecord("vision", logging.ERROR, "f", 1, "err", (), sys.exc_info())
    assert "RuntimeError" in json.loads(fmt.format(rec))["error"]


def test_setup_logging():
    logs.setup("WARNING")
    root = logging.getLogger()
    assert isinstance(root.handlers[0].formatter, logs.JSONFormatter)
    assert root.level == logging.WARNING
    assert logging.getLogger("uvicorn.access").propagate
    logs.setup("INFO")


def test_telemetry_toggle(monkeypatch):
    from fastapi import FastAPI  # noqa: PLC0415

    assert telemetry.setup(FastAPI(), "") is False
    pytest.importorskip("opentelemetry.sdk")
    from opentelemetry.exporter.otlp.proto.http import trace_exporter  # noqa: PLC0415
    from opentelemetry.sdk.trace.export.in_memory_span_exporter import (  # noqa: PLC0415
        InMemorySpanExporter,
    )

    monkeypatch.setattr(trace_exporter, "OTLPSpanExporter", InMemorySpanExporter)
    assert telemetry.setup(FastAPI(), "http://127.0.0.1:4318") is True

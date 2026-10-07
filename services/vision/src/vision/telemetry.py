"""Optional OpenTelemetry tracing, enabled by OTEL_EXPORTER_OTLP_ENDPOINT."""

import logging

from fastapi import FastAPI

log = logging.getLogger(__name__)


def setup(app: FastAPI, endpoint: str) -> bool:
    """Instruments the app when an OTLP endpoint is configured.

    The exporter reads the standard OTEL_* variables itself.

    Args:
        app: Application to instrument.
        endpoint: OTLP endpoint; empty disables tracing.

    Returns:
        Whether tracing was enabled.
    """
    if not endpoint:
        return False
    try:
        from opentelemetry import trace  # noqa: PLC0415
        from opentelemetry.exporter.otlp.proto.http.trace_exporter import (  # noqa: PLC0415
            OTLPSpanExporter,
        )
        from opentelemetry.instrumentation.fastapi import FastAPIInstrumentor  # noqa: PLC0415
        from opentelemetry.sdk.resources import Resource  # noqa: PLC0415
        from opentelemetry.sdk.trace import TracerProvider  # noqa: PLC0415
        from opentelemetry.sdk.trace.export import BatchSpanProcessor  # noqa: PLC0415
    except ImportError:  # pragma: no cover - depends on the installed extras.
        log.warning("opentelemetry not installed, tracing disabled")
        return False
    provider = TracerProvider(resource=Resource.create({"service.name": "vision"}))
    provider.add_span_processor(BatchSpanProcessor(OTLPSpanExporter()))
    trace.set_tracer_provider(provider)
    FastAPIInstrumentor.instrument_app(
        app, tracer_provider=provider, excluded_urls="healthz,readyz,metrics"
    )
    log.info("tracing enabled")
    return True

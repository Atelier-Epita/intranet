"""Application factory."""

import asyncio
import logging
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from starlette.exceptions import HTTPException
from starlette.formparsers import MultiPartParser

from vision import auth, config, ocr, problems, routes, telemetry
from vision.identity import IdentityExtractor
from vision.middleware import BodyLimit, Observe

log = logging.getLogger("vision")


def create_app(settings: config.Settings, tesseract: ocr.Tesseract | None = None) -> FastAPI:
    """Builds the FastAPI application.

    Args:
        settings: Runtime settings.
        tesseract: OCR runner (injected by tests).

    Returns:
        The configured application.

    Raises:
        ValueError: If a principal public key is missing or invalid.
    """
    verifier = auth.Verifier(settings.principal_public_key, settings.principal_service_keys)
    tess = tesseract or ocr.Tesseract(settings.tesseract_cmd, settings.tesseract_timeout)
    # Keep uploads in memory: never spool identity documents to disk.
    MultiPartParser.spool_max_size = settings.max_request_bytes

    @asynccontextmanager
    async def lifespan(app: FastAPI):
        try:
            langs = tess.languages()
        except ocr.OCRError:
            log.warning("tesseract unavailable at startup")
            langs = []
        mrz_lang = ocr.pick_mrz_lang(settings.mrz_lang, langs)
        text_lang = ocr.pick_text_lang(settings.text_lang, langs)
        app.state.extractor = IdentityExtractor(tess, mrz_lang, text_lang)
        app.state.limiter = asyncio.Semaphore(settings.max_concurrency)
        log.info("vision ready", extra={"mrz_lang": mrz_lang, "text_lang": text_lang})
        yield

    app = FastAPI(
        title="Atelier vision",
        version="0.1.0",
        docs_url=None,
        redoc_url=None,
        lifespan=lifespan,
    )
    app.state.settings = settings
    app.state.verifier = verifier
    app.state.tesseract = tess
    app.include_router(routes.probes)
    app.include_router(routes.api)
    _handlers(app)
    app.add_middleware(BodyLimit, max_bytes=settings.max_request_bytes)
    app.add_middleware(Observe)
    telemetry.setup(app, settings.otel_endpoint)
    return app


def _handlers(app: FastAPI) -> None:
    @app.exception_handler(problems.ProblemError)
    async def _problem(_: Request, exc: problems.ProblemError):
        headers = {"WWW-Authenticate": "Bearer"} if exc.status == 401 else None
        return problems.response(exc.status, exc.code, exc.detail, headers)

    @app.exception_handler(RequestValidationError)
    async def _validation(_: Request, exc: RequestValidationError):
        fields = sorted({str(e["loc"][-1]) for e in exc.errors() if e.get("loc")})
        return problems.response(422, "validation_failed", "invalid fields: " + ", ".join(fields))

    @app.exception_handler(HTTPException)
    async def _http(_: Request, exc: HTTPException):
        code = {404: "not_found", 405: "method_not_allowed"}.get(exc.status_code, "http_error")
        return problems.response(exc.status_code, code, str(exc.detail))

    @app.exception_handler(Exception)
    async def _internal(_: Request, exc: Exception):
        log.error("unhandled error", extra={"error_type": type(exc).__name__})
        return problems.response(500, "internal")

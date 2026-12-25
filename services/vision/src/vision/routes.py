"""HTTP endpoints."""

import logging
import time
from collections.abc import Callable
from typing import Annotated

from fastapi import APIRouter, Depends, File, Form, Request, UploadFile
from fastapi.concurrency import run_in_threadpool
from fastapi.responses import JSONResponse, Response
from prometheus_client import CONTENT_TYPE_LATEST, generate_latest

from vision import auth, images, metrics, problems, qr
from vision.identity import Kind
from vision.ocr import OCRError

log = logging.getLogger("vision")
probes = APIRouter()
api = APIRouter(prefix="/v1")


def require_principal(request: Request) -> auth.Principal:
    """Authenticates the caller from the gateway-signed principal header."""
    return request.app.state.verifier.verify(request.headers.get(auth.HEADER))


Authenticated = Annotated[auth.Principal, Depends(require_principal)]


@probes.get("/healthz", include_in_schema=False)
def healthz() -> dict:
    """Liveness probe."""
    return {"status": "ok"}


@probes.get("/readyz", include_in_schema=False)
def readyz(request: Request) -> Response:
    """Readiness probe: Tesseract must be runnable."""
    try:
        request.app.state.tesseract.version()
    except OCRError:
        return problems.response(503, "unavailable", "tesseract unavailable")
    return JSONResponse({"status": "ready"})


@probes.get("/metrics", include_in_schema=False)
def prometheus() -> Response:
    """Prometheus exposition."""
    return Response(generate_latest(), media_type=CONTENT_TYPE_LATEST)


async def _process[T](
    request: Request, upload: UploadFile, fn: Callable[..., T], *args: object
) -> T:
    """Decodes an upload and runs fn on it in a worker thread, within the concurrency limit."""
    s = request.app.state.settings
    data = await upload.read(s.max_upload_bytes + 1)

    def job() -> T:
        img = images.decode(data, s.max_upload_bytes, s.max_image_pixels)
        try:
            return fn(img, *args)
        finally:
            img.close()

    async with request.app.state.limiter:
        return await run_in_threadpool(job)


@api.post("/extract/identity")
async def extract_identity(
    request: Request,
    _: Authenticated,
    image: Annotated[UploadFile, File(description="Document photo (jpeg, png, webp, heic).")],
    kind: Annotated[Kind, Form()] = Kind.AUTO,
) -> dict:
    """Extracts first name, last name and birth date from a CNI or EPITA card photo."""
    start = time.perf_counter()
    try:
        result = await _process(request, image, request.app.state.extractor.extract, kind)
    except OCRError as exc:
        raise problems.ProblemError(503, "ocr_unavailable", "OCR engine failed") from exc
    metrics.IDENTITY.labels(result.document_type).inc()
    log.info(
        "identity extracted",
        extra={
            "document_type": result.document_type,
            "confidence": result.confidence,
            "duration_ms": round((time.perf_counter() - start) * 1000, 1),
        },
    )
    return result.to_dict()


@api.post("/detect/qr")
async def detect_qr(
    request: Request,
    _: Authenticated,
    images_: Annotated[list[UploadFile], File(alias="images", description="One or more photos.")],
) -> dict:
    """Detects QR codes (and Data Matrix) in one or several photos."""
    limit = request.app.state.settings.max_qr_images
    if len(images_) > limit:
        raise problems.bad_request("too_many_images", f"at most {limit}")
    codes: list[dict] = []
    for idx, upload in enumerate(images_):
        codes += await _process(request, upload, qr.detect, idx)
    metrics.QR_CODES.inc(len(codes))
    log.info("qr detected", extra={"images": len(images_), "codes": len(codes)})
    return {"codes": codes}

"""HTTP endpoints."""

import logging
import time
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


async def _decode(request: Request, upload: UploadFile) -> object:
    s = request.app.state.settings
    data = await upload.read(s.max_upload_bytes + 1)
    try:
        return images.decode(data, s.max_upload_bytes, s.max_image_pixels)
    finally:
        del data


@api.post("/extract/identity")
async def extract_identity(
    request: Request,
    _: Authenticated,
    image: Annotated[UploadFile, File(description="Document photo (jpeg, png, webp, heic).")],
    kind: Annotated[Kind, Form()] = Kind.AUTO,
) -> dict:
    """Extracts first name, last name and birth date from a CNI or EPITA card photo."""
    start = time.perf_counter()
    img = await _decode(request, image)
    state = request.app.state
    try:
        async with state.limiter:
            result = await run_in_threadpool(state.extractor.extract, img, kind)
    except OCRError as exc:
        raise problems.ProblemError(503, "ocr_unavailable", "OCR engine failed") from exc
    finally:
        img.close()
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
    state = request.app.state
    if len(images_) > state.settings.max_qr_images:
        raise problems.bad_request("too_many_images", f"at most {state.settings.max_qr_images}")
    codes: list[dict] = []
    for idx, upload in enumerate(images_):
        img = await _decode(request, upload)
        try:
            async with state.limiter:
                codes += await run_in_threadpool(qr.detect, img, idx)
        finally:
            img.close()
    metrics.QR_CODES.inc(len(codes))
    log.info("qr detected", extra={"images": len(images_), "codes": len(codes)})
    return {"codes": codes}

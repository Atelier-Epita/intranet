# Build from this directory: docker build -t atl-vision services/vision
ARG PYTHON_IMAGE=python:3.14-slim-trixie@sha256:6d1ef73b35eb9aa9e2e268517bc82e2e8ec7a74dbac397b46c70b020331084d0

FROM ghcr.io/astral-sh/uv:0.12.24@sha256:3af4716e991d6956a41e573eab705d0ee08500cd829ed30293eb8472f372c65a AS uv

FROM ${PYTHON_IMAGE} AS build
COPY --from=uv /uv /usr/local/bin/uv
ENV UV_COMPILE_BYTECODE=1 UV_LINK_MODE=copy UV_PYTHON_DOWNLOADS=never \
    UV_PROJECT_ENVIRONMENT=/app/.venv
WORKDIR /src
COPY pyproject.toml uv.lock README.md ./
RUN --mount=type=cache,target=/root/.cache/uv \
    uv sync --frozen --no-dev --extra otel --no-install-project
COPY src ./src
RUN --mount=type=cache,target=/root/.cache/uv \
    uv sync --frozen --no-dev --extra otel --no-editable

FROM ${PYTHON_IMAGE}
RUN apt-get update \
    && apt-get install -y --no-install-recommends tesseract-ocr tesseract-ocr-fra \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 10001 --no-create-home --shell /usr/sbin/nologin vision \
    && rm -rf /usr/local/lib/python3.*/site-packages/pip* /usr/local/bin/pip*
# MRZ (OCR-B) model, BSD-3-Clause, DoubangoTelecom/tesseractMRZ (tessdata_fast), pinned.
ADD --checksum=sha256:ece2a54f125a73792f9cec74e6f8e62f6e5e00c7f19153ba865af689be5b5f01 \
    https://github.com/DoubangoTelecom/tesseractMRZ/raw/1e7adfecda5f3c9ae1fb12cf6b4b8c3958c63e46/tessdata_fast/mrz.traineddata \
    /usr/share/tesseract-ocr/5/tessdata/mrz.traineddata
RUN chmod 0644 /usr/share/tesseract-ocr/5/tessdata/mrz.traineddata
COPY --from=build /app/.venv /app/.venv
ENV PATH=/app/.venv/bin:$PATH PYTHONUNBUFFERED=1 PYTHONDONTWRITEBYTECODE=1 \
    OMP_THREAD_LIMIT=1 HTTP_PORT=8090
USER 10001:10001
EXPOSE 8090
HEALTHCHECK --interval=30s --timeout=3s CMD ["python", "-c", "import os,urllib.request;urllib.request.urlopen(f'http://127.0.0.1:{os.environ[\"HTTP_PORT\"]}/healthz',timeout=2)"]
ENTRYPOINT ["python", "-m", "vision"]

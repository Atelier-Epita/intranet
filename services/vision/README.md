# vision

Stateless internal service (Python, the only one in the monorepo) used by `borrowing`:

- identity extraction (first name, last name, birth date) from **French CNI (2021+ model)**
  photos through the TD1 MRZ, and from **EPITA student cards** through OCR heuristics;
- QR code (and Data Matrix) detection in checkout / return photos.

Lightweight and CPU-only: Tesseract (CLI), Pillow, zxing-cpp. Images and results are never
stored nor logged (uploads stay in memory, Tesseract reads from stdin); logs only contain the
document type, confidence and durations. Never exposed publicly: every `/v1` call needs the
gateway-signed `X-Atl-Principal` token (EdDSA, `iss=atl-gateway`, `aud=atl-internal`,
`kind` in `user|api_key|service`). Errors are RFC 9457 `application/problem+json`.

## Quick start

```sh
uv sync --all-extras
uv run ruff check && uv run ruff format --check
uv run pytest --cov
PRINCIPAL_PUBLIC_KEY=Y4UZIWZQa9/4q4wnuiWStDqLvrpaKIr8hZPgNyzq2uE= uv run python -m vision
docker build -t atl-vision services/vision   # from the repository root
```

## Endpoints

| Method | Path                    | Description                                                         |
|--------|-------------------------|---------------------------------------------------------------------|
| POST   | `/v1/extract/identity`  | multipart `image` (jpeg/png/webp/heic) + `kind` = `auto\|fr_id_card\|epita_card` |
| POST   | `/v1/detect/qr`         | multipart `images` (repeated) → `{codes: [{image_index, text, format}]}` |
| GET    | `/healthz`, `/readyz`   | liveness / readiness (Tesseract runnable)                           |
| GET    | `/metrics`              | Prometheus                                                          |

Identity response: `{document_type: fr_id_card|epita_card|unknown, first_name, last_name,
birth_date (YYYY-MM-DD|null), confidence, fields_confidence, warnings}`. Warning codes:
`names_not_checksummed`, `mrz_check_digit_mismatch`, `document_expired`, `mrz_not_found`,
`mrz_not_fr_id_card`, `fr_id_card_pre_2021_not_supported`, `document_not_recognized`,
`epita_keywords_not_found`, `name_not_found`, `birth_date_not_found`.

## Configuration (env)

| Variable                      | Default   | Description                                         |
|-------------------------------|-----------|-----------------------------------------------------|
| `PRINCIPAL_PUBLIC_KEY`        | required  | base64 raw Ed25519 public key of the gateway        |
| `PRINCIPAL_SERVICE_KEYS`      | required in production | `name=key` list: public keys of the services |
| `HTTP_PORT` / `HTTP_HOST`     | `8090` / `0.0.0.0` | listen address                             |
| `MAX_UPLOAD_BYTES`            | 10 MiB    | per image                                           |
| `MAX_QR_IMAGES`               | `10`      | images per QR request                               |
| `MAX_IMAGE_PIXELS`            | 40 M      | decompression bomb guard                            |
| `MAX_CONCURRENCY`             | `2`       | concurrent OCR / decode jobs                        |
| `TESSERACT_CMD`               | `tesseract` | executable                                        |
| `TESSERACT_TIMEOUT_SECONDS`   | `20`      | per Tesseract run                                   |
| `TESSERACT_MRZ_LANG`          | `auto`    | `auto` = first installed of `mrz`, `ocrb`, `eng`, `fra` |
| `TESSERACT_TEXT_LANG`         | `fra+eng` | languages for EPITA cards                           |
| `LOG_LEVEL`                   | `INFO`    | JSON logs on stdout                                 |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | empty     | enables OpenTelemetry tracing (OTLP/HTTP)           |

## Limitations

- Pre-2021 CNI (2-line, 36-character MRZ) is detected and rejected (`unknown` + warning).
- TD1 names are not covered by check digits: always let the user review them.
- The Docker image ships the BSD-3 `mrz` OCR-B model (DoubangoTelecom/tesseractMRZ, pinned by
  checksum); without it, `eng` works but with lower confidence.
- EPITA card heuristics (`src/vision/epita.py`, `Layout`) are a guess: the real layout was
  not sampled. Tune them with anonymised sample cards before relying on the results.
- Accuracy depends on photo quality (blur, glare, perspective); no deskewing beyond EXIF
  orientation and a 180° retry. Tests only use synthetic images, never real documents.

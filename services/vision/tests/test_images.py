import io
import struct
import time
import zlib

import pytest
from PIL import Image

from tests.fixtures import encode
from vision import images, problems

MAX = 1_000_000
PIXELS = 10_000_000


def _code(fn):
    with pytest.raises(problems.ProblemError) as exc:
        fn()
    return exc.value.status, exc.value.code


@pytest.mark.parametrize("fmt", ["PNG", "JPEG", "WEBP", "HEIF"])
def test_decode_supported_formats(fmt):
    try:
        data = encode(Image.new("RGB", (40, 20), "white"), fmt)
    except KeyError, OSError:
        pytest.skip(f"{fmt} encoder unavailable")
    img = images.decode(data, MAX, PIXELS)
    assert img.mode == "RGB"
    assert img.size == (40, 20)


def test_decode_applies_exif_orientation():
    img = Image.new("RGB", (40, 20), "white")
    exif = img.getexif()
    exif[0x0112] = 6  # Rotate 90° CW.
    buf = io.BytesIO()
    img.save(buf, format="JPEG", exif=exif)
    assert images.decode(buf.getvalue(), MAX, PIXELS).size == (20, 40)


def test_decode_errors():
    gif = encode(Image.new("RGB", (4, 4)), "GIF")
    assert _code(lambda: images.decode(b"", MAX, PIXELS)) == (400, "empty_image")
    assert _code(lambda: images.decode(b"x" * 11, 10, PIXELS)) == (413, "payload_too_large")
    assert _code(lambda: images.decode(gif, MAX, PIXELS)) == (415, "unsupported_media_type")
    assert _code(lambda: images.decode(b"not an image", MAX, PIXELS)) == (400, "invalid_image")
    png = encode(Image.new("RGB", (100, 100)), "PNG")
    assert _code(lambda: images.decode(png, MAX, 99)) == (413, "payload_too_large")
    assert _code(lambda: images.decode(png[:60], MAX, PIXELS)) == (400, "invalid_image")


def test_for_ocr_and_crop():
    img = Image.new("RGB", (600, 400), "gray")
    out = images.for_ocr(img, 1200)
    assert out.mode == "L"
    assert out.size == (1200, 800)
    assert images.for_ocr(Image.new("RGB", (1210, 10)), 1200).size == (1210, 10)
    assert images.bottom_band(img, 0.25).size == (600, 100)
    assert images.to_png(img)[:4] == b"\x89PNG"


def _png_chunk(kind: bytes, data: bytes) -> bytes:
    crc = struct.pack(">I", zlib.crc32(kind + data))
    return struct.pack(">I", len(data)) + kind + data + crc


def _repeated_exif() -> dict[str, bytes]:
    """Valid images of about 1 MB whose metadata is made of many Exif blocks."""
    png, jpeg = (encode(Image.new("RGB", (8, 8)), f) for f in ("PNG", "JPEG"))
    header = b"Exif\0\0"
    segment = b"\xff\xe1" + struct.pack(">H", len(header) + 3) + header + b"a"
    return {
        # Pillow 12 parses the headers of a single chunk in quadratic time.
        "png headers": png[:33] + _png_chunk(b"eXIf", header * 166_000) + png[33:],
        "png chunks": png[:33] + _png_chunk(b"eXIf", b"") * 83_000 + png[33:],
        "jpeg segments": jpeg[:2] + segment * 90_000 + jpeg[2:],
    }


@pytest.mark.parametrize("name", ["png headers", "png chunks", "jpeg segments"])
def test_decode_refuses_repeated_exif_quickly(name):
    data = _repeated_exif()[name]
    start = time.perf_counter()
    err = _code(lambda: images.decode(data, 10 * MAX, PIXELS))
    assert err == (400, "invalid_image")
    assert time.perf_counter() - start < 1


def test_decode_refuses_broken_exif():
    png = encode(Image.new("RGB", (8, 8)), "PNG")
    data = png[:33] + _png_chunk(b"eXIf", b"not a tiff header") + png[33:]
    assert _code(lambda: images.decode(data, MAX, PIXELS)) == (400, "invalid_image")


def test_decode_only_runs_allowed_decoders(monkeypatch):
    seen = []
    real = Image.open
    monkeypatch.setattr(Image, "open", lambda f, **kw: seen.append(kw) or real(f, **kw))
    images.decode(encode(Image.new("RGB", (4, 4))), MAX, PIXELS)
    assert [set(kw["formats"]) for kw in seen] == [{"JPEG", "PNG", "WEBP", "HEIF"}]
    ico = encode(Image.new("RGB", (16, 16)), "ICO")
    assert _code(lambda: images.decode(ico, MAX, PIXELS)) == (400, "invalid_image")
    tiff = encode(Image.new("RGB", (4, 4)), "TIFF")
    assert _code(lambda: images.decode(tiff, MAX, PIXELS)) == (415, "unsupported_media_type")


@pytest.mark.parametrize("size", [(1, 4000), (1, 60_000), (1200, 9000), (40, 4000)])
def test_for_ocr_bounds_tall_images(size):
    out = images.for_ocr(Image.new("L", size))
    assert out.width <= images.OCR_TARGET_WIDTH
    assert out.height <= images.OCR_MAX_HEIGHT

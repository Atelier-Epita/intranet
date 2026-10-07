import io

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

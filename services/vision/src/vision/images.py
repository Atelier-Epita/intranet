"""Image decoding and preprocessing (in memory only)."""

import io

import pillow_heif
from PIL import Image, ImageOps

from vision import problems

pillow_heif.register_heif_opener()

ALLOWED_FORMATS = frozenset({"JPEG", "PNG", "WEBP", "HEIF"})
OCR_TARGET_WIDTH = 1200


def decode(data: bytes, max_bytes: int, max_pixels: int) -> Image.Image:
    """Decodes an uploaded image, honouring EXIF orientation.

    Args:
        data: Raw file content.
        max_bytes: Maximum accepted size.
        max_pixels: Maximum accepted pixel count.

    Returns:
        A fully loaded RGB image (no file handle, no metadata kept).

    Raises:
        ProblemError: On empty, oversized, unsupported or corrupt input.
    """
    if not data:
        raise problems.bad_request("empty_image", "image is empty")
    if len(data) > max_bytes:
        raise problems.too_large(f"image exceeds {max_bytes} bytes")
    try:
        img = Image.open(io.BytesIO(data))
        if img.format not in ALLOWED_FORMATS:
            raise problems.unsupported_media("supported formats: jpeg, png, webp, heic")
        if img.width * img.height > max_pixels:
            raise problems.too_large("image has too many pixels")
        img.load()
    except problems.ProblemError:
        raise
    except OSError, ValueError, Image.DecompressionBombError:
        raise problems.bad_request("invalid_image", "image cannot be decoded") from None
    out = ImageOps.exif_transpose(img).convert("RGB")
    img.close()
    return out


def for_ocr(img: Image.Image, target_width: int = OCR_TARGET_WIDTH) -> Image.Image:
    """Returns a grayscale, contrast-stretched, normalised-width copy for OCR.

    Args:
        img: Source image.
        target_width: Width the image is scaled to.

    Returns:
        The preprocessed image.
    """
    gray = ImageOps.grayscale(img)
    scale = target_width / gray.width
    if abs(scale - 1) > 0.05:
        size = (target_width, max(1, round(gray.height * scale)))
        gray = gray.resize(size, Image.Resampling.LANCZOS)
    return ImageOps.autocontrast(gray, cutoff=1)


def bottom_band(img: Image.Image, ratio: float) -> Image.Image:
    """Crops the bottom part of an image (where a TD1 MRZ usually sits).

    Args:
        img: Source image.
        ratio: Fraction of the height kept, in (0, 1].

    Returns:
        The cropped image.
    """
    top = round(img.height * (1 - ratio))
    return img.crop((0, top, img.width, img.height))


def to_png(img: Image.Image) -> bytes:
    """Encodes an image as PNG bytes (lossless, fast compression)."""
    buf = io.BytesIO()
    img.save(buf, format="PNG", compress_level=1)
    return buf.getvalue()

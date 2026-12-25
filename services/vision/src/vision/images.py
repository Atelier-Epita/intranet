"""Image decoding and preprocessing (in memory only)."""

import io

import pillow_heif
from PIL import Image, ImageOps

from vision import problems

pillow_heif.register_heif_opener()

# The only decoders Pillow may run on an upload.
ALLOWED_FORMATS = ("JPEG", "PNG", "WEBP", "HEIF")
# Signatures of common images that are refused: GIF, BMP, TIFF.
_OTHER_IMAGES = (b"GIF8", b"BM", b"II*\0", b"MM\0*")
OCR_TARGET_WIDTH = 1200
# Bounds the enlarged copy of very tall images.
OCR_MAX_HEIGHT = 6000
# A photo has one Exif block, a few when it is large. Pillow joins them in quadratic time.
_EXIF_MARKERS = (b"Exif\0\0", b"eXIf")
_MAX_EXIF_BLOCKS = 16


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
    if sum(data.count(m) for m in _EXIF_MARKERS) > _MAX_EXIF_BLOCKS:
        raise problems.bad_request("invalid_image", "image has too many metadata blocks")
    if data.startswith(_OTHER_IMAGES):
        raise problems.unsupported_media("supported formats: jpeg, png, webp, heic")
    try:
        img = Image.open(io.BytesIO(data), formats=ALLOWED_FORMATS)
        if img.format not in ALLOWED_FORMATS:  # MPO is opened by the JPEG decoder.
            raise problems.unsupported_media("supported formats: jpeg, png, webp, heic")
        if img.width * img.height > max_pixels:
            raise problems.too_large("image has too many pixels")
        out = ImageOps.exif_transpose(img).convert("RGB")
    except problems.ProblemError:
        raise
    except OSError, ValueError, SyntaxError, Image.DecompressionBombError:
        raise problems.bad_request("invalid_image", "image cannot be decoded") from None
    img.close()
    return out


def for_ocr(img: Image.Image, target_width: int = OCR_TARGET_WIDTH) -> Image.Image:
    """Returns a grayscale, contrast-stretched, normalised-width copy for OCR.

    Args:
        img: Source image.
        target_width: Width the image is scaled to, less when it would be too tall.

    Returns:
        The preprocessed image.
    """
    gray = ImageOps.grayscale(img)
    scale = min(target_width / gray.width, OCR_MAX_HEIGHT / gray.height)
    if abs(scale - 1) > 0.05:
        size = (max(1, round(gray.width * scale)), max(1, round(gray.height * scale)))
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

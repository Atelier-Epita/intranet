"""QR code (and Data Matrix) detection with zxing-cpp."""

import zxingcpp
from PIL import Image

_FORMATS = [
    zxingcpp.BarcodeFormat.QRCode,
    zxingcpp.BarcodeFormat.MicroQRCode,
    zxingcpp.BarcodeFormat.RMQRCode,
    zxingcpp.BarcodeFormat.DataMatrix,
]
_MAX_SIDE = 2400


def detect(img: Image.Image, image_index: int) -> list[dict]:
    """Decodes every QR-like code in an image.

    Args:
        img: Decoded RGB image.
        image_index: Position of the image in the request.

    Returns:
        One {image_index, text, format} entry per distinct valid code.
    """
    gray = img.convert("L")
    if max(gray.size) > _MAX_SIDE:
        gray.thumbnail((_MAX_SIDE, _MAX_SIDE))
    seen, codes = set(), []
    for res in zxingcpp.read_barcodes(gray, formats=_FORMATS):
        if not res.valid or (res.text, res.format.name) in seen:
            continue
        seen.add((res.text, res.format.name))
        codes.append({"image_index": image_index, "text": res.text, "format": res.format.name})
    return codes

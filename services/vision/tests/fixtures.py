"""Synthetic test fixtures. Never use real identity documents."""

import glob
import io

import segno
from PIL import Image, ImageDraw, ImageFont

from vision.mrz import check_digit

_MONO_CANDIDATES = (
    "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
    "/usr/share/fonts/TTF/DejaVuSansMono.ttf",
    "/usr/share/fonts/liberation/LiberationMono-Regular.ttf",
    "/usr/share/fonts/truetype/liberation/LiberationMono-Regular.ttf",
)


def mono_font(size: int) -> ImageFont.FreeTypeFont | ImageFont.ImageFont:
    """Returns a monospace font, or Pillow's bundled default."""
    for path in (*_MONO_CANDIDATES, *glob.glob("/usr/share/fonts/**/*Mono*.ttf", recursive=True)):
        try:
            return ImageFont.truetype(path, size)
        except OSError:
            continue
    return ImageFont.load_default(size)


def td1_lines(
    *,
    surname: str = "DUPONT",
    given: str = "JEANNE<MARIE",
    birth: str = "950412",
    expiry: str = "330101",
    number: str = "X4RTBPFW4",
    issuer: str = "FRA",
    code: str = "ID",
) -> list[str]:
    """Builds a valid (fictitious) TD1 MRZ with correct check digits."""
    l1 = f"{code}{issuer}{number}{check_digit(number)}".ljust(30, "<")
    l2 = f"{birth}{check_digit(birth)}F{expiry}{check_digit(expiry)}{issuer}".ljust(29, "<")
    composite = l1[5:30] + l2[0:7] + l2[8:15] + l2[18:29]
    l2 += check_digit(composite)
    l3 = f"{surname}<<{given}".ljust(30, "<")[:30]
    return [l1, l2, l3]


def render_lines(lines: list[str], size: int = 34, header: list[str] | None = None) -> Image.Image:
    """Renders text lines on a white card-like canvas (header text on top)."""
    font = mono_font(size)
    width = int(size * 0.62 * 30) + 120
    rows = (header or []) + [""] * 3 + lines
    img = Image.new("RGB", (width, (len(rows) + 2) * int(size * 1.5)), "white")
    draw = ImageDraw.Draw(img)
    for i, text in enumerate(rows):
        draw.text((60, (i + 1) * int(size * 1.5)), text, fill="black", font=font)
    return img


def encode(img: Image.Image, fmt: str = "PNG") -> bytes:
    """Encodes an image."""
    buf = io.BytesIO()
    img.save(buf, format=fmt)
    return buf.getvalue()


def qr_image(payloads: list[str], scale: int = 6) -> Image.Image:
    """Renders one or several QR codes side by side."""
    tiles = []
    for text in payloads:
        buf = io.BytesIO()
        segno.make(text, micro=False).save(buf, kind="png", scale=scale, border=4)
        buf.seek(0)
        tiles.append(Image.open(buf).convert("RGB"))
    width = sum(t.width for t in tiles) + 40 * (len(tiles) + 1)
    canvas = Image.new("RGB", (width, max(t.height for t in tiles) + 80), "white")
    x = 40
    for t in tiles:
        canvas.paste(t, (x, 40))
        x += t.width + 40
    return canvas

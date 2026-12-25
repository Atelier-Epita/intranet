"""Thin Tesseract wrapper: images go through stdin/stdout, never to disk."""

import csv
import io
import subprocess
from dataclasses import dataclass

from PIL import Image

from vision import images

MRZ_WHITELIST = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789<"
# Longest line kept: a name or an MRZ line is far shorter.
MAX_LINE_CHARS = 200
_MRZ_LANG_PREFERENCE = ("mrz", "ocrb", "eng", "fra")


class OCRError(RuntimeError):
    """Raised when Tesseract fails or times out."""


@dataclass(frozen=True)
class Line:
    """One recognised text line.

    Attributes:
        text: Words joined by single spaces.
        confidence: Mean word confidence in [0, 1].
    """

    text: str
    confidence: float


class Tesseract:
    """Runs the Tesseract CLI."""

    def __init__(self, cmd: str = "tesseract", timeout: int = 20) -> None:
        """Creates a runner.

        Args:
            cmd: Executable path or name.
            timeout: Per-run timeout in seconds.
        """
        self.cmd = cmd
        self.timeout = timeout

    def _run(self, args: list[str], stdin: bytes = b"") -> str:
        try:
            proc = subprocess.run(  # noqa: S603 - fixed argv, no shell.
                [self.cmd, *args],
                input=stdin,
                capture_output=True,
                timeout=self.timeout,
                check=False,
            )
        except (OSError, subprocess.TimeoutExpired) as exc:
            raise OCRError(f"tesseract failed: {type(exc).__name__}") from None
        if proc.returncode != 0:
            raise OCRError(f"tesseract exited with {proc.returncode}")
        return proc.stdout.decode("utf-8", errors="replace")

    def languages(self) -> list[str]:
        """Lists installed traineddata languages."""
        out = self._run(["--list-langs"])
        return [ln.strip() for ln in out.splitlines()[1:] if ln.strip()]

    def version(self) -> str:
        """Returns the first line of `tesseract --version`."""
        return self._run(["--version"]).splitlines()[0].strip()

    def lines(
        self, img: Image.Image, lang: str, psm: int = 6, whitelist: str | None = None
    ) -> list[Line]:
        """Recognises text lines with per-line confidence.

        Args:
            img: Preprocessed image.
            lang: Tesseract language(s), e.g. "eng" or "fra+eng".
            psm: Page segmentation mode.
            whitelist: Optional allowed characters.

        Returns:
            The recognised lines, top to bottom.
        """
        args = ["stdin", "stdout", "-l", lang, "--psm", str(psm)]
        if whitelist:
            args += ["-c", f"tessedit_char_whitelist={whitelist}"]
        args += ["-c", "tessedit_create_tsv=1"]
        return parse_tsv(self._run(args, images.to_png(img)))


def parse_tsv(tsv: str) -> list[Line]:
    """Groups Tesseract TSV word rows into lines.

    Args:
        tsv: Raw TSV output.

    Returns:
        Non-empty lines in reading order, cut at MAX_LINE_CHARS.
    """
    groups: dict[tuple[str, str, str, str], list[tuple[str, float]]] = {}
    for row in csv.DictReader(io.StringIO(tsv), delimiter="\t", quoting=csv.QUOTE_NONE):
        text = (row.get("text") or "").strip()
        if row.get("level") != "5" or not text:
            continue
        key = (row["page_num"], row["block_num"], row["par_num"], row["line_num"])
        conf = max(0.0, float(row.get("conf") or 0)) / 100
        groups.setdefault(key, []).append((text, conf))
    return [
        Line(" ".join(w for w, _ in words)[:MAX_LINE_CHARS], sum(c for _, c in words) / len(words))
        for words in groups.values()
    ]


def pick_mrz_lang(configured: str, available: list[str]) -> str:
    """Chooses the Tesseract language used for MRZ lines.

    Args:
        configured: TESSERACT_MRZ_LANG value ("auto" or an explicit language).
        available: Installed languages.

    Returns:
        The language to use.
    """
    if configured != "auto":
        return configured
    for lang in _MRZ_LANG_PREFERENCE:
        if lang in available:
            return lang
    return available[0] if available else "eng"


def pick_text_lang(configured: str, available: list[str]) -> str:
    """Keeps only installed languages from a "a+b" spec (falls back to the spec)."""
    present = [lang for lang in configured.split("+") if lang in available]
    return "+".join(present) or configured

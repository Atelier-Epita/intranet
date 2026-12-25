import shutil
import subprocess

import pytest
from PIL import Image

from vision import ocr

TSV = (
    "level\tpage_num\tblock_num\tpar_num\tline_num\tword_num\tleft\ttop\twidth\theight\tconf\ttext\n"
    "1\t1\t0\t0\t0\t0\t0\t0\t10\t10\t-1\t\n"
    "5\t1\t1\t1\t1\t1\t0\t0\t5\t5\t90\tHELLO\n"
    "5\t1\t1\t1\t1\t2\t0\t0\t5\t5\t70\tWORLD\n"
    "5\t1\t1\t1\t2\t1\t0\t0\t5\t5\t-1\t \n"
    '5\t1\t1\t1\t3\t1\t0\t0\t5\t5\t50\t"X<<\n'
)


def test_parse_tsv_groups_lines():
    lines = ocr.parse_tsv(TSV)
    assert [ln.text for ln in lines] == ["HELLO WORLD", '"X<<']
    assert lines[0].confidence == pytest.approx(0.8)
    assert lines[1].confidence == pytest.approx(0.5)


def test_pick_langs():
    assert ocr.pick_mrz_lang("auto", ["eng", "ocrb", "fra"]) == "ocrb"
    assert ocr.pick_mrz_lang("auto", ["fra", "eng"]) == "eng"
    assert ocr.pick_mrz_lang("auto", ["deu"]) == "deu"
    assert ocr.pick_mrz_lang("auto", []) == "eng"
    assert ocr.pick_mrz_lang("mrz", ["eng"]) == "mrz"
    assert ocr.pick_text_lang("fra+eng", ["fra", "osd"]) == "fra"
    assert ocr.pick_text_lang("fra+eng", []) == "fra+eng"


class _Proc:
    def __init__(self, code=0, out=b""):
        self.returncode = code
        self.stdout = out


def test_runner_builds_argv(monkeypatch):
    seen = {}

    def fake_run(argv, **kw):
        seen["argv"], seen["input"] = argv, kw["input"]
        return _Proc(0, TSV.encode())

    monkeypatch.setattr(subprocess, "run", fake_run)
    lines = ocr.Tesseract("tess", 3).lines(Image.new("L", (5, 5)), "eng", 6, "AB<")
    assert lines[0].text == "HELLO WORLD"
    assert seen["argv"][:6] == ["tess", "stdin", "stdout", "-l", "eng", "--psm"]
    assert "tessedit_char_whitelist=AB<" in seen["argv"]
    assert seen["input"][:4] == b"\x89PNG"


def test_runner_list_langs_and_version(monkeypatch):
    out = {
        "--list-langs": b'List of available languages in "/x" (2):\neng\nfra\n',
        "--version": b"tesseract 5.5.3\n leptonica\n",
    }
    monkeypatch.setattr(subprocess, "run", lambda argv, **kw: _Proc(0, out[argv[1]]))
    t = ocr.Tesseract()
    assert t.languages() == ["eng", "fra"]
    assert t.version() == "tesseract 5.5.3"


@pytest.mark.parametrize(
    "behaviour",
    [
        lambda *a, **k: _Proc(1),
        lambda *a, **k: (_ for _ in ()).throw(OSError("missing")),
        lambda *a, **k: (_ for _ in ()).throw(subprocess.TimeoutExpired("t", 1)),
    ],
)
def test_runner_errors(monkeypatch, behaviour):
    monkeypatch.setattr(subprocess, "run", behaviour)
    with pytest.raises(ocr.OCRError):
        ocr.Tesseract().version()


@pytest.mark.skipif(shutil.which("tesseract") is None, reason="tesseract not installed")
def test_real_tesseract_languages():
    assert ocr.Tesseract().languages()


def test_parse_tsv_bounds_lines():
    words = "".join(f"5\t1\t1\t1\t1\t{i}\t0\t0\t5\t5\t90\tAAAAAAAAA\n" for i in range(10_000))
    (line,) = ocr.parse_tsv(TSV.splitlines(keepends=True)[0] + words)
    assert len(line.text) == ocr.MAX_LINE_CHARS

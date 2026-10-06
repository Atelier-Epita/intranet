from vision import __main__ as entry


def test_main_runs_uvicorn(monkeypatch):
    from tests.conftest import DEV_PUBLIC_KEY  # noqa: PLC0415

    seen = {}
    monkeypatch.setenv("PRINCIPAL_PUBLIC_KEY", DEV_PUBLIC_KEY)
    monkeypatch.setenv("HTTP_PORT", "8123")
    monkeypatch.setattr(entry.uvicorn, "run", lambda app, **kw: seen.update(kw, app=app))
    entry.main()
    assert seen["port"] == 8123
    assert seen["access_log"] is False
    assert seen["app"].title == "Atelier vision"

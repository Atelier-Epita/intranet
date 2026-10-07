"""Entry point: `python -m vision`."""

import uvicorn

from vision import config, logs
from vision.app import create_app


def main() -> None:
    """Loads settings from the environment and serves the API."""
    settings = config.load()
    logs.setup(settings.log_level)
    uvicorn.run(
        create_app(settings),
        host=settings.host,
        port=settings.port,
        log_config=None,
        access_log=False,
        proxy_headers=False,
        server_header=False,
    )


if __name__ == "__main__":  # pragma: no cover
    main()

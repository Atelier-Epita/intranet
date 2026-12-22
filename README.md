# Atelier Intranet

ERP and intranet of L'Atelier, the EPITA makerspace association.

## Quick start

Needs Go 1.27, Node 22, pnpm 11 and Docker with compose.

```sh
make hooks                                      # git hooks
docker compose --profile apps up -d --build     # whole stack
```

Open http://localhost:3000 and log in with `admin` / `admin` (development only). To run the services from source or
from a remote machine, read the [developer quick start](docs/site/docs/dev/quick-start.md).

`make help` lists the other tasks: lint, tests, coverage, images, code generation, security scans.

## Documentation

| Where | Content |
|---|---|
| [`docs/specs`](docs/specs/project.md) | Specifications and decisions |
| [`docs/site`](docs/site/README.md) | User guide, developer guide, API reference |
| [`docs/dev/ci.md`](docs/dev/ci.md) | CI/CD |
| [`deploy/helm/intranet`](deploy/helm/intranet/README.md) | Production chart |

## Layout

`pkg/` shared Go libraries · `services/` microservices · `proto/` internal RPC · `web/` frontend · `docs/`
documentation · `deploy/` Helm chart · `tools/` scripts · `dev/` local stack configuration.

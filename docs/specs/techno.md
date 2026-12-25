# Technologies

For the following technologies the latest production ready (stable) version must be assumed as of 05/10/2026
if an exact version is not given in the following file.
Versions below were verified on 2026-10-06.

## Programming languages

### Golang

Golang version (1.27)
Main development language of the project.

### Typescript

Typescript (7.0.2)
Used for the frontend, it must not be used for the backend.
A Node runtime is allowed only to server-side render the frontend (no business logic, data comes from the API).

### Python

Python (3.14)
May be used for scripting as a secondary language, it can be used in non critical services instead of golang,
if and only if there is a real incentive to use it (e.g. the `vision` service: OCR / MRZ / QR detection).
Only lightweight self-hosted models (old hardware, no GPU).

## Frameworks

- Gin (1.12.0)
- React (19.3.0)
- Docusaurus (3.10)
- Tailwind CSS (4.3) + React Aria Components (1.22), Untitled UI React open-source components (MIT, copied into web/)
- Schedule-X (4.x, MIT) for the events calendar (month / week / day / list views)

## Authentication and Security

- Permify (1.7.4)
- Keycloak (26.8.0)
- OpenStack Barbican (KMS)

## Storage

- PostgreSQL (18.6) — Permify and Documenso only (production deployed with CloudNativePG)
- Valkey (9.1.2)
- Kafka (4.3.1, KRaft)
- MongoDB (9.0.8)
- Immudb (1.11.2)
- S3 API only (Ceph RADOS gateway in production, Garage locally)
- OpenSearch (3.x) for search

## Deployment

- Kubernetes (1.37)
- Openstack (2026.2)
- Docker compose for local testing

## Monitoring

- OpenTelemetry (instrumentation and export)
- Loki (logs)
- Prometheus (metrics)
- Tempo (traces)
- Grafana
- Alertmanager
- SMTP

## Tooling

- lefthook (git hooks)
- golangci-lint, Biome, ruff, `tools/commit-msg.sh` (commit messages)
- Security scanners and SonarQube run by hand (workflows `sec` and `qa`), without blocking releases: govulncheck, trivy, semgrep, gitleaks
  (gosec and osv-scanner only report); OWASP ZAP by hand
- oasdiff (API backward compatibility)
- testcontainers-go (integration tests)

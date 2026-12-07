---
title: Technologies
description: Languages, frameworks, storage, security, deployment and tooling used by the project.
---

# Technologies

Source: `docs/specs/techno.md` (versions verified on 2026-10-06; the latest stable release is assumed when no
version is given). Library versions below come from the `go.mod`, `pyproject.toml` and `package.json` files.

## Languages

| Language | Version | Use |
|---|---|---|
| Go | 1.27 | Main backend language (every service except vision) |
| TypeScript | 7.0.2 | Frontend only (and this documentation site); a Node runtime only renders the frontend server-side |
| Python | 3.14 | Only with a real incentive: the `vision` service (OCR, MRZ, QR detection) |

## Frameworks and main libraries

| Area | Technology |
|---|---|
| HTTP (Go) | Gin 1.12 |
| Internal RPC | ConnectRPC (`connectrpc.com/connect` 1.21), protobuf, buf |
| Kafka client | franz-go 1.22 |
| MongoDB driver | `mongo-driver/v2` 2.9 |
| Valkey client | valkey-go |
| JWT | golang-jwt v5 (Ed25519 principal tokens) |
| OIDC | coreos/go-oidc v3 + x/oauth2 (gateway) |
| Second factors | go-webauthn/webauthn v0.18 (WebAuthn), pquerna/otp v1.5 (TOTP) (authz) |
| Google Workspace | Admin SDK Directory API (`google.golang.org/api`) |
| OpenStack | gophercloud v2 (Barbican) |
| S3 | aws-sdk-go-v2 |
| Frontend | React 19.3, TanStack Start / Router / Query, i18next, CSS modules, Vite |
| Python service | FastAPI, uvicorn, Pillow (+ pillow-heif), zxing-cpp, Tesseract CLI, PyJWT |
| Documentation | Docusaurus 3.10, docusaurus-plugin-openapi-docs 5.2, Mermaid |

## Authentication and security

| Technology | Version | Use |
|---|---|---|
| Keycloak | 26.8.0 | Authentication (Google only), sessions, login events; second factors live in authz |
| Permify | 1.7.4 | Relationship-based authorization engine (schema generated from the permission catalogue) |
| OpenStack Barbican | — | KMS holding the key encryption key (KEK) |

## Storage

| Technology | Version | Use |
|---|---|---|
| MongoDB | 9.0.8 | Main database, one database per service, replica set (transactions) |
| Kafka | 4.3.1 (KRaft) | Internal asynchronous messaging |
| Valkey | 9.1.2 | Sessions, rate limits, caches |
| immudb | 1.11.2 | Tamper-evident audit log |
| S3 API | — | Ceph RADOS Gateway in production, Garage locally |
| OpenSearch | 3.x | Search ([search](./services/search.md) service) |

## Deployment

Kubernetes 1.37 on OpenStack 2026.2 in production (out of scope for now), Docker compose locally.
Go images use multi-stage builds on `gcr.io/distroless/static-debian13:nonroot`.

## Monitoring

OpenTelemetry (instrumentation and export), Prometheus (metrics), Loki (logs), Tempo (traces), Grafana,
Alertmanager, SMTP. Only the instrumentation exists in the code today; the monitoring stack is not part of the
local compose file.

## Tooling

| Tool | Use |
|---|---|
| lefthook | Git hooks |
| golangci-lint, Biome, ruff | Linters (pre-commit on staged files) |
| `tools/commit-msg.sh` | Conventional commit check (commitlint equivalent) |
| buf | Proto lint and code generation |
| testcontainers-go | Integration tests |
| gosec, govulncheck, trivy, semgrep, OWASP ZAP | Security scans at release time only |
| oasdiff | API backward compatibility checks (planned) |

---
title: Technologies
description: Languages, frameworks, storage and tooling, and what each one is used for.
---

# Technologies

The infrastructure versions are set in `docs/specs/techno.md`; library versions are in the `go.mod`,
`package.json` and `pyproject.toml` files.

| Area | Technology | Use |
|---|---|---|
| Languages | Go | Every service except `vision` |
| | TypeScript | Web app and this site only |
| | Python | `vision` (OCR, MRZ, QR codes) |
| Backend | Gin | HTTP APIs |
| | ConnectRPC, buf | Internal RPC and its generated code |
| | franz-go, mongo-driver v2, valkey-go, aws-sdk-go-v2 | Kafka, MongoDB, Valkey, S3 clients |
| | go-oidc, golang-jwt | Login, principal tokens |
| | go-webauthn, pquerna/otp | Second factors |
| | MCP Go SDK | `mcp` |
| Vision | FastAPI, Tesseract, zxing-cpp, Pillow | Card reading and QR detection |
| Frontend | React, TanStack Start, Router and Query, Vite | Server-rendered web app |
| | Tailwind CSS, React Aria Components, Untitled UI | Styles and components |
| | i18next, Schedule-X | Translations, calendar |
| Identity | Keycloak | Google login, sessions, login events |
| | Permify | Relationship-based authorization engine |
| | OpenStack Barbican | Key encryption key in production |
| Storage | MongoDB | One database per service, replica set |
| | PostgreSQL | Permify and Documenso |
| | Kafka | Events between services |
| | Valkey | Sessions, rate limits, caches |
| | immudb | Tamper-evident audit log |
| | S3 | Ceph RGW in production, Garage locally |
| | OpenSearch | Search index |
| Signature | Documenso | Electronic signature, called by `signatures` only |
| Monitoring | OpenTelemetry, Alloy, Prometheus, Loki, Tempo, Grafana, Alertmanager | See [observability](./architecture/observability.md) |
| Deployment | Kubernetes with the Helm chart `deploy/helm/intranet` | Production |
| | Docker compose | Local stack |
| Quality | lefthook, golangci-lint, Biome, ruff | Hooks and linters |
| | testcontainers, Vitest, Playwright, pytest | Tests |
| Documentation | Docusaurus, docusaurus-plugin-openapi-docs, Mermaid | This site |

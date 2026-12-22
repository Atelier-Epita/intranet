---
title: Observability
description: Logs, traces, metrics, alerts and the local monitoring stack.
---

# Observability

| Signal | Produced by | Stored in |
|---|---|---|
| Logs | slog JSON on stdout, with trace and span IDs | Loki, collected by Alloy |
| Traces | OpenTelemetry, exported when `OTEL_EXPORTER_OTLP_ENDPOINT` is set | Tempo, through Alloy |
| Metrics | `/metrics` on `METRICS_ADDR` | Prometheus |
| Alerts | Prometheus rules | Alertmanager, then the [notifications](../services/notifications.md) service |

`make up-monitoring` starts the stack: Grafana on http://localhost:3001 with Prometheus, Loki and Tempo as
sources, linked by trace ID. Its configuration is in `dev/monitoring/`.

| Alert | Condition |
|---|---|
| `ServiceDown` | A target has been down for 2 minutes |
| `HighServerErrorRate` | More than 5 % of the answers are 5xx for 5 minutes |

- The request ID travels in the principal token (`rid`) and in audit records, next to the trace ID.
- Kafka events carry `traceparent`. Calls to authz do not propagate the trace.
- `/healthz` always answers 200; `/readyz` checks the dependencies of the service. Neither is logged.

# gateway

Public entry point (port 8080): sessions, API keys, rate limits and routing. Documentation and env vars:
[`docs/site/docs/dev/services/gateway.md`](../../docs/site/docs/dev/services/gateway.md). API: `openapi.yaml`.

```sh
go test -short ./...   # unit tests
go test ./...          # adds Valkey and Kafka containers, or VALKEY_TEST_ADDR / KAFKA_TEST_BROKERS
```

---
title: Shared libraries
description: What each package of the shared Go module pkg/ is for.
---

# Shared libraries

`pkg/` is one Go module used by every Go service. Services keep only their domain code; anything two services need
goes there. For the API of a package, run `go doc -all ./<package>` in `pkg/`.

## Service start-up

| Package | Role |
|---|---|
| `service` | Starts a service: logs, telemetry, MongoDB, Kafka, HTTP server, outbox relay, consumers and periodic jobs, all stopped together |
| `config` | Reads env vars and reports every bad one at once; settings common to all services |
| `httpx` | Gin server with request ID, tracing, access log, health checks; binding, paging and error helpers |
| `logging` | JSON logs with trace IDs |
| `telemetry` | OpenTelemetry traces and Prometheus metrics |

## Identity and permissions

| Package | Role |
|---|---|
| `principal` | Signed token between the gateway and the services; session user or key owner |
| `arn` | Builds, parses and matches resource identifiers |
| `catalog` | Every permission of the platform |
| `authzclient` | Asks [authz](./api/rpc-authz.md#client) for decisions |
| `attachment` | Endpoint through which a service decides on the files of its own resources |
| `gen` | Generated RPC code; never edited |

## Data

| Package | Role |
|---|---|
| `mongox` | MongoDB connection, reads, pages, transactions and indexes |
| `eventstore` | Saves an aggregate with its events and audit records. The state must have no `version` field |
| `docstore` | The same for versioned documents without an event log |
| `outbox` | Messages written with the data, then relayed to Kafka |
| `lease` | One replica at a time for a job or a critical section |
| `s3x` | S3 client and presigned URLs |
| `cryptox` | Data keys per subject, crypto-shredding; KEK from env or Barbican |
| `blindindex` | Search in sealed names with keyed hashes |
| `text` | Folds accents and splits text into search terms |

## Messaging and calls

| Package | Role |
|---|---|
| `kafkax` | Producer and consumers with retries and dead letters |
| `cloudevent` | Event envelope |
| `audit` | Audit record, identifiers only |
| `svcclient` | HTTP calls to other services: identity, timeout, size limit, error mapping |

## API helpers

| Package | Role |
|---|---|
| `problem` | RFC 9457 errors |
| `pagination` | Opaque cursors, sort orders a list accepts |
| `ids` | ULIDs |
| `clock` | Time that tests can set |
| `csvx`, `csvimport` | CSV columns, reading and writing; all-or-nothing import. See [CSV formats](./csv-formats.md) |
| `label` | SVG labels with QR code, shared by inventory and projects |
| `pdfx` | PDF helpers and embedded fonts |

## Tests

| Package | Role |
|---|---|
| `testkit` | Fake clock, principals, authz and outbox; requests to an API |
| `service/servicetest` | Starts a whole service, checks its jobs and its settings |
| `mongox/mongotest` | MongoDB container, or `MONGO_TEST_URI`; a new database per call |
| `kafkax/kafkatest` | Kafka container, or `KAFKA_TEST_BROKERS` |
| `s3x/garagetest` | Garage (S3) container with a bucket, or `S3_TEST_*` |

The three containers are skipped with `go test -short`.

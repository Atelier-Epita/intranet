---
title: Planned services
sidebar_label: Planned services
description: Services described in the specs but not started yet - devices.
---

# Planned services

:::info Not started
None of these services has code yet ([projects](./projects.md), [finance](./finance.md), [bank-sync](./bank-sync.md) and [search](./search.md) are implemented). This page summarises what the specs (`docs/specs/architecture.md`,
`features.md`, `security.md`, `project.md`) and the permission catalogue (`pkg/catalog`) already say about them.
Phases follow the delivery order of `project.md`. Topics follow the `<service>.<aggregate>.v1` convention
([Kafka](../architecture/kafka.md)); exact topic names are not defined yet unless quoted below.
:::

| Service | Phase | Summary |
|---|---|---|
| [devices](#devices) | 6 | Device registry, label printing, Moonraker, Cricut / embroidery libraries |


## devices

- **Role**: generic device registry (Raspberry Pis) with API keys, label printing (mock driver for now), Moonraker
  (Mainsail) sync for 3D printers (status, print history, filament consumption, manual attribution to a user or
  project), Cricut design library (SVG) with job and consumable logging, embroidery machine library limited to the
  current project designs (theoretical design only).
- **Planned inputs**: `inventory.label.v1` `print_requested` (already published by inventory).
- **Constraints**: devices only use the public HTTP API with API keys; Kafka stays internal.
- **Catalogue**: `devices.device.*`, `devices.job.submit`, `devices.file.manage`.
- **Planned dependencies**: authz, inventory (labels), projects (design libraries, print attribution).

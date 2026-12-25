---
title: devices
description: Machine registry, device keys, agent jobs, label printing, 3D printers and design files.
---

# devices

Registers the machines of each site and connects them. A machine only talks to the HTTP API, with its own key.

| `kind` | Integration |
|---|---|
| `label_printer` | Agent: prints inventory and production labels |
| `printer_3d` | Moonraker: state, history, filament |
| `cutter`, `embroidery` | Design files, jobs logged by hand |
| `raspberry_pi` | Agent with free-form jobs |
| `other` | Agent, or jobs logged by hand |

OpenAPI: [devices](/dev/api/devices).

## Permissions

| Action | Permission |
|---|---|
| Read devices, jobs, prints | `devices.device.read`; otherwise 404 |
| Create; delete | `devices.device.create`; `devices.device.delete` |
| Edit, rotate the key, Moonraker settings, synchronise, cancel or retry a job | `devices.device.update` |
| Send a job, log one, attribute a print, retry its stock | `devices.job.submit` on the site or the project |
| Attribute a print to someone else, change or clear the attribution of someone else | Also `devices.device.update` |
| Add design files | `devices.file.manage` |
| Prints attributed to oneself (`/v1/devices/me/prints`) | Signed-in user, never an API key |
| Agent API | Key of the device |

Stock is written with the rights of the caller, who also needs `inventory.stock.adjust`; without it the job is logged
and its stock line is `failed`. Consumables must be of the site of the machine.

## Device keys

Creating a device returns its key once. The key only opens `/v1/devices/agent/`, and stops working when the device
is disabled or deleted. `POST /v1/devices/{id}/credentials/rotate` replaces it.

## Agent API

| Route | Use |
|---|---|
| `POST /v1/devices/agent/heartbeat` | Status `online` or `error`, metadata |
| `GET /v1/devices/agent/jobs?wait=` | Waits up to 30 s for jobs, then marks them `delivered` |
| `POST /v1/devices/agent/jobs/{id}/ack`, `/done`, `/fail` | Progress; a result up to 16 KiB, or an error without personal data |
| `GET /v1/devices/agent/jobs/{id}/label.svg` | Label to print |

A job goes `queued → delivered → running → done` or `failed`, or is `cancelled`. The job `devices-maintenance` sends
unacknowledged jobs again, fails those that run too long, and marks silent devices `offline`.

**Labels**: each print request becomes a job for the chosen printer if it is online, otherwise for an online printer
of the site in turn. Without one, the job waits for the first that connects. The `source` of a label job is empty for
an inventory item, `location`, or `projects` for a production item (`sales` in older jobs, read from projects too).

## 3D printers

`PUT /v1/devices/{id}/moonraker` sets the server, the filament item and its weight per metre. The service then reads
the state and history every `DEVICES_MOONRAKER_INTERVAL`.

- The URL is `http` or `https`, without credentials, query or fragment. Loopback, link-local and multicast addresses
  are refused, and redirects are not followed. The local network is allowed.
- The API key is sealed and never returned. Changing the server requires `api_key` again (422 otherwise); `null`
  keeps it, an empty string removes it.
- `last_error` is `unreachable`, `unauthorized`, `invalid_answer` or `not_found`.

Moonraker has no users: a member attributes a print to themselves or a project, and can take the filament out of the
stock. Each stock line is `pending`, `done` or `failed`, and is written only once, even when retried. A line is `pending`
only once the right of its author is checked, because the maintenance job retries it as the service.

## Files and logs

Designs are [files](./files.md) of the device or of a project. Jobs on a cutter, an embroidery machine or another
device are logged with `POST /v1/devices/{id}/logs`, with up to 20 consumables.

Reading designs straight from the embroidery machine is not implemented. The idea: a Raspberry Pi agent mirrors the
designs of the current project on a read-only share of the workshop network.

## Raspberry Pi agent

`services/devices/cmd/devices-agent` is the reference agent. Its only driver, `mock`, writes each job as a JSON line.

```sh
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o devices-agent ./services/devices/cmd/devices-agent
```

Copy it to `/usr/local/bin`, store the key in `/etc/atelier/devices-agent.key` (mode 600) and create
`/etc/systemd/system/devices-agent.service`:

```ini
[Unit]
Description=Atelier devices agent
After=network-online.target
Wants=network-online.target

[Service]
Environment=DEVICES_API_URL=https://api.atelier-maker.fr
Environment=DEVICES_API_KEY_FILE=/etc/atelier/devices-agent.key
Environment=DEVICES_AGENT_DRIVER=mock
Environment=DEVICES_AGENT_OUTPUT=/var/log/devices-agent/jobs.log
ExecStart=/usr/local/bin/devices-agent
DynamicUser=yes
LogsDirectory=devices-agent
Restart=always

[Install]
WantedBy=multi-user.target
```

After `systemctl enable --now devices-agent`, the device turns online. `DEVICES_AGENT_HEARTBEAT` and
`DEVICES_AGENT_WAIT` (both `30s`) set its pace.

## Events and audit

| Topic | Content |
|---|---|
| in `inventory.label.v1`, `projects.label.v1` | Print requests |
| in `members.member.v1` | `erased`: removed from the prints |
| out `devices.device.v1`, `devices.job.v1`, `devices.print.v1` | Devices, jobs without their payload, prints |
| out `audit.records.v1` | Every write, job results, status changes; heartbeats are not audited |

## Data

Database `devices`: `devices`, `jobs`, `prints`, `counters`, `data_keys`, `outbox`, `locks`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Issues keys, reads labels |
| `INVENTORY_URL`, `PROJECTS_URL` | localhost ports | Labels, stock |
| `DEVICES_OFFLINE_AFTER` | `2m` | Silence before `offline` |
| `DEVICES_MAINTENANCE_INTERVAL` | `30s` | Maintenance job |
| `DEVICES_MOONRAKER_INTERVAL` | `30s` | 3D printers |
| `DEVICES_HTTP_TIMEOUT` | `10s` | Outgoing calls |
| `DEVICES_JOB_ACK_TIMEOUT`, `DEVICES_JOB_MAX_ATTEMPTS`, `DEVICES_JOB_RUN_TIMEOUT` | `2m`, `5`, `1h` | Jobs |

It also needs the KEK variables.

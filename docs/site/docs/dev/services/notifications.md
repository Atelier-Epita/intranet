---
title: notifications
description: Notification centre, e-mail, Discord and signed webhooks, broadcasts and monitoring alerts.
---

# notifications

Turns platform events, monitoring alerts and broadcasts into notifications, and sends them on the channels each user
chose: `in_app`, `email`, `discord` and `webhook`. There is no browser push, and external borrowers are not
notified.

OpenAPI: [notifications](/dev/api/notifications).

## Permissions

| Action | Permission |
|---|---|
| Own notifications, preferences, webhooks and deliveries | User session |
| Webhooks of the organization, with their deliveries | `notifications.webhook.manage` |
| Broadcasts: list, send | `notifications.broadcast.send` |
| `POST /internal/v1/alerts` (Alertmanager, not routed) | Bearer `ALERT_WEBHOOK_TOKEN` |

## Types

The person who caused an event is not notified. Holders of a permission are read from authz; those who only have it
through the default role are not found.

| Type | Recipients | E-mail by default |
|---|---|---|
| `borrowing.due_soon`, `borrowing.overdue` | Member who borrowed | yes |
| `borrowing.approval_requested` | `borrowing.sheet.approve` | no |
| `inventory.stock_low`, `inventory.issue_reported` | `inventory.issue.handle` | no |
| `inventory.maintenance_due` | Assignee, `inventory.maintenance.manage` | no |
| `finance.purchase_requested`, `finance.expense_submitted` | `finance.purchase.approve`, `finance.expense.approve` | yes |
| `finance.purchase_decided`, `finance.expense_decided` | Requester | yes |
| `finance.invoice_paid` | Creator of the invoice | no |
| `bank.consent_expiring`, `bank.consent_expired` | `finance.account.manage` | yes |
| `members.training_expiring` | Member | yes |
| `members.document_to_sign` | Every active member, when a version needs a signature | yes |
| `projects.member_added` | Added member | no |
| `events.public_event_created` | Users who asked for it | off by default |
| `monitoring.alert` | `notifications.broadcast.send`, and `ALERT_EMAIL` | yes |
| `notifications.broadcast` | Every active member | no |

All types except `events.public_event_created` are in the notification centre by default. Webhooks of the
organization only receive types without personal data.

## Delivery

- One delivery per event, recipient and channel. A failure is retried with a growing delay up to
  `DELIVERY_MAX_ATTEMPTS`; a permanent error stops at once.
- **E-mail**: address and language are read from members when sending and never stored. French or English, text and
  HTML.
- **Webhook**: a CloudEvent `atl.notification.<type>`. Check
  `X-Atl-Signature: sha256=<HMAC-SHA256 of the raw body>` with the secret, shown once at creation or rotation.
- Webhook calls refuse private addresses and redirects. URLs and secrets are sealed.
- Personal webhooks are silent while their member is deleted, and removed on erasure.

## Events and audit

| Topic | Content |
|---|---|
| in | The [sources](../architecture/kafka.md#topics), and `members.member.v1` |
| out `notifications.broadcast.v1`, `notifications.delivery.v1` | Broadcast to send; `failed` |
| out `audit.records.v1` | `notifications.preference.*`, `webhook.*`, `broadcast.send`, `notification.*`, `member.erase` |

## Data

Database `notifications`: `notifications`, `deliveries`, `webhooks`, `preferences`, `broadcasts`,
`invoice_creators`, `data_keys`, `outbox`, `locks`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PRINCIPAL_SIGNING_KEY` | required | Reads members and permission holders |
| `MEMBERS_URL` | `http://localhost:8082` | Contacts, trainings |
| `WEB_URL` | `http://localhost:3000` | Links in messages |
| `SMTP_HOST`, `SMTP_PORT` | empty, `587` | No e-mail without a host. Port 465 uses TLS, others STARTTLS |
| `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_TIMEOUT` | empty, empty, `15s` | SMTP account |
| `SMTP_FROM` | `Atelier <noreply@localhost>` | Sender |
| `EMAIL_RATE_INTERVAL` | `200ms` | Time between two e-mails |
| `ALERT_EMAIL` | empty | Addresses that receive the alerts |
| `ALERT_WEBHOOK_TOKEN` | empty | Required in production |
| `DELIVERY_INTERVAL`, `DELIVERY_BATCH` | `5s`, `100` | Delivery job |
| `DELIVERY_MAX_ATTEMPTS`, `DELIVERY_BACKOFF`, `DELIVERY_MAX_BACKOFF` | `8`, `30s`, `1h` | Retries |
| `WEBHOOK_TIMEOUT` | `10s` | Webhook calls |
| `WEBHOOK_ALLOW_PRIVATE`, `WEBHOOK_ALLOW_HTTP` | `false` | Development only |
| `TRAINING_NOTICE`, `TRAINING_CHECK_INTERVAL` | `720h`, `24h` | Expiring trainings |
| `BROADCAST_MAX_RECIPIENTS`, `CONTACT_CACHE_TTL` | `5000`, `10m` | Limits |

It also needs the KEK variables; the `notifications-rewrap` job follows a
[change of KEK](../architecture/encryption.md#changing-the-kek). In the local stack, e-mails arrive in Mailpit (`http://localhost:8025`).

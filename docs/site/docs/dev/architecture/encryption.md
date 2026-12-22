---
title: Encryption and crypto-shredding
sidebar_label: Encryption
description: Per-person data keys, the key that wraps them, and what each service seals.
---

# Encryption and crypto-shredding

Personal data is encrypted field by field with `pkg/cryptox`. Each **subject** has its own data key (DEK, AES-GCM),
stored in the `data_keys` collection of the service and wrapped by a key encryption key (KEK). The KEK comes from
OpenStack Barbican in production and from `CRYPTO_KEK` locally.

**Crypto-shredding** is deleting the data key: every copy of the sealed data (state, events, Kafka, backups)
becomes unreadable.

| Service | Subject | Sealed |
|---|---|---|
| members | member | Personal e-mail, phone, birth date; every personal field in events. Names stay clear in the state for search |
| members | provisioning | Identity and initial password until the account is created |
| borrowing | external person, or member | Names, birth date, contact, ID photo |
| finance | customer or supplier | Name, address, e-mails and phone of individuals |
| authz | user | TOTP secret |
| bank-sync | connection | Bank token or session |
| devices | device | Moonraker API key |
| notifications | webhook | URL and signing secret |

Sealed names are searched through a **blind index** (`pkg/blindindex`): keyed hashes of the words and of their
prefixes. Its key is as sensitive as the KEK.

Audit records hold no personal data, so they are kept after an [erasure](./flows.md#member-erasure).

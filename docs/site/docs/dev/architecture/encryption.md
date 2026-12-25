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
| members | member | Personal e-mail, phone, birth date; every personal field in events, with the Google account ID. Names stay clear in the state for search |
| members | provisioning | Identity and initial password until the account is created, or `MEMBER_PROVISIONING_TTL` after the last failure |
| borrowing | external person, or member | Names, birth date, contact, ID photo |
| finance | customer or supplier | Name, address, e-mails, phone and notes of individuals |
| finance, bank-sync | `bank-account:<id>` | Counterparty and remittance text of each bank transaction, bound to the transaction |
| authz | user | TOTP secret |
| bank-sync | connection | Bank token or session |
| devices | device | Moonraker API key |
| notifications | webhook | URL and signing secret |

A value is bound to its subject **and its field** (`SealField`): copied into another
field or document, it does not open. Values without the `v2:` prefix are bound to the subject only; they still open,
and are bound to their field when they are written again.

An instance keeps an opened data key for 30 seconds. After a shredding, the instance that did it forgets the key at
once; the others may still read the data for that time.

## Changing the KEK

Every data key stores the ID of the KEK that wraps it. A service opens keys with the active KEK or with one of the
decrypt-only ones (`CRYPTO_KEK_DECRYPT`, or `CRYPTO_KEK_BARBICAN_DECRYPT_SECRET_IDS`; lists separated by commas), and
always wraps with the active one. The `<service>-rewrap` job of each service in the table wraps its older keys again
every hour; the data itself is not touched.

1. Add the new KEK to the decrypt-only list and deploy: every instance can now read it.
2. Make it the active KEK, put the former one in the decrypt-only list, and deploy.
3. Remove the former KEK from a service once no document of its `data_keys` has the former `kek_id`.

Backups older than step 3 need the former KEK: keep it offline as long as they exist.

Sealed names are searched through a **blind index** (`pkg/blindindex`): keyed hashes of the words and of their
prefixes. Its key is as sensitive as the KEK.

Audit records hold no personal data, so they are kept after an [erasure](./flows.md#member-erasure).

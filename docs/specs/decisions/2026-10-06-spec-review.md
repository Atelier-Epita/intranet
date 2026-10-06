# Open Questions & Spec Review

Review of the specs (`project.md` and linked documents) before implementation.

## How to answer

- Every item has an ID (`I-01`, `Q-12`, ...) and an `Answer:` line.
- Write your answer after `Answer:`. `OK` means the **Proposal** is accepted as is.
- Items without a proposal need an explicit answer.
- Once answered, answers will be folded back into the relevant spec files and this file archived.

Sections:

1. [Inconsistencies](#1-inconsistencies)
2. [Legal & compliance risks](#2-legal--compliance-risks)
3. [Technical risks](#3-technical-risks)
4. [Missing specifications](#4-missing-specifications)
5. [Proposed architecture](#5-proposed-architecture)
6. [Questions per domain](#6-questions-per-domain)

---

## 1. Inconsistencies

### I-01 — Number of poles
`context.md` says "3 poles" but lists 6: Tech, Vélo, Textile, Mécanique, 3D printing, Communication.
Also, `context.md` lists 4 maker-space zones (Kiosque numérique, mécanique, électronique, zone de tests) that do not map to the poles.

**Proposal:** poles and zones are two distinct concepts (organisational unit vs physical area). Fix the count.

Answer:
Ignore the physical area the list is not up to date anyway (except maybe for the inventory like storage location), the count is 6 and not 3 the list is correct

### I-02 — Redis vs Valkey
`methodology.md` mentions Redis, `techno.md` mentions Valkey.

**Proposal:** Valkey everywhere (Redis protocol compatible).

Answer: OK

### I-03 — S3 backend: RADOS Gateway + Swift
`techno.md` lists both Ceph RGW and OpenStack Swift.

**Proposal:** code only talks the S3 API. Swift is not used by the application (or is only the OpenStack infra backend).

Answer: OK

### I-04 — Doxygen vs Google style for Go
`codingstyle.md` requires Google style **and** Doxygen comments. Google Go style uses godoc comments; Doxygen in Go is non-idiomatic and not supported by tooling (`go doc`, pkg.go.dev).

**Proposal:** godoc for Go, TSDoc for TypeScript, docstrings (Google style) for Python.

Answer: OK

### I-05 — Docusaurus not in technology list
`codingstyle.md` requires Docusaurus, `techno.md` does not list it.

**Proposal:** add Docusaurus (latest stable) to `techno.md`.

Answer: OK

### I-06 — Branch prefixes vs conventional commit types
`git.md` gives `bug/xxx` as example, conventional commits use `fix`.

**Proposal:** branch prefixes = conventional commit types: `feat/`, `fix/`, `docs/`, `refactor/`, `chore/`, `ci/`, `test/`, `perf/`.

Answer: OK

### I-07 — Projects vs treasury access
`features.md` says projects cannot access the treasury module, but invoices/quotes must be integrated with projects.

**Proposal:** project members see only invoices/quotes linked to their project (project-scoped view, read or draft). Global treasury (bank, accounting, other projects) stays restricted.

Answer:
Proposal is OK, more info, project treasury might need approval from an authorised person, like to buy materials and this is approved by someone who has access to global treasury (of course more fine grained permission than this using permify)

### I-08 — Keycloak ID as primary key vs non-member borrowers
`methodology.md`: Keycloak ID is the primary key for users. Borrowers may be non-members with no Keycloak account.

**Proposal:** separate `ExternalPerson` entity (own UUID) for non-members, with optional later linking to a Keycloak user if they become a member.

Answer: OK

### I-09 — "Members of the association can create events" vs reservation control
Every member can create an event, but events are makerspace reservations. No mention of conflicts or approval.

**Proposal:** see Q-30 / Q-31.

Answer: OK

### I-10 — Admin mode scope
`frontend.md`: admin mode shows resources the user normally has no access to, but admin menus (user management, finance) do not require the toggle. Boundary between "admin mode" and "admin menu" must be explicit per module.

**Proposal:** each permission is flagged `elevated: true|false`; elevated permissions only apply when admin mode is on. Admin menus use non-elevated permissions.

Answer:
The admin mode is seen as kind a permission bypass (of course limited thru the permify at the same time) it is made so that a an admin can use the platform more easly when using it as user, for exemple only showing it's own project and not a list
of 100s of projects that he has to sort thru

### I-11 — Co-author attribution
`git.md` forbids co-author lines. Noted: commits will contain no co-author trailer.

Answer:
Yes no co-author, add it to a agents.md/claude.md file as well as other instructions you find relevent in the spec

---

## 2. Legal & compliance risks

### L-01 — GDPR right to erasure vs immutable audit logs (immudb)
immudb is append-only; personal data written to it can never be erased.

**Proposal:**
- Audit entries contain only the Keycloak UUID (pseudonymous), action, resource ID, timestamp, IP — no names, emails or free text containing PII.
- PII lives in MongoDB and is deleted/anonymised on erasure.
- Optional: crypto-shredding (per-user encryption key, destroyed on erasure) for any PII that must appear in audit payloads.
- Legal basis for keeping audit logs: legitimate interest / legal obligation, with a defined retention period.

Answer:
OK and add crypto-shredding but not to the audit logs, on user deletion delete the associated key but we must be able to match the person information to it's ID notably when someone has borrowed and did not give it back, this is legitamte intereset
Do not forget that removing a user does not mean that the user is no longer a member

### L-02 — Storage of identity documents
ID cards are sensitive under CNIL guidance. Collection must be minimal, justified, time-limited and secured.

**Proposal:**
- Encrypt at rest with envelope encryption (dedicated key, separate bucket).
- Every access to an ID document logged in the audit.
- Keep only extracted fields (name, birth date, document type) + photo for the duration of the borrowing, purge photo X days after return (see Q-20).
- Explicit consent / information notice shown to the borrower.

Answer: OK, archive the name and birth date and delete the rest after borrowing

### L-03 — Invoicing legal requirements (France)
- Sequential numbering without gaps, mandatory mentions, 10-year archiving, no modification after issuance (only credit notes).
- If the association is not subject to VAT: mention "TVA non applicable, art. 293 B du CGI".
- E-invoicing reform: reception mandatory for all companies from Sept 2026, emission for SMEs from Sept 2027, via an approved platform (PA/PDP) and Factur-X / UBL / CII formats. Applicability to a non-profit depends on its VAT status and commercial activity.

**Proposal:** generate Factur-X PDFs from day one; design an adapter for a PA/PDP later.

Answer: OK, we are not VAT exempt, so we, ourselves pays the vat and do not redistribute it to the final consumer, our consumer may or may not be vat exempt, they maybe individual, or enterprise, ...

### L-04 — Bank data (PSD2)
Read-only bank access is an AIS service under PSD2; requires a licensed aggregator and consent renewal every 90–180 days.

**Proposal:** handle consent expiry with notifications to treasurers.

Answer: OK

### L-05 — Legal footer (mentions légales)
Must contain: association name, RNA number, SIRET (if any), registered address, publication director, hosting provider (name, address, phone), contact. Plus privacy policy and cookie information.

**Proposal:** values provided through config/env, pages editable by admins.

Answer: OK

### L-06 — Cookies and consent
If only strictly necessary cookies (session, language) are used, no consent banner is required.

**Proposal:** no third-party trackers, no analytics requiring consent → no banner.

Answer: OK

### L-07 — Data processing register & DPO
GDPR requires a register of processing activities. Not an app feature but the app should help (data export per user, retention settings).

**Proposal:** implement user data export (right of access/portability) and configurable retention per data type.

Answer: OK, user export must not leak confidential information that does not concern the user

### L-08 — Accessibility (RGAA / EAA)
The European Accessibility Act applies from June 2025 to some services. The spec already asks for alt text; full WCAG 2.2 AA is a broader commitment.

**Proposal:** target WCAG 2.2 AA (font choice already aligned: Atkinson Hyperlegible).

Answer: OK

---

## 3. Technical risks

### T-01 — Plaid coverage in France
Plaid's coverage of French banks is limited. EU-native aggregators: Powens (ex Budget Insight), Bridge, Tink, Enable Banking. GoCardless Bank Account Data stopped onboarding new customers.

**Proposal:** abstract a `BankProvider` interface; choose provider after Q-40.

Answer: OK

### T-02 — Google Calendar ICS refresh delay
Google Calendar polls subscribed ICS feeds only every ~12–24 h. "Constantly updated" is not achievable through ICS in Google.

**Proposal:** push events through the Google Calendar API to shared calendar(s); ICS feed kept for other clients (Apple, Thunderbird, Outlook), tokenised per user.

Answer: OK

### T-03 — IAM-style policies on Permify
Permify is relationship-based (Zanzibar) with a static schema. Dynamic roles created at runtime must be modelled as entities (`role` → `permission` → `resource`). Conditions (IP, time) use Permify ABAC rules. Explicit **deny** is not native.

**Proposal:** allow-only model + API key restrictions (IP/CIDR, expiry, scopes) enforced at the gateway. See Q-11.

Answer: OK, can't scope be handled by permify ?

### T-04 — Two sources of truth for roles (Keycloak vs Permify)
**Proposal:** Keycloak = authentication, identity, sessions, MFA, login events. Permify = all authorization. Keycloak roles only used for coarse realm-level flags (e.g. `intranet-admin`), if at all.

Answer: There should be an option on the roles (on the app side) to match a permify role to a keycloak role, those role will be used as global role and not project roles

### T-05 — Global fuzzy search
MongoDB community edition has no production-ready full-text fuzzy search. Results must also be filtered by the user's permissions.

**Proposal:** add a search engine (Meilisearch: light, typo-tolerant) fed from Kafka events, permission filtering via Permify `LookupEntity` + per-site/per-project filters. See Q-60.

Answer: OK

### T-06 — Cricut has no API
Cricut Design Space is cloud-only with no official API.

**Proposal:** integration limited to file library (SVG designs), job logs and consumables tracking (heat transfer sheets).

Answer: OK

### T-07 — Maison Broderie MIRROR integration
Likely proprietary protocol. Need file transfer method and format (DST, EXP, PES, ...). Hatch 2 exports must be stored and versioned.

**Proposal:** design file library (Hatch source + machine export) + manual job logging first; automate transfer only if the machine allows it. See Q-50.

Answer: OK + The intranet might act as remote storage that the machine will connect to but the job will manually be launched from the machine, the library seen by the machine should be kept consise to current project only, multiple iterations of a same/different design may exists for a same project

### T-08 — Kafka at the edge (Raspberry Pi)
Kafka clients on Pis are heavy and network exposure of Kafka is risky.

**Proposal:** devices talk HTTP (API key) or MQTT to a `devices` service which bridges to Kafka.

Answer:
Every external device will only talk using an HTTP api, kafka is only reserved for the internal service communication

### T-09 — Local docker compose weight
Kafka + MongoDB (replica set) + immudb + Keycloak + Permify + Valkey + S3 + monitoring stack is heavy for a laptop. MinIO community edition is effectively abandoned for new features.

**Proposal:** compose profiles (`core`, `full`, `monitoring`); S3 locally via Ceph demo container or Garage/SeaweedFS; Kafka in KRaft single-node mode.

Answer: Do not use clusters for local testing, also keycloak should be optional, maybe add a local account connection box when running in dev mod with something like admin/admin user, use garage as s3 runner for local

### T-10 — Technology versions
Versions in `techno.md` will be verified against official releases before pinning. Any non-existent version will be reported and the latest stable used.

Answer: OK

### T-11 — CQRS complexity
Full event sourcing on every service is costly for a small team.

**Proposal:** CQRS without event sourcing: command handlers write MongoDB + outbox, outbox relay publishes to Kafka, read models/projections where useful. Commands and queries in the same binary, separate code paths. Audit service consumes Kafka → immudb.

Answer: 
We do not expect massive traffic, add avent sourcing, maybe a light weight version


### T-12 — MongoDB transactions & read/write split
Outbox pattern requires multi-document transactions → replica set mandatory (also locally). Reads can target secondaries (`readPreference`), with eventual consistency.

**Proposal:** replica set everywhere; queries use `secondaryPreferred` except read-after-write paths.

Answer: OK

### T-13 — ID card OCR quality
New French CNI (2021+) has a TD1 MRZ → reliable. Old CNI (pre-2021) has a different MRZ. Student cards have no MRZ → plain OCR, lower accuracy, layout varies per school.

**Proposal:** Python service: MRZ parsing first, then OCR (PaddleOCR/Tesseract) fallback; result always editable by the user before submission.

Answer: OK, ignore pre-2021 card

### T-14 — Image conversion & upload security
All images served as webp/svg. User-uploaded SVG can embed scripts (XSS).

**Proposal:** server-side conversion to webp (photos, HEIC from phones), SVG sanitised or only allowed for admins/assets, presigned URLs short-lived, EXIF stripped (GPS data), optional antivirus scan (ClamAV) on uploads.

Answer: OK, no antivirus scan

### T-15 — Google Workspace sending limits
Gmail/Workspace SMTP is limited (~2000 messages/day per user, lower for relays).

**Proposal:** dedicated sender account + rate-limited queue; switch to a transactional mail provider if volume grows.

Answer: OK

### T-16 — Search-as-you-type server load
**Proposal:** 250–300 ms debounce, min 2 characters, request cancellation (AbortController), rate limit per user in Valkey.

Answer: OK

### T-17 — File size limit
`codingstyle.md`: files < 600 lines, target < 300. Applies to generated code (protobuf, mocks)?

**Proposal:** generated files excluded.

Answer: OK, config files also excluded

---

## 4. Missing specifications

### M-01 — Treasury module
Mentioned (`features.md`, `frontend.md` "financial demands") but not specified: budgets per pole/site, expense claims (notes de frais), reimbursement requests, approval workflow, accounting export.

Answer: The treasure module should replace the abby solution as such it should handle all of what you have listed and maybe more, the feature list is non limiting

### M-02 — Membership lifecycle
Yearly dues (cotisation), membership expiry, renewal, member status (active, alumni, honorary, staff, bureau).

Answer: There is no cotisation and the rest of the parameters should be easly customized directly in the interface, all the features you listed should be implemented

### M-03 — Customers / contacts
Orders and invoices need a customer entity (company, individual, EPITA department).

Answer: yes, follow standard invoices guideline, also we should be able to store the customer informations to reuse it later, and be able to link a customer (if possible) to a user

### M-04 — Purchasing / suppliers
Projects need new materials and tools: purchase requests, suppliers, orders, receipts linked to inventory and finance?

Answer: yes, and it should also be limited by an approval from authorized persons

### M-05 — Public main page content
What is displayed when not logged in: presentation, poles, public events, contact, news? Who edits it (CMS-like editing)?

Answer: For the moment create a generic bar with what you gave, do not bother to make it easly editable, it will be edited thru code later, except things like the asso information and other things that already exists in the settings

### M-06 — Notifications catalogue
Which events trigger notifications (borrowing overdue, low stock, new event, invoice paid, bank consent expiry, maintenance due ...)? User preferences per channel?

Answer: The list you gave is nice, you should create many notifications source, the user will specify what he wants in the end when he configured it's preferences / webhook

### M-07 — Data migration
Repository is named `intranet2`: is there an existing intranet / spreadsheets / Abby data to import?

Answer: Do not bother about importing old data, all the data will be manually filled "intranet2" is not the official name of this app but it is second iteration you may look at the source code of the old one git@github.com:Atelier-Epita/intra-atelier.git

### M-08 — Non-functional requirements
Expected users, data volume, availability target, backup policy (RPO/RTO), browser support.

Answer: Around 30 daily user but scalable to 500, as the main page does not need authentication this page is vulnerable to scraping and ddos and should be very optimised, the availility target is aroung 90-95% and not involontary dataloss, backup policy will be handled by ceph later you should not store informations in the pods local volume only on s3 or dbs, you should aim for most standard browser (chrome, edge, firefox, brave) and their phone version 

### M-09 — Testing strategy
Coverage target, unit/integration/e2e tooling, security scanners (gosec, govulncheck, trivy, semgrep, OWASP ZAP), load tests.

Answer: Coverage target around 85-90%, add integration test and api backward compatibility checks, the scanners you gave seems good but heavy, they should be ran only when a new version is ready, although you should keep the app optimized especially the queries, we will not perform load test

### M-10 — CI/CD
CI platform, container registry, image signing, release/versioning strategy (semver per service? monorepo tags?).

Answer: CI/CD is out of scope for the moment i will do it my self

### M-11 — Observability conventions
OpenTelemetry for traces/metrics/logs export to Tempo/Prometheus/Loki? Log format (JSON), correlation IDs, alert routing (who receives alerts: mail, Discord?).

Answer: Alerts will be following the standard notification scheme and also be sent to an alert mailing list (configured in env vars)

### M-12 — Secrets management
Kubernetes secrets, Vault, OpenStack Barbican? Key management for ID-document encryption (KMS)?

Answer: You may use openstack barbican as your kms

### M-13 — Bulk operations scope
Bulk edit/delete/create/export for "most types": which formats (CSV, XLSX, ODS, JSON)? Import too? Bulk deletion should be soft-delete with undo?

Answer: Most deletion should be soft delete and hard delete after a certain time (1d ?) but add an option to hard delete (Maybe like "Force delete"), handle CSV format and handle imports, each imports formats must be documented maybe with a little info bubble + docs

---

## 5. Proposed architecture

### 5.1 Services

Each service owns its own MongoDB database, publishes domain events through an outbox to Kafka, and applies CQRS internally.

| #  | Service         | Lang    | Responsibility                                                                                     | Main dependencies                        |
|----|-----------------|---------|----------------------------------------------------------------------------------------------------|------------------------------------------|
| 0  | `gateway`       | Go      | Routing, JWT validation, API key validation, IP restrictions, rate limiting                        | Valkey, `authz`                          |
| 1  | `authz`         | Go      | Roles, permissions, policies, API keys (hashed), Permify facade, login history (Keycloak events)   | Permify, Keycloak, Valkey                |
| 2  | `members`       | Go      | Profiles, Keycloak + Google Workspace provisioning, membership history, trainings/certifications   | Keycloak Admin API, Google Directory API |
| 3  | `projects`      | Go      | Projects, project roles/keys, needs (materials, tools, consumables), product list                  | `authz`, `inventory`                     |
| 4  | `events`        | Go      | Planning, reservations, ICS feeds, Google Calendar push                                            | Google Calendar API                      |
| 5  | `inventory`     | Go      | Tools, consumables, locations, stock, maintenance, issues                                          | `files`, `devices`                       |
| 6  | `borrowing`     | Go      | Borrowing sheets, external persons, encrypted ID data, checkout/return photos                      | `inventory`, `ocr`, `files`              |
| 7  | `ocr`           | Python  | ID / student card extraction (MRZ + OCR), stateless                                                | —                                        |
| 8  | `finance`       | Go      | Quotes, invoices, numbering, Factur-X, bank sync, payment reconciliation, expense claims            | Bank provider, `files`                   |
| 9  | `notifications` | Go      | Mail, Discord, signed webhooks, web push, user preferences                                         | SMTP/Gmail API, Discord                  |
| 10 | `files`         | Go      | Presigned URLs, upload pipeline (webp conversion, EXIF strip, scan)                                | S3                                       |
| 11 | `search`        | Go      | Indexing from Kafka, permission-filtered fuzzy search                                              | Search engine, Permify                   |
| 12 | `audit`         | Go      | Kafka → immudb writer, audit query API                                                             | immudb                                   |
| 13 | `devices`       | Go      | Device registry, Pi agents, label printing, Moonraker, embroidery/Cricut file library              | MQTT (?)                                 |
| —  | `web`           | TS      | React SPA                                                                                          | —                                        |
| —  | `docs`          | —       | Docusaurus (user + developer docs)                                                                 | —                                        |

Shared Go library `pkg/`: auth middleware, Kafka + outbox, pagination, bulk ops/export, OpenTelemetry, errors, i18n keys, config from env.

### A-01 — Service split
Validate, merge or split services above (e.g. merge `borrowing` into `inventory`? split `bank-sync` out of `finance`?).

**Proposal:** keep `borrowing` separate to isolate ID-document PII.

Answer: Split bank-sync from finance and keep borrowing seperate to isolate id-docment

### A-02 — Gateway implementation
Custom Go gateway vs off-the-shelf (Envoy/Traefik/APISIX) + Go ext-authz service.

**Proposal:** Traefik or Envoy for routing + Go ext-authz in `authz` for JWT/API keys/IP rules.

Answer: Keep the gateway

### A-03 — Inter-service communication
Async only (Kafka) or also sync calls?

**Proposal:** Kafka for events; gRPC for internal sync queries (e.g. permission checks, inventory lookup); REST/JSON only for public API.

Answer: OK

### A-04 — Resource identifier scheme (ARN-like)
Needed to restrict permissions to resources.

**Proposal:** `atl:<service>:<site>:<type>/<id>`, wildcards allowed: `atl:inventory:paris:tool/*`, `atl:projects:*:project/<id>/*`.

Answer: OK

### A-05 — Repository layout
**Proposal:** monorepo

```
services/<name>/      one Go module per service (or Go workspace)
pkg/                  shared Go libs
web/                  React frontend
docs/                 Docusaurus + specs
deploy/compose/       local docker compose
deploy/k8s/           Helm charts / Kustomize
tools/                scripts (Python allowed)
```

Answer: OK but docs will be moved outside at some point, same for tools, no deploy just put a docker compose at the project root

### A-06 — API style & versioning
**Proposal:** REST/JSON, OpenAPI 3.1 spec per service (generated docs in Docusaurus), URL versioning `/v1/`, cursor-based pagination.

Answer: OK

### A-07 — Kafka topic & event conventions
**Proposal:** topics `<service>.<aggregate>.v1`, CloudEvents envelope, schemas in protobuf or JSON Schema (choose), keyed by aggregate ID.

Answer: OK

### A-08 — Multi-site model
See Q-01. Impacts every collection (`site_id` field) and every permission.

Answer: Yes site_id will impact nearly everything including banking access, the association administratives can still see everything but depending on the site, they may have "some" financial liberty and as such their own accounts (administratives still needs to see them)

---

## 6. Questions per domain

### Organisation & scope

#### Q-01 — Paris / Strasbourg
One deployment with a `site` dimension on every resource, or two independent instances? Are finances, inventory, members and events shared or separate?

Answer: Only one deployment for any number of site, this should be able to be limited using ARN

#### Q-02 — Poles as permission scope
Are poles a permission scope (e.g. "Textile manager" manages Textile inventory) or only labels?

Answer: They are only labels

#### Q-03 — Volumes
Approximate numbers: members, active users per day, tools/items, consumables, events per month, borrowings per month, invoices per year.

Answer:
members 50-2k+
active_daily 50-500 / day
tools/items 100k+
consumables 150k+
events per month 20-100
borrowing per month 200
invoices per year 200

#### Q-04 — MVP & priority
Which modules first?

**Proposal:** 1) authz + members + gateway + audit, 2) inventory + borrowing, 3) events, 4) projects, 5) finance, 6) devices, 7) search + notifications enrichment.

Answer: OK

#### Q-05 — Domains
`atelier-maker.fr` and `lemaker.fr`: same site, redirect, or one per campus? Hostnames for Keycloak (`auth.`?), docs (`docs.`?), app vs public page?

Answer: keycloak settings will be given as env var, both url will give the same website
keycloak will probably follow auth.atelier-maker.fr same for docs

### Identity & permissions

#### Q-10 — Google Workspace accounts
Does every member get a Workspace account or only staff/bureau? Login flow: Keycloak brokers Google login, or Google uses Keycloak as SAML IdP, or independent?

Answer: every member get's a workspace account, Keycloak will only use google as it's logging method for security, it is just an extra internal layer

#### Q-11 — Explicit deny
Is an explicit "deny" needed in policies (IAM-style), or allow-only is enough?

Answer: allow only is enough, deny by default

#### Q-12 — API keys
Expiry required? Max lifetime? Rotation? Owner: user, project, or service account? Scopes = subset of owner's permissions?

**Proposal:** keys always bound to an owner (user or project), effective permissions = key scopes ∩ owner permissions, optional expiry, IP/CIDR allow-list, last-used tracking.

Answer: OK

#### Q-13 — Audit of reads
"Every action is logged": include reads (GET), or only writes and sensitive reads (ID documents, finance)?

**Proposal:** all writes + sensitive reads + all API key calls.

Answer: OK

#### Q-14 — MFA
Mandatory MFA for admins / treasurers? Passkeys (WebAuthn)?

Answer: MFA handled by keycloak by default, extra passkey validation maybe required for admin/treasures to access sensible info

#### Q-15 — Default roles
Initial roles to seed (e.g. bureau, treasurer, pole manager, member, guest)? Who can create new roles?

Answer: Every data should be seeded in french
Bureau, Tresorier, Coordinateur, Lab Manager, Membre, Invite

#### Q-16 — Account deletion
On member departure: disable account, delete Workspace account, keep history? On GDPR erasure: anonymise to "Former member #xxx"?

Answer: Member departure should be a soft delete for 15d then hard delete, and a workspace account disable, deletion will be manual, keep user audit log but do a crypto shed (once hard delete) with deletion of identified data to conserve space,
somethings maybe contains the user but are not directly tied to it and thus should not be delete (borrows from user), project of user with other members, ...

### Members & trainings

#### Q-20 — Trainings (formations)
Who can validate a training? Do trainings expire? Is a training required to borrow/use specific tools (hard block or warning)?

Answer: Training validation should be a permission that can be granted to anyone with a role, The rest must be settings for the training

#### Q-21 — Member history
What should "user history inside the association" contain: roles over time, poles, mandates (bureau positions), participation in projects/events?

Answer: everything you listed but more important association membership term (renewed every year automatically) 

### Borrowing & privacy

#### Q-25 — ID data retention
Retention after return? Keep photo or only extracted fields?

Answer: Delete CNI photo 1d after complete return (partial return may be possible), and archieve the extracted fields (Name / Date of birth)

#### Q-26 — Accepted documents
French CNI (new and old), passport, residence permit, EPITA student card, other schools' cards, foreign IDs?

Answer: French CNI new, EPITA Student card, other documents will be accepted as photo but automatic OCR extraction will be unavailable

#### Q-27 — OCR hosting
Self-hosted only (recommended)?

Answer: Use only self hosted light weight models, the hardware is old

#### Q-28 — Borrowing process
Deposit (caution)? Signature drawn on screen? Due date + reminders + escalation? Approval by a member before checkout? Photos at checkout **and** return?

Answer: No caution, signature on screen, Due date will be given at the borrowing and reminders will automatically be created if the user has a contact info that allows it, Approval is needed by a member before checkout, if the borrower is a member it may approve it self, the photos will be at checkout and return

#### Q-29 — Borrowers
Who can borrow: members, EPITA students, staff, external people? Members re-use their profile (no ID needed)?

Answer: yes everything you said, no id needed for members

### Events

#### Q-30 — Public events
Visible without login on the main page?

Answer:
Yes the event list is public, some event maybe categorised as private and thus need authentication and permissions to see

#### Q-31 — Reservation rules
Approval required? Conflict detection on rooms/machines? Booking of machines (e.g. laser cutter slots) in addition to the makerspace?

Answer:
No approval required, you could create multiple different events in the same period of time, like a meeting and some one book a machine at the same time

#### Q-32 — Google Calendar target
One shared association calendar, one per site, one per pole, or per user?

Answer: A basic global calendar is availible and then a per user maybe obtained after login to see restricted events

#### Q-33 — Event features
Registrations/attendance, capacity limits, recurring events, external guests?

Answer: No attendance, no capacity limits, recurring events may be created and no direct invitations, yo may add an option to indicate the external guest may be able to access the event

### Inventory

#### Q-35 — Labels
Label maker model? Labels with QR code, barcode, NFC? What does scanning do (open item page, quick borrow/return)?

Answer: For the moment do a mock model, with a qr code and human readable text, scanning depends on the context, scanning should be done when an action is on going, you should also be able to identify which item has been barrowed from the checkout images and which item returns, by reading the qr code, this is only an automation and should be able to be enter  manually as always

#### Q-36 — Locations
Hierarchy: site → room → furniture → shelf → bin? Free-form or predefined?

Answer: this hierarchy is okay but for exemple items may not be inside a bin, keep it customisable behind that

#### Q-37 — Consumables
Stock thresholds & low-stock alerts? Unit tracking (meters of thread, grams of filament, sheets)? Cost per unit for project costing?

Answer: You may create a low-stock alert system but disable it by default, unit traking should automatically calculted by the invoice

#### Q-38 — Maintenance
Scheduled maintenance (periodic) or only issue-based? Who handles issues?

Answer: Maintenance may be programed by any members, it should handle both issue based and periodic with every member being able to handle issues

### Projects

#### Q-40 — Project features
Tasks / kanban? Time tracking? Cost tracking (material usage → cost)? Deadlines? Files/attachments?

Answer: No deadline / time tracking, add cost tracking and file storage

#### Q-41 — Customers on projects
Do projects have customers? Need a light contacts/CRM module (see M-03)?

Answer: Customer is not mendatory for project see other answers for link with the treasury module

#### Q-42 — Project creation
Who can create projects? Project lifecycle states (draft, quoted, in progress, delivered, invoiced, closed)?

Answer: Every one can create it's own project, the lifecycle you listed is ok

### Finance

#### Q-45 — Bank
Which bank(s)? Determines the aggregator (see T-01).

Answer: LCL, Wise

#### Q-46 — VAT status
Is the association subject to VAT? Who is invoiced (companies, individuals, EPITA)?

Answer: We are not VAT exempt, EPITA is a company, any one of those may be invoiced

#### Q-47 — Abby features used
Invoicing, quotes, accounting, bank sync, dues, URSSAF, reporting? Accounting export (FEC) needed? Who is the accountant (if any)?

Answer: No employees only benevoles you may remove RH feature like those, you may remove reporting, accounting export should follow standard pattern, the account will be determined by permissions

#### Q-48 — Expense claims
Approval workflow steps (requester → pole manager → treasurer)? Receipt photo required?

Answer: Requester -> treasurer, receipt photo is optional

#### Q-49 — Membership dues
Tracked here? HelloAsso (or other) integration?

Answer: No membership dues

#### Q-50 — Payments
Payment methods accepted (transfer, card, cash, HelloAsso, Stripe, SumUp)? Online payment link on invoices?

Answer: No payment integration directly inside the app, most comes from transfers and some for sumup

### Machines

#### Q-55 — Embroidery machine
File transfer method and format? Goal: job tracking, design library, thread consumption, queue?

Answer: Add it as a TODO Later, for now do only theoretical work

#### Q-56 — Mainsail / Moonraker
What to sync: printer status, print history, filament consumption, who printed what? Mainsail stays as is?

Answer: yes what you listed, mainsail does not have a notion of user tho

#### Q-57 — Raspberry Pis
Intended uses: door access, sensors, kiosks, machine usage counters, badge readers?

Answer: No specific goal yet

#### Q-58 — Machine usage control
Should machine usage require a reservation and/or a valid training (e.g. badge-gated power)?

Answer: No software limitation on machine the user is responsible for it's own safety this is just an indication

### Notifications

#### Q-60 — Search engine
OK to add Meilisearch (or OpenSearch) to the stack?

Answer: Do opensearch

#### Q-61 — Discord
Webhooks only (channel messages) or a bot (DMs to members, slash commands)? Link Discord account to members?

Answer: Webhook only

#### Q-62 — Web push
Web push notifications via service worker (VAPID)? In-app notification center as fallback?

Answer: Keep it simple, in app notification with webhook called from the website

### Frontend

#### Q-65 — React stack
**Proposal:** Vite, TanStack Router + TanStack Query, i18next, headless/minimal component library (or custom), CSS modules or vanilla-extract, no heavy UI kit.

Answer: OK you have liberty over the frontend stack except for what is already given

#### Q-66 — SPA vs SSR
Public main page needs SEO? SPA only, or static/SSR public pages?

**Proposal:** SPA for the intranet, statically generated public pages.

Answer: SSR for public pages as long as it's fast, we may use multiple pages for the private pages

#### Q-67 — Mobile
Responsive only, or PWA (installable, camera access for borrowing photos, offline)?

Answer: Be able to intergrate with the camera for borrwing

#### Q-68 — Theme
Light/dark mode? Default theme derived from visual identity (dark blue #222838 background + yellow #fab60a)?

Answer: Light is the default but add an option for dark mode and be compatible with extensions like dark reader

### Tooling & process

#### Q-70 — CI & registry
GitHub / GitLab / other? Container registry? Image signing (cosign)?

Answer: Outside of scope, do not push images for the moment

#### Q-71 — Pre-commit tooling
**Proposal:** lefthook (Go binary, fast) running golangci-lint, eslint/biome, ruff, commitlint; signed commits enforced via CI check.

Answer: OK

#### Q-72 — Go module layout
One Go module per service, or single module with Go workspace?

**Proposal:** Go workspace with one module per service + `pkg/`.

Answer: OK

#### Q-73 — Additional documents
Which spec documents are coming next (so the review can be completed)?

Answer: None

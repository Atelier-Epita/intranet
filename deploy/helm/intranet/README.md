# Helm chart

Deploys the 19 Go services, `vision`, `web`, a self-managed Permify and Documenso (electronic signature). MongoDB, Kafka, Valkey, PostgreSQL
(Permify and Documenso databases), immudb, S3, SMTP, OpenSearch and Keycloak are external: describe them under `connections` in
`values.yaml`; credentials come from existing Secrets, the chart never creates one.

```sh
helm install intranet deploy/helm/intranet -n intranet -f my-values.yaml
```

## Model

- `services.<name>` is one workload, merged over `defaults` (maps merge, lists and scalars replace; set
  `enabled: false` to skip one). Add your own entries the same way.
- `uses` selects the connection groups injected as env vars (`mongodb`, `kafka`, `principalPublicKey`, ...),
  `urls` the `<NAME>_URL` of other services, `env` / `secretEnv` / `extraEnv` / `envFrom` anything else.
  `env` values are templated (`tpl`) and override generated variables.
- `kind: Deployment | StatefulSet` per service (or in `defaults`).
- `hosts.web` / `hosts.api` drive CORS origins, OIDC callback, routes and certificates; `hosts.mcp` serves the
  MCP server (`https://<mcp>/mcp`, also the gateway `OAUTH_AUDIENCES`). The MCP pods forward the client IP:
  add the pod CIDR to `services.gateway.env.TRUSTED_PROXIES` (and the public proxy CIDRs to
  `services.mcp.env.TRUSTED_PROXIES`) so API key IP allow-lists keep working. Configure the Keycloak realm as
  described in the [mcp service docs](../../../docs/site/docs/dev/services/mcp.md#keycloak-realm).
  Set the realm's SSO Session Idle / Max to at least the gateway session lifetimes (`2h` / `12h`, see the
  [gateway docs](../../../docs/site/docs/dev/services/gateway.md)).
- Secrets of the application itself are under `secrets`: `principal`, `kek`, `apikeyPepper` and `alertWebhook`
  (Secret `<fullname>-alerts`, key `token`: bearer token Alertmanager sends to the notifications webhook, which
  does not start in production without it).
- MongoDB URI: built from `hosts`, `replicaSet`, `authSource`, `options` and the credentials Secret
  (the password must be URL-safe); `connections.mongodb.uriSecret` takes a complete URI instead. Per-service
  database and user: `services.<name>.mongo`.

## Optional integrations (all off by default)

| Feature | Values |
| --- | --- |
| HPA (on for gateway, authz, files, web) | `<svc>.hpa` |
| PodDisruptionBudget (on, maxUnavailable 1) | `<svc>.pdb` |
| Gateway API HTTPRoutes | `httpRoutes`, `gateway.parentRefs` |
| ListenerSet (self-served listeners, Gateway API >= 1.5) | `listenerSet` |
| cert-manager Certificates | `certManager`, `certificates` |
| Prometheus operator ServiceMonitors / alerts | `monitoring.serviceMonitor`, `monitoring.prometheusRule` |
| Cilium network policies | `networkPolicy.cilium` |

With `listenerSet.enabled`, routes attach to the ListenerSet and each listener serves the Secret of its
Certificate (same namespace). Cilium egress to external dependencies is derived from `connections`
(`toFQDNs` / `toCIDR`); use `connections.<name>.egress.rules` for in-cluster targets, which FQDN rules
cannot match.

## Electronic signature (Documenso)

`services.documenso` runs the unmodified `documenso/documenso` image on `hosts.sign` (`httpRoutes.sign`,
`certificates.sign`, listener `sign`), two replicas. Only `signatures` calls it; it calls back `signatures`
for webhooks (allowed through `NEXT_PRIVATE_WEBHOOK_SSRF_BYPASS_HOSTS`, set by the chart). It uses:

| Dependency | Values |
| --- | --- |
| PostgreSQL: same cluster as Permify, own database and user | `connections.postgres.documenso` (Secret `<fullname>-documenso-postgres` or `uriSecret`) |
| S3 bucket `documenso`, `connections.s3` credentials | `services.documenso.env.NEXT_PRIVATE_UPLOAD_BUCKET` |
| Valkey: BullMQ job queues, keys prefixed `documenso` | `connections.valkey` (needs `maxmemory-policy noeviction`) |
| SMTP: signing notifications and account e-mails | `connections.smtp` (Secret `<fullname>-smtp`), sender in `services.documenso.env` |
| SSO: Keycloak client `documenso` on the `connections.oidc` issuer | `NEXT_PRIVATE_OIDC_*` in `services.documenso.env`, secret `oidc-client-secret` |

Before the first install:

1. Create the `documenso` database and user on the Postgres cluster, and the `documenso` bucket.
2. In Keycloak, create a confidential OIDC client `documenso` (standard flow, redirect URI
   `https://<sign>/api/auth/callback/oidc`, web origin `https://<sign>`).
3. Create the Secret `<fullname>-documenso` (keys in `secrets.documenso`):
   - `nextauth-secret`, `encryption-key`, `encryption-secondary-key`: `openssl rand -hex 32` each;
     never change the encryption keys afterwards.
   - `signing-certificate`: base64 of the `.p12` certificate used to seal documents, and
     `signing-passphrase`. A self-signed one works (`openssl req -x509 …` then `openssl pkcs12 -export`);
     a certificate from a trusted CA makes PDF readers show the signature as valid.
   - `oidc-client-secret`: the Keycloak client secret.
   - `api-token` and `webhook-secret`: placeholders for now (step 5).

After the install:

4. Log in on `https://<sign>` with Keycloak (accounts are created on first login; e-mail/password is off).
   Once the accounts managing signatures exist, set `NEXT_PUBLIC_DISABLE_OIDC_SIGNUP: "true"`.
5. In Documenso, team settings: create an **API token** without expiry, and a **webhook** to
   `http://<fullname>-signatures:<port>/hooks/documenso` with the events `DOCUMENT_SIGNED`,
   `DOCUMENT_COMPLETED`, `DOCUMENT_REJECTED`, `DOCUMENT_CANCELLED` and a random secret (≥ 24 characters).
   Store both in `api-token` and `webhook-secret`, then restart `signatures`.

Signers never need an account. Documents are deleted from Documenso once archived in S3
(`SIGNATURES_DELETE_AFTER_ARCHIVE`); the Documenso database only holds documents being signed and accounts.

## Discord

`services.discord` runs the Discord bot (role synchronisation, public events pushed to Discord, see
`docs/specs/discord.md`). One Discord application per deployment; without a bot token the service runs disabled
(`GET /v1/discord/config` reports `enabled: false`, other routes answer 503). Egress to `discord.com` and the
gateway websocket (`*.discord.gg`, port 443) comes from `connections.discord` (Cilium `toFQDNs`).

1. In the [Discord developer portal](https://discord.com/developers/applications), create an application.
   Its **Application ID** goes to the Secret key `application-id`.
2. *Bot*: reset and copy the token (`bot-token`), enable the privileged intent **SERVER MEMBERS INTENT**
   (needed to apply roles when members join). *Public Bot* may be turned off: guilds the bot joins stay
   pending until authorized from the intranet anyway.
3. *OAuth2*: copy the client secret (`client-secret`) and add the redirect URL
   `https://<web>/app/profile/discord/callback` (account linking, `services.discord.env.DISCORD_REDIRECT_URL`).
4. Create the Secret `<fullname>-discord` with `application-id`, `client-secret` and `bot-token`
   (keys in `secrets.discord`), then restart `discord`.
5. Invite the bot from the intranet admin tab *Discord* ("Add to Discord"), then authorize the server there
   (step-up). Place the bot's role above the Discord roles it should manage.

## E-invoicing

`finance` sends and receives invoices through an approved platform (plateforme agréée) with the AFNOR XP Z12-013
API. The URLs of [Super PDP](https://www.superpdp.tech/documentation/) are the default of `connections.einvoicing`;
its egress is the hosts of `fqdns`.

1. On the platform, register the company, set its VAT regime and create an OAuth client. With Super PDP the client
   decides between sandbox and production: start with a sandbox one.
2. Create the Secret `<fullname>-einvoicing` with `client-id` and `client-secret` (keys in `secrets.einvoicing`),
   then restart `finance`. Without the Secret nothing is exchanged.

## Not covered

Generated Secrets, `values.schema.json`, Google service-account files (use `volumes` / `volumeMounts`).

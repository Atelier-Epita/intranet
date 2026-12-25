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
  MCP server (`https://<mcp>/mcp`, also the gateway `OAUTH_AUDIENCES`). Configure the Keycloak realm as
  described in the [mcp service docs](../../../docs/site/docs/dev/services/mcp.md#keycloak-realm).
  Set the realm's SSO Session Idle / Max to at least the gateway session lifetimes (`2h` / `12h`, see the
  [gateway docs](../../../docs/site/docs/dev/services/gateway.md)).
- Secrets of the application itself are under `secrets`: `principal`, `kek`, `apikeyPepper` and `alertWebhook`
  (Secret `<fullname>-alerts`, key `token`: bearer token Alertmanager sends to the notifications webhook, which
  does not start in production without it).
- MongoDB URI: built from `hosts`, `replicaSet`, `authSource`, `options` and the credentials Secret
  (the password must be URL-safe); `connections.mongodb.uriSecret` takes a complete URI instead. Per-service
  database and user: `services.<name>.mongo`.

## Security

The defaults are the safe ones. Rendering fails, listing every problem, when a value makes a connection
unauthenticated or readable; the opt-outs are explicit.

| Protection | Values | Opt-out |
| --- | --- | --- |
| Kafka over TLS with SASL SCRAM-SHA-512 | `connections.kafka.tls`, `.credentials` (Secret `<fullname>-kafka`) | `app.allowInsecureInternal` |
| Valkey (sessions) over TLS with a password | `connections.valkey.tls`, `.credentials` (Secret `<fullname>-valkey`, key `password`) | same |
| Permify over TLS with a preshared key | `connections.permify.tls`, `.apiKey` (Secret `<fullname>-permify`, key `api-key`) | same |
| Documenso with its own S3 key and Valkey user | `connections.s3.documenso`, `connections.valkey.documenso` | same |
| Network policies, deny by default | `networkPolicy.cilium` | `networkPolicy.kubernetes` or `.allowNone` |
| Client addresses from known proxies only | `trustedProxies.public`, `.pods` | `trustedProxies.none` |
| Real bank providers | `services.bank-sync.env.BANK_PROVIDERS` | none in production |

- **Principal keys**: each service signs its internal calls with its own key, so a stolen one only proves the
  identity of that service. `tools/principal-keys.sh <dir>` creates the content of the Secret `<fullname>-principal`:
  `signing-key` and `public-key` (gateway), `<service>-signing-key`, and `service-keys` with every public key.
  A service refuses to start when its key does not match its entry in `service-keys`.
- **Private authorities**: `connections.<name>.tls.ca` (`secret` or `configMap`, key `ca.crt`), and `app.internalCA` for
  the HTTPS calls to S3, OpenSearch and Keycloak. For client certificates or another server name, set
  `<NAME>_CLIENT_CERT_FILE`, `<NAME>_CLIENT_KEY_FILE` and `<NAME>_TLS_SERVER_NAME` (`KAFKA`, `VALKEY`, `PERMIFY`,
  `IMMUDB`) in the `env` of the services, with `volumes` and `volumeMounts`.
- **Permify certificate**: Secret `<fullname>-permify-tls` (`tls.crt`, `tls.key`) valid for the name
  `<fullname>-permify`, for example a cert-manager Certificate of an internal issuer in `extraObjects`.
- **Kafka ACLs**: with one user per service (`services.<name>.kafka.credentials`), only `authz` and `members` can be
  allowed to write the events that suspend accounts.
- **HTTP between services** is not encrypted by the application: turn on the transparent encryption of the CNI
  (Cilium WireGuard). On such a network, `app.allowInsecureInternal: true` is acceptable for the rest.
- **`trustedProxies`**: `public` is the source of the public Gateway as seen by the pods, `pods` the pod network (web
  and mcp call the gateway for their visitors). Without them, everybody shares the rate limits of one address and
  audit records hold the address of the proxy.
- **immudb**: start the server with `--signingKey` and set `connections.immudb.serverPublicKey.key`. `audit` refuses to
  start on another immudb than the one it verified: after an intended rebuild, delete the document of the
  `immudb_state` collection in the `audit` database.
- **Retention** of IP addresses, one year by default: `LOGIN_HISTORY_RETENTION` (authz) and `AUDIT_IP_RETENTION` (audit).

### Upgrading from a chart without these checks

1. Create the Secrets above. `<fullname>-principal` needs new keys, except `signing-key` and `public-key`. Prefer one
   Kafka user per service, with ACLs.
2. Create the Documenso S3 key and Valkey user (below), then close the access of the shared ones.
3. Set `trustedProxies`, and the ports and TLS settings of Kafka, Valkey and Permify, or `app.allowInsecureInternal`.
4. Without Cilium, set `networkPolicy.cilium.enabled: false` and `networkPolicy.kubernetes.enabled: true`.
5. `audit` now uses MongoDB (database `audit`): allow its user.
6. `authz`, `bank-sync`, `borrowing`, `devices`, `finance`, `members` and `notifications` now write sealed values in a new
   format (`v2:`) that their previous version cannot read. During the rolling update, old replicas may answer with errors
   for the data already written by new ones. Once the new version has written, **a rollback is not safe without restoring
   their databases**: back them up first.
   Update `finance` before `bank-sync`: an older `finance` stores the new bank transactions without their texts. Set
   `services.bank-sync.replicas: 0` until the rollout of `finance` ends.
7. **Back up the databases and S3 before the first start of the new `borrowing`**, which permanently removes the contacts
   of borrowers from the stored events, deletes the signed copies of loans returned more than 5 years ago
   (`BORROWING_SIGNED_RETENTION_YEARS`), and cancels the sheets
   untouched for 14 days as draft, awaiting signature or pending approval (`BORROWING_DRAFT_RETENTION`, default `336h`).
8. Deploy all the services together: old versions refuse the tokens of new ones, and the reverse. Expect errors between
   services until the rollout ends.
9. Delete the sessions of the gateway in Valkey once the rollout ends (everybody logs in again): old ones may keep a
   step-up granted by the identity provider for up to 12 h.
10. Create the realm role `intranet-superadmin` in Keycloak (a client role with `KEYCLOAK_ROLE_CLIENT`) and give it to one
    or two people. They alone can manage every role: the others, `Bureau` included, only manage roles whose permissions
    they all hold.

To rotate the KEK, make the new key the active one and keep the previous ones for decryption only:
`secrets.kek.decryptKey` (Secret key with base64 keys, comma separated) or, with Barbican,
`secrets.kek.barbicanDecryptSecretIds`.

### Network policies

With Cilium, egress is derived from `connections`: `toCIDR` for addresses, the namespace of the Service for
`*.<namespace>.svc...` hosts (the Service must use the port of its pods), `toFQDNs` for the others.
`connections.<name>.egress.rules` replaces them. `notifications` (webhooks, SMTP on 465 and 587), `devices` (printers
on 80, 443 and 7125) and `bank-sync` (Wise, Enable Banking) have their own rules in `services.<name>.networkPolicy.egress`;
add yours there for an SMTP relay inside the cluster, printers on another port or a KEK in Barbican.

Clusters without Cilium refuse the `CiliumNetworkPolicy` kind. `networkPolicy.kubernetes` renders standard
NetworkPolicies instead, for incoming traffic only: set the peers of the public Gateway in `.gateway`, and check that the
CNI enforces them. In both cases, protect Valkey, Kafka and the databases with policies of their own.

## Optional integrations (all off by default)

| Feature | Values |
| --- | --- |
| HPA (on for gateway, authz, files, web) | `<svc>.hpa` |
| PodDisruptionBudget (on, maxUnavailable 1) | `<svc>.pdb` |
| Gateway API HTTPRoutes | `httpRoutes`, `gateway.parentRefs` |
| ListenerSet (self-served listeners, Gateway API >= 1.5) | `listenerSet` |
| cert-manager Certificates | `certManager`, `certificates` |
| Prometheus operator ServiceMonitors / alerts | `monitoring.serviceMonitor`, `monitoring.prometheusRule` |

With `listenerSet.enabled`, routes attach to the ListenerSet and each listener serves the Secret of its
Certificate (same namespace).

## Electronic signature (Documenso)

`services.documenso` runs the unmodified `documenso/documenso` image on `hosts.sign` (`httpRoutes.sign`,
`certificates.sign`, listener `sign`), two replicas. Only `signatures` calls it; it calls back `signatures`
for webhooks (allowed through `NEXT_PRIVATE_WEBHOOK_SSRF_BYPASS_HOSTS`, set by the chart). It uses:

| Dependency | Values |
| --- | --- |
| PostgreSQL: same cluster as Permify, own database and user | `connections.postgres.documenso` (Secret `<fullname>-documenso-postgres` or `uriSecret`) |
| S3 bucket `documenso`, with a key that opens no other bucket | `connections.s3.documenso` (Secret `<fullname>-documenso-s3`), `services.documenso.env.NEXT_PRIVATE_UPLOAD_BUCKET` |
| Valkey: BullMQ job queues, keys prefixed `documenso`, with its own user | `connections.valkey.documenso` (Secret `<fullname>-documenso-valkey`; needs `maxmemory-policy noeviction`) |
| SMTP: signing notifications and account e-mails | `connections.smtp` (Secret `<fullname>-smtp`), sender in `services.documenso.env` |
| SSO: Keycloak client `documenso` on the `connections.oidc` issuer | `NEXT_PRIVATE_OIDC_*` in `services.documenso.env`, secret `oidc-client-secret` |

Before the first install:

1. Create the `documenso` database and user on the Postgres cluster, the `documenso` bucket with its own key, and
   the Valkey user, which must not read the sessions of the gateway:
   `ACL SETUSER documenso on ><password> ~documenso:* &documenso:* +@all -@admin -@dangerous +info`
   (or give Documenso its own Valkey: `connections.valkey.documenso.host`).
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

4. Accounts cannot be created by default, since any Keycloak account could. Set
   `services.documenso.env.NEXT_PUBLIC_DISABLE_OIDC_SIGNUP: "false"`, let the people managing signatures log in once on
   `https://<sign>`, then remove the setting. E-mail/password is off.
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

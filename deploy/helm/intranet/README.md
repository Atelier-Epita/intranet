# Helm chart

Deploys the 15 Go services, `vision`, `web` and a self-managed Permify. MongoDB, Kafka, Valkey, PostgreSQL
(Permify), immudb, S3, OpenSearch and Keycloak are external: describe them under `connections` in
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

## Not covered

Generated Secrets, `values.schema.json`, Google service-account files (use `volumes` / `volumeMounts`).

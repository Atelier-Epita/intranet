{{/*
Environment of a service. Each "intranet.env.<group>" helper returns a JSON list of env entries for a
connection group listed in the service's "uses". Context: (dict "root" $ "name" <svc> "cfg" <config>).
*/}}

{{- define "intranet.secretEntry" -}}
{{- if .ref.key -}}
{{- $ref := dict "name" (include "intranet.secretName" (dict "root" .root "secret" .ref.secret "suffix" .suffix)) "key" .ref.key -}}
{{- if .ref.optional -}}{{- $_ := set $ref "optional" true -}}{{- end -}}
{{- list (dict "name" .env "valueFrom" (dict "secretKeyRef" $ref)) | toJson -}}
{{- else -}}
[]
{{- end -}}
{{- end -}}

{{- define "intranet.hostPorts" -}}
{{- $l := list -}}
{{- range . -}}{{- $l = append $l (printf "%s:%d" .host (int .port)) -}}{{- end -}}
{{- join "," $l -}}
{{- end -}}

{{- define "intranet.env.kafka" -}}
{{- $k := .root.Values.connections.kafka -}}
{{- $cred := mergeOverwrite (deepCopy $k.credentials) ((.cfg.kafka | default dict).credentials | default dict) -}}
{{- $out := list (dict "name" "KAFKA_BROKERS" "value" (include "intranet.hostPorts" $k.brokers)) -}}
{{- $out = concat $out (include "intranet.env.tls" (dict "conn" "kafka" "tls" $k.tls) | fromJsonArray) -}}
{{- if and $cred.usernameKey $cred.passwordKey -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "KAFKA_SASL_USERNAME" "ref" (dict "secret" $cred.secret "key" $cred.usernameKey) "suffix" "kafka") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "KAFKA_SASL_PASSWORD" "ref" (dict "secret" $cred.secret "key" $cred.passwordKey) "suffix" "kafka") | fromJsonArray) -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

{{/* <CONN>_TLS and <CONN>_CA_FILE of a connection; the CA is mounted by "intranet.secretFiles". */}}
{{- define "intranet.env.tls" -}}
{{- $out := list -}}
{{- if .tls.enabled -}}
{{- $out = append $out (dict "name" (printf "%s_TLS" (upper .conn)) "value" "true") -}}
{{- if or .tls.ca.secret .tls.ca.configMap -}}
{{- $out = append $out (dict "name" (printf "%s_CA_FILE" (upper .conn)) "value" (printf "/etc/atelier/ca/%s/%s" .conn .tls.ca.key)) -}}
{{- end -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

{{- define "intranet.env.mongodb" -}}
{{- $m := .root.Values.connections.mongodb -}}
{{- $own := .cfg.mongo | default dict -}}
{{- $cred := mergeOverwrite (deepCopy $m.credentials) ($own.credentials | default dict) -}}
{{- $out := list -}}
{{- if $m.uriSecret.name -}}
{{- $out = append $out (dict "name" "MONGO_URI" "valueFrom" (dict "secretKeyRef" (dict "name" $m.uriSecret.name "key" $m.uriSecret.key))) -}}
{{- else -}}
{{- $params := list -}}
{{- with $m.replicaSet -}}{{- $params = append $params (printf "replicaSet=%s" .) -}}{{- end -}}
{{- with $m.authSource -}}{{- $params = append $params (printf "authSource=%s" .) -}}{{- end -}}
{{- if $m.tls -}}{{- $params = append $params "tls=true" -}}{{- end -}}
{{- range $k, $v := $m.options -}}{{- $params = append $params (printf "%s=%v" $k $v) -}}{{- end -}}
{{- $userinfo := "" -}}
{{- if $cred.usernameKey -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "MONGO_USERNAME" "ref" (dict "secret" $cred.secret "key" $cred.usernameKey) "suffix" "mongodb") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "MONGO_PASSWORD" "ref" (dict "secret" $cred.secret "key" $cred.passwordKey) "suffix" "mongodb") | fromJsonArray) -}}
{{- $userinfo = "$(MONGO_USERNAME):$(MONGO_PASSWORD)@" -}}
{{- end -}}
{{- $query := ternary (printf "/?%s" (join "&" $params)) "/" (gt (len $params) 0) -}}
{{- $out = append $out (dict "name" "MONGO_URI" "value" (printf "mongodb://%s%s%s" $userinfo (include "intranet.hostPorts" $m.hosts) $query)) -}}
{{- end -}}
{{- $out = append $out (dict "name" "MONGO_DATABASE" "value" (default .name $own.database)) -}}
{{- toJson $out -}}
{{- end -}}

{{- define "intranet.env.valkey" -}}
{{- $v := .root.Values.connections.valkey -}}
{{- $out := list (dict "name" "VALKEY_ADDR" "value" (printf "%s:%d" $v.host (int $v.port))) -}}
{{- $out = concat $out (include "intranet.env.tls" (dict "conn" "valkey" "tls" $v.tls) | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "VALKEY_PASSWORD" "ref" $v.credentials "suffix" "valkey") | fromJsonArray) -}}
{{- toJson $out -}}
{{- end -}}

{{- define "intranet.env.immudb" -}}
{{- $i := .root.Values.connections.immudb -}}
{{- $out := list (dict "name" "IMMUDB_ADDRESS" "value" $i.host) (dict "name" "IMMUDB_PORT" "value" (printf "%d" (int $i.port))) (dict "name" "IMMUDB_DATABASE" "value" $i.database) -}}
{{- $out = concat $out (include "intranet.env.tls" (dict "conn" "immudb" "tls" $i.tls) | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "IMMUDB_SERVER_PUBLIC_KEY" "ref" $i.serverPublicKey "suffix" "immudb") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "IMMUDB_USER" "ref" (dict "secret" $i.credentials.secret "key" $i.credentials.usernameKey) "suffix" "immudb") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "IMMUDB_PASSWORD" "ref" (dict "secret" $i.credentials.secret "key" $i.credentials.passwordKey) "suffix" "immudb") | fromJsonArray) -}}
{{- toJson $out -}}
{{- end -}}

{{- define "intranet.env.s3" -}}
{{- $s := .root.Values.connections.s3 -}}
{{- $out := list (dict "name" "S3_ENDPOINT" "value" $s.endpoint) (dict "name" "S3_REGION" "value" $s.region) -}}
{{- if $s.publicEndpoint -}}{{- $out = append $out (dict "name" "S3_PUBLIC_ENDPOINT" "value" $s.publicEndpoint) -}}{{- end -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "S3_ACCESS_KEY" "ref" (dict "secret" $s.credentials.secret "key" $s.credentials.accessKeyKey) "suffix" "s3") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "S3_SECRET_KEY" "ref" (dict "secret" $s.credentials.secret "key" $s.credentials.secretKeyKey) "suffix" "s3") | fromJsonArray) -}}
{{- toJson $out -}}
{{- end -}}

{{- define "intranet.env.opensearch" -}}
{{- list (dict "name" "OPENSEARCH_URL" "value" .root.Values.connections.opensearch.url) | toJson -}}
{{- end -}}

{{- define "intranet.env.keycloak" -}}
{{- $k := .root.Values.connections.keycloak -}}
{{- if $k.url -}}
{{- $out := list (dict "name" "KEYCLOAK_URL" "value" $k.url) (dict "name" "KEYCLOAK_REALM" "value" $k.realm) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "KEYCLOAK_CLIENT_ID" "ref" (dict "secret" $k.credentials.secret "key" $k.credentials.clientIdKey) "suffix" "keycloak") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "KEYCLOAK_CLIENT_SECRET" "ref" (dict "secret" $k.credentials.secret "key" $k.credentials.clientSecretKey) "suffix" "keycloak") | fromJsonArray) -}}
{{- toJson $out -}}
{{- else -}}
[]
{{- end -}}
{{- end -}}

{{- define "intranet.env.oidc" -}}
{{- $o := .root.Values.connections.oidc -}}
{{- $out := list (dict "name" "OIDC_ISSUER_URL" "value" $o.issuerUrl) (dict "name" "OIDC_CLIENT_ID" "value" $o.clientId) (dict "name" "OIDC_REDIRECT_URL" "value" (printf "%s/v1/auth/callback" (include "intranet.url.api" .root))) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "OIDC_CLIENT_SECRET" "ref" (dict "secret" $o.credentials.secret "key" $o.credentials.clientSecretKey) "suffix" "oidc") | fromJsonArray) -}}
{{- toJson $out -}}
{{- end -}}

{{/* Issuer only (resource servers validating access tokens, e.g. mcp): no client credentials. */}}
{{- define "intranet.env.oidcIssuer" -}}
{{- toJson (list (dict "name" "OIDC_ISSUER_URL" "value" .root.Values.connections.oidc.issuerUrl)) -}}
{{- end -}}

{{- define "intranet.env.permify" -}}
{{- $p := .root.Values.connections.permify -}}
{{- $addr := default (printf "%s:%d" (include "intranet.svcName" (dict "root" .root "name" "permify")) (int (index .root.Values.services "permify").extraPorts.grpc)) $p.addr -}}
{{- $out := list (dict "name" "PERMIFY_ADDR" "value" $addr) (dict "name" "PERMIFY_TENANT" "value" $p.tenant) -}}
{{- $out = concat $out (include "intranet.env.tls" (dict "conn" "permify" "tls" $p.tls) | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "PERMIFY_API_KEY" "ref" $p.apiKey "suffix" "permify") | fromJsonArray) -}}
{{- toJson $out -}}
{{- end -}}

{{/* Private key of the service itself: only the key of the gateway can assert users. */}}
{{- define "intranet.env.principalSigningKey" -}}
{{- $p := .root.Values.secrets.principal -}}
{{- $key := ternary $p.signingKey (printf "%s-%s" .name $p.signingKey) (eq .name "gateway") -}}
{{- include "intranet.secretEntry" (dict "root" .root "env" "PRINCIPAL_SIGNING_KEY" "ref" (dict "secret" $p.secret "key" $key) "suffix" "principal") -}}
{{- end -}}

{{/* Public keys: the one of the gateway, then "name=key,..." for the services that sign their own calls. */}}
{{- define "intranet.env.principalPublicKey" -}}
{{- $p := .root.Values.secrets.principal -}}
{{- $out := include "intranet.secretEntry" (dict "root" .root "env" "PRINCIPAL_PUBLIC_KEY" "ref" (dict "secret" $p.secret "key" $p.publicKey) "suffix" "principal") | fromJsonArray -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "PRINCIPAL_SERVICE_KEYS" "ref" (dict "secret" $p.secret "key" $p.serviceKeys) "suffix" "principal") | fromJsonArray) -}}
{{- toJson $out -}}
{{- end -}}

{{- define "intranet.env.kek" -}}
{{- $k := .root.Values.secrets.kek -}}
{{- $out := list (dict "name" "CRYPTO_KEK_SOURCE" "value" $k.source) -}}
{{- if eq $k.source "env" -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "CRYPTO_KEK" "ref" (dict "secret" $k.secret "key" $k.key) "suffix" "crypto") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "CRYPTO_KEK_DECRYPT" "ref" (dict "secret" $k.secret "key" $k.decryptKey) "suffix" "crypto") | fromJsonArray) -}}
{{- else if and (eq $k.source "barbican") $k.barbicanDecryptSecretIds -}}
{{- $out = append $out (dict "name" "CRYPTO_KEK_BARBICAN_DECRYPT_SECRET_IDS" "value" (join "," $k.barbicanDecryptSecretIds)) -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

{{- define "intranet.env.apikeyPepper" -}}
{{- $p := .root.Values.secrets.apikeyPepper -}}
{{- include "intranet.secretEntry" (dict "root" .root "env" "AUTHZ_APIKEY_PEPPER" "ref" $p "suffix" "apikey") -}}
{{- end -}}

{{- define "intranet.env.alertWebhook" -}}
{{- include "intranet.secretEntry" (dict "root" .root "env" "ALERT_WEBHOOK_TOKEN" "ref" .root.Values.secrets.alertWebhook "suffix" "alerts") -}}
{{- end -}}

{{/* Permify server: Postgres credentials (or a full URI secret) and the optional preshared key. */}}
{{- define "intranet.env.permifyServer" -}}
{{- $p := .root.Values.connections.postgres -}}
{{- $out := list -}}
{{- if $p.uriSecret.name -}}
{{- $out = append $out (dict "name" "DB_URI" "valueFrom" (dict "secretKeyRef" (dict "name" $p.uriSecret.name "key" $p.uriSecret.key))) -}}
{{- else if $p.credentials.usernameKey -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "DB_USERNAME" "ref" (dict "secret" $p.credentials.secret "key" $p.credentials.usernameKey) "suffix" "postgres") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "DB_PASSWORD" "ref" (dict "secret" $p.credentials.secret "key" $p.credentials.passwordKey) "suffix" "postgres") | fromJsonArray) -}}
{{- end -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "API_KEY" "ref" .root.Values.connections.permify.apiKey "suffix" "permify") | fromJsonArray) -}}
{{- toJson $out -}}
{{- end -}}

{{/* Postgres URI for Permify, referencing the env entries above. */}}
{{- define "intranet.postgres.uri" -}}
{{- $p := .Values.connections.postgres -}}
{{- if $p.uriSecret.name -}}
$(DB_URI)
{{- else -}}
postgres://{{ if $p.credentials.usernameKey }}$(DB_USERNAME):$(DB_PASSWORD)@{{ end }}{{ $p.host }}:{{ int $p.port }}/{{ $p.database }}?sslmode={{ $p.sslmode }}
{{- end -}}
{{- end -}}

{{/* Documenso server: Postgres, S3, Valkey (BullMQ), SMTP, SSO, secrets and webhook target. */}}
{{- define "intranet.env.documensoServer" -}}
{{- $root := .root -}}
{{- $c := $root.Values.connections -}}
{{- $p := $c.postgres -}}
{{- $db := $p.documenso -}}
{{- $d := $root.Values.secrets.documenso -}}
{{- $out := list -}}
{{- if $db.uriSecret.name -}}
{{- $out = append $out (dict "name" "NEXT_PRIVATE_DATABASE_URL" "valueFrom" (dict "secretKeyRef" (dict "name" $db.uriSecret.name "key" $db.uriSecret.key))) -}}
{{- else -}}
{{- $userinfo := "" -}}
{{- if $db.credentials.usernameKey -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" $root "env" "DB_USERNAME" "ref" (dict "secret" $db.credentials.secret "key" $db.credentials.usernameKey) "suffix" "documenso-postgres") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" $root "env" "DB_PASSWORD" "ref" (dict "secret" $db.credentials.secret "key" $db.credentials.passwordKey) "suffix" "documenso-postgres") | fromJsonArray) -}}
{{- $userinfo = "$(DB_USERNAME):$(DB_PASSWORD)@" -}}
{{- end -}}
{{- $out = append $out (dict "name" "NEXT_PRIVATE_DATABASE_URL" "value" (printf "postgres://%s%s:%d/%s?sslmode=%s" $userinfo $p.host (int $p.port) $db.database $p.sslmode)) -}}
{{- end -}}
{{- $out = append $out (dict "name" "NEXT_PRIVATE_DIRECT_DATABASE_URL" "value" "$(NEXT_PRIVATE_DATABASE_URL)") -}}
{{- $v := $c.valkey.documenso -}}
{{- $redisAuth := "" -}}
{{- if $v.credentials.passwordKey -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" $root "env" "REDIS_USERNAME" "ref" (dict "secret" $v.credentials.secret "key" $v.credentials.usernameKey) "suffix" "documenso-valkey") | fromJsonArray) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" $root "env" "REDIS_PASSWORD" "ref" (dict "secret" $v.credentials.secret "key" $v.credentials.passwordKey) "suffix" "documenso-valkey") | fromJsonArray) -}}
{{- $redisAuth = printf "%s:$(REDIS_PASSWORD)@" (ternary "$(REDIS_USERNAME)" "" (ne $v.credentials.usernameKey "")) -}}
{{- end -}}
{{- if and $c.valkey.tls.enabled (or $c.valkey.tls.ca.secret $c.valkey.tls.ca.configMap) -}}
{{- $out = append $out (dict "name" "NODE_EXTRA_CA_CERTS" "value" (printf "/etc/atelier/ca/valkey/%s" $c.valkey.tls.ca.key)) -}}
{{- end -}}
{{- $out = concat $out (list
  (dict "name" "NEXT_PUBLIC_WEBAPP_URL" "value" (include "intranet.url.sign" $root))
  (dict "name" "NEXT_PRIVATE_INTERNAL_WEBAPP_URL" "value" (printf "http://localhost:%d" (int .cfg.port)))
  (dict "name" "NEXT_PUBLIC_UPLOAD_TRANSPORT" "value" "s3")
  (dict "name" "NEXT_PRIVATE_UPLOAD_ENDPOINT" "value" $c.s3.endpoint)
  (dict "name" "NEXT_PRIVATE_UPLOAD_REGION" "value" $c.s3.region)
  (dict "name" "NEXT_PRIVATE_UPLOAD_FORCE_PATH_STYLE" "value" "true")
  (dict "name" "NEXT_PRIVATE_JOBS_PROVIDER" "value" "bullmq")
  (dict "name" "NEXT_PRIVATE_REDIS_URL" "value" (printf "%s://%s%s:%d" (ternary "rediss" "redis" $c.valkey.tls.enabled) $redisAuth (default $c.valkey.host $v.host) (int (default $c.valkey.port $v.port))))
  (dict "name" "NEXT_PRIVATE_SMTP_TRANSPORT" "value" "smtp-auth")
  (dict "name" "NEXT_PRIVATE_SMTP_HOST" "value" $c.smtp.host)
  (dict "name" "NEXT_PRIVATE_SMTP_PORT" "value" (printf "%d" (int $c.smtp.port)))
  (dict "name" "NEXT_PRIVATE_SMTP_SECURE" "value" (ternary "true" "false" (eq (toString $c.smtp.secure) "true")))
  (dict "name" "NEXT_PRIVATE_OIDC_WELL_KNOWN" "value" (printf "%s/.well-known/openid-configuration" (trimSuffix "/" $c.oidc.issuerUrl)))
  (dict "name" "NEXT_PRIVATE_WEBHOOK_SSRF_BYPASS_HOSTS" "value" (include "intranet.svcName" (dict "root" $root "name" "signatures")))
) -}}
{{- $refs := list
  (list "NEXT_PRIVATE_SMTP_USERNAME" $c.smtp.credentials.secret $c.smtp.credentials.usernameKey "smtp")
  (list "NEXT_PRIVATE_SMTP_PASSWORD" $c.smtp.credentials.secret $c.smtp.credentials.passwordKey "smtp")
  (list "NEXT_PRIVATE_UPLOAD_ACCESS_KEY_ID" $c.s3.documenso.credentials.secret $c.s3.documenso.credentials.accessKeyKey "documenso-s3")
  (list "NEXT_PRIVATE_UPLOAD_SECRET_ACCESS_KEY" $c.s3.documenso.credentials.secret $c.s3.documenso.credentials.secretKeyKey "documenso-s3")
  (list "NEXT_PRIVATE_OIDC_CLIENT_SECRET" $d.secret $d.oidcClientSecretKey "documenso")
  (list "NEXTAUTH_SECRET" $d.secret $d.nextauthSecretKey "documenso")
  (list "NEXT_PRIVATE_ENCRYPTION_KEY" $d.secret $d.encryptionKeyKey "documenso")
  (list "NEXT_PRIVATE_ENCRYPTION_SECONDARY_KEY" $d.secret $d.encryptionSecondaryKeyKey "documenso")
  (list "NEXT_PRIVATE_SIGNING_LOCAL_FILE_CONTENTS" $d.secret $d.certificateKey "documenso")
  (list "NEXT_PRIVATE_SIGNING_PASSPHRASE" $d.secret $d.certificatePassphraseKey "documenso")
-}}
{{- range $refs -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" $root "env" (index . 0) "ref" (dict "secret" (index . 1) "key" (index . 2)) "suffix" (index . 3)) | fromJsonArray) -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

{{/* Documenso API client (signatures): team API token and webhook secret. */}}
{{- define "intranet.env.documensoClient" -}}
{{- $d := .root.Values.secrets.documenso -}}
{{- $out := include "intranet.secretEntry" (dict "root" .root "env" "DOCUMENSO_API_TOKEN" "ref" (dict "secret" $d.secret "key" $d.apiTokenKey) "suffix" "documenso") | fromJsonArray -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" .root "env" "DOCUMENSO_WEBHOOK_SECRET" "ref" (dict "secret" $d.secret "key" $d.webhookSecretKey) "suffix" "documenso") | fromJsonArray) -}}
{{- toJson $out -}}
{{- end -}}

{{/* Discord application (discord): application ID, OAuth2 client secret and bot token. */}}
{{- define "intranet.env.discord" -}}
{{- $d := .root.Values.secrets.discord -}}
{{- $out := list -}}
{{- range list (list "DISCORD_APPLICATION_ID" $d.applicationIdKey) (list "DISCORD_CLIENT_SECRET" $d.clientSecretKey) (list "DISCORD_BOT_TOKEN" $d.botTokenKey) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" $.root "env" (index . 0) "ref" (dict "secret" $d.secret "key" (index . 1)) "suffix" "discord") | fromJsonArray) -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

{{/* Approved e-invoicing platform (finance): URLs of its API and OAuth client, from an optional Secret. */}}
{{- define "intranet.env.einvoicing" -}}
{{- $c := .root.Values.connections.einvoicing -}}
{{- $s := .root.Values.secrets.einvoicing -}}
{{- $out := list (dict "name" "EINVOICING_FLOW_URL" "value" $c.flowUrl) (dict "name" "EINVOICING_DIRECTORY_URL" "value" $c.directoryUrl) (dict "name" "EINVOICING_TOKEN_URL" "value" $c.tokenUrl) -}}
{{- range list (list "EINVOICING_CLIENT_ID" $s.clientIdKey) (list "EINVOICING_CLIENT_SECRET" $s.clientSecretKey) -}}
{{- $out = concat $out (include "intranet.secretEntry" (dict "root" $.root "env" (index . 0) "ref" (dict "secret" $s.secret "key" (index . 1) "optional" true) "suffix" "einvoicing") | fromJsonArray) -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

{{/* Final env list (JSON) of a service: generated entries, then user "env" / "secretEnv" overriding by name. */}}
{{- define "intranet.env" -}}
{{- $cfg := .cfg -}}
{{- $root := .root -}}
{{- $ctx := dict "root" $root "name" .name "cfg" $cfg -}}
{{- $out := list -}}
{{- if $cfg.commonEnv -}}
{{- $out = concat $out (list (dict "name" "APP_ENV" "value" $root.Values.app.env) (dict "name" "LOG_LEVEL" "value" $root.Values.app.logLevel)) -}}
{{- if $root.Values.app.allowInsecureInternal -}}{{- $out = append $out (dict "name" "ALLOW_INSECURE_INTERNAL" "value" "true") -}}{{- end -}}
{{- with $root.Values.app.internalCA -}}
{{- if or .secret .configMap -}}{{- $out = append $out (dict "name" "INTERNAL_CA_FILE" "value" (printf "/etc/atelier/ca/internal/%s" .key)) -}}{{- end -}}
{{- end -}}
{{- if $root.Values.app.otlpEndpoint -}}{{- $out = append $out (dict "name" "OTEL_EXPORTER_OTLP_ENDPOINT" "value" $root.Values.app.otlpEndpoint) -}}{{- end -}}
{{- end -}}
{{- with $cfg.listenEnv -}}
{{- if .name -}}
{{- $out = append $out (dict "name" .name "value" (printf "%s%d" .prefix (int $cfg.port))) -}}
{{- end -}}
{{- end -}}
{{- if $cfg.metricsPort -}}
{{- $out = append $out (dict "name" "METRICS_ADDR" "value" (printf ":%d" (int $cfg.metricsPort))) -}}
{{- end -}}
{{- range $cfg.uses -}}
{{- $out = concat $out (include (printf "intranet.env.%s" .) $ctx | fromJsonArray) -}}
{{- end -}}
{{- range $cfg.urls -}}
{{- $out = append $out (dict "name" (printf "%s_URL" (upper . | replace "-" "_")) "value" (include "intranet.svc.url" (dict "root" $root "name" .))) -}}
{{- end -}}
{{- if $cfg.routes -}}
{{- $r := list -}}
{{- range $prefix, $s := $cfg.routes -}}{{- $r = append $r (printf "%s=%s" $prefix (include "intranet.svc.url" (dict "root" $root "name" $s))) -}}{{- end -}}
{{- $out = append $out (dict "name" "GATEWAY_ROUTES" "value" (join "," $r)) -}}
{{- end -}}
{{- if $cfg.delegates -}}
{{- $r := list -}}
{{- range $cfg.delegates -}}{{- $r = append $r (printf "%s=%s" . (include "intranet.svc.url" (dict "root" $root "name" .))) -}}{{- end -}}
{{- $out = append $out (dict "name" "FILES_DELEGATES" "value" (join "," $r)) -}}
{{- end -}}
{{- $user := dict -}}
{{- range $k, $v := $cfg.env -}}
{{- $_ := set $user $k (dict "name" $k "value" (tpl (include "intranet.scalar" $v) $root)) -}}
{{- end -}}
{{- range $k, $s := $cfg.secretEnv -}}
{{- $ref := dict "name" $s.secret "key" $s.key -}}
{{- if $s.optional -}}{{- $_ := set $ref "optional" true -}}{{- end -}}
{{- $_ := set $user $k (dict "name" $k "valueFrom" (dict "secretKeyRef" $ref)) -}}
{{- end -}}
{{- $final := list -}}
{{- $seen := dict -}}
{{- range $out -}}
{{- $final = append $final (get $user .name | default .) -}}
{{- $_ := set $seen .name true -}}
{{- end -}}
{{- range $k, $e := $user -}}
{{- if not (hasKey $seen $k) -}}{{- $final = append $final $e -}}{{- end -}}
{{- end -}}
{{- toJson $final -}}
{{- end -}}

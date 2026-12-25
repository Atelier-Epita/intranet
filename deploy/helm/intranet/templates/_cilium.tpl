{{/* Network endpoints [{host, port}] (JSON) of a connection of .Values.connections. */}}
{{- define "intranet.endpoints" -}}
{{- $c := .root.Values.connections -}}
{{- $l := list -}}
{{- if eq .conn "mongodb" -}}
{{- range $c.mongodb.hosts -}}{{- $l = append $l (dict "host" .host "port" (int .port)) -}}{{- end -}}
{{- else if eq .conn "kafka" -}}
{{- range $c.kafka.brokers -}}{{- $l = append $l (dict "host" .host "port" (int .port)) -}}{{- end -}}
{{- else if has .conn (list "valkey" "immudb" "postgres" "smtp") -}}
{{- $s := index $c .conn -}}
{{- $l = append $l (dict "host" $s.host "port" (int $s.port)) -}}
{{- else if eq .conn "permify" -}}
{{- if $c.permify.addr -}}
{{- $p := splitList ":" $c.permify.addr -}}
{{- $l = append $l (dict "host" (first $p) "port" (int (last $p))) -}}
{{- end -}}
{{- else -}}
{{- $url := index (dict "s3" $c.s3.endpoint "opensearch" $c.opensearch.url "keycloak" $c.keycloak.url "oidc" $c.oidc.issuerUrl) .conn -}}
{{- if $url -}}
{{- $l = append $l (include "intranet.urlEndpoint" $url | fromJson) -}}
{{- end -}}
{{- end -}}
{{- toJson $l -}}
{{- end -}}

{{/*
Egress rule (JSON) towards {host, port}: an address, a Service of the cluster (<name>.<namespace>.svc..., any
pod of its namespace on that port, which must also be the port of the pods) or a public name.
*/}}
{{- define "intranet.egress.target" -}}
{{- $t := dict -}}
{{- if regexMatch "^[0-9.]+$" .host -}}
{{- $_ := set $t "toCIDR" (list (printf "%s/32" .host)) -}}
{{- else if regexMatch "\\.svc(\\.|$)" .host -}}
{{- $ns := regexReplaceAll "\\.svc(\\..*)?$" .host "" | splitList "." | last -}}
{{- $_ := set $t "toEndpoints" (list (dict "matchLabels" (dict "k8s:io.kubernetes.pod.namespace" $ns))) -}}
{{- else -}}
{{- $_ := set $t "toFQDNs" (list (dict "matchName" .host)) -}}
{{- end -}}
{{- $_ := set $t "toPorts" (list (dict "ports" (list (dict "port" (printf "%d" (int .port)) "protocol" "TCP")))) -}}
{{- toJson $t -}}
{{- end -}}

{{/* Host and port (JSON) of a URL. */}}
{{- define "intranet.urlEndpoint" -}}
{{- $u := urlParse . -}}
{{- toJson (dict "host" $u.hostname "port" (ternary (int (last (splitList ":" $u.host))) (ternary 443 80 (eq $u.scheme "https")) (contains ":" $u.host))) -}}
{{- end -}}

{{/* Egress rules (JSON) towards the external connections used by a service. */}}
{{- define "intranet.egress.connections" -}}
{{- $root := .root -}}
{{- $conns := dict "mongodb" "mongodb" "kafka" "kafka" "valkey" "valkey" "immudb" "immudb" "s3" "s3" "opensearch" "opensearch" "keycloak" "keycloak" "oidc" "oidc" "oidcIssuer" "oidc" "permifyServer" "postgres" "permify" "permify" "documensoServer" "postgres,s3,valkey,smtp,oidc" "discord" "discord" "einvoicing" "einvoicing" -}}
{{- $out := list -}}
{{- range .cfg.uses -}}
{{- range splitList "," (get $conns . | default "") -}}
{{- $conn := . -}}
{{- if $conn -}}
{{- $e := (index $root.Values.connections $conn).egress -}}
{{- if $e.rules -}}
{{- $out = concat $out $e.rules -}}
{{- else if and $e.auto (has $conn (list "discord" "einvoicing")) -}}
{{- $out = append $out (dict "toFQDNs" (index $root.Values.connections $conn).fqdns "toPorts" (list (dict "ports" (list (dict "port" "443" "protocol" "TCP"))))) -}}
{{- else if $e.auto -}}
{{- range include "intranet.endpoints" (dict "root" $root "conn" $conn) | fromJsonArray -}}
{{- $out = append $out (include "intranet.egress.target" . | fromJson) -}}
{{- end -}}
{{- end -}}
{{- end -}}
{{- end -}}
{{- end -}}
{{- $valkey := $root.Values.connections.valkey -}}
{{- if and (has "documensoServer" .cfg.uses) $valkey.documenso.host $valkey.egress.auto (not $valkey.egress.rules) -}}
{{- $out = append $out (include "intranet.egress.target" (dict "host" $valkey.documenso.host "port" (default $valkey.port $valkey.documenso.port)) | fromJson) -}}
{{- end -}}
{{- if and .cfg.commonEnv $root.Values.app.otlpEndpoint -}}
{{- $out = append $out (include "intranet.egress.target" (include "intranet.urlEndpoint" $root.Values.app.otlpEndpoint | fromJson) | fromJson) -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

{{- define "intranet.ciliumPorts" -}}
{{- $l := list -}}
{{- range include "intranet.ports" . | fromJsonArray -}}
{{- if eq .kind "app" -}}{{- $l = append $l (dict "port" (printf "%d" (int .port)) "protocol" "TCP") -}}{{- end -}}
{{- end -}}
{{- toJson $l -}}
{{- end -}}

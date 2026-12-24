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
{{- $u := urlParse $url -}}
{{- $port := ternary (int (last (splitList ":" $u.host))) (ternary 443 80 (eq $u.scheme "https")) (contains ":" $u.host) -}}
{{- $l = append $l (dict "host" $u.hostname "port" $port) -}}
{{- end -}}
{{- end -}}
{{- toJson $l -}}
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
{{- $target := ternary (dict "toCIDR" (list (printf "%s/32" .host))) (dict "toFQDNs" (list (dict "matchName" .host))) (regexMatch "^[0-9.]+$" .host) -}}
{{- $_ := set $target "toPorts" (list (dict "ports" (list (dict "port" (printf "%d" (int .port)) "protocol" "TCP")))) -}}
{{- $out = append $out $target -}}
{{- end -}}
{{- end -}}
{{- end -}}
{{- end -}}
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

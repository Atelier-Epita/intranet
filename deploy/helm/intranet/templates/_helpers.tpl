{{/* Names and labels. Every helper taking a service takes (dict "root" $ "name" <service key>). */}}
{{- define "intranet.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "intranet.fullname" -}}
{{- if .Values.fullnameOverride -}}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- $n := default .Chart.Name .Values.nameOverride -}}
{{- if contains $n .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name $n | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}
{{- end -}}

{{- define "intranet.svcName" -}}
{{- printf "%s-%s" (include "intranet.fullname" .root) .name | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "intranet.selectorLabels" -}}
app.kubernetes.io/name: {{ include "intranet.name" .root }}
app.kubernetes.io/instance: {{ .root.Release.Name }}
app.kubernetes.io/component: {{ .name }}
{{- end -}}

{{- define "intranet.labels" -}}
helm.sh/chart: {{ printf "%s-%s" .root.Chart.Name .root.Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{ include "intranet.selectorLabels" . }}
app.kubernetes.io/version: {{ .root.Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .root.Release.Service }}
app.kubernetes.io/part-of: atelier
{{- with .root.Values.commonLabels }}
{{ toYaml . }}
{{- end }}
{{- end -}}

{{/* Deep merge of two maps: scalars and lists of "over" replace "base", maps merge. Returns JSON. */}}
{{- define "intranet.deepmerge" -}}
{{- $out := deepCopy .base -}}
{{- range $k, $v := .over -}}
{{- if and (kindIs "map" $v) (kindIs "map" (get $out $k)) -}}
{{- $_ := set $out $k (include "intranet.deepmerge" (dict "base" (get $out $k) "over" $v) | fromJson) -}}
{{- else -}}
{{- $_ := set $out $k $v -}}
{{- end -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

{{/* Effective configuration of a service: .Values.defaults overlaid with .Values.services.<name>. Returns JSON. */}}
{{- define "intranet.svc" -}}
{{- $svc := index .root.Values.services .name | default dict -}}
{{- include "intranet.deepmerge" (dict "base" .root.Values.defaults "over" $svc) -}}
{{- end -}}

{{/* Number or string rendered without float artefacts (1.048576e+07). */}}
{{- define "intranet.scalar" -}}
{{- if kindIs "float64" . -}}
{{- if eq (floor .) . -}}{{- printf "%d" (int64 .) -}}{{- else -}}{{- printf "%v" . -}}{{- end -}}
{{- else -}}
{{- . -}}
{{- end -}}
{{- end -}}

{{- define "intranet.scheme" -}}
{{- ternary "https" "http" .Values.publicTLS -}}
{{- end -}}

{{- define "intranet.url.web" -}}
{{- printf "%s://%s" (include "intranet.scheme" .) .Values.hosts.web -}}
{{- end -}}

{{- define "intranet.url.api" -}}
{{- printf "%s://%s" (include "intranet.scheme" .) .Values.hosts.api -}}
{{- end -}}

{{/* Public URL of the MCP endpoint (OAuth resource identifier). */}}
{{- define "intranet.url.mcp" -}}
{{- printf "%s://%s/mcp" (include "intranet.scheme" .) .Values.hosts.mcp -}}
{{- end -}}

{{/* Public URL of Documenso (signing pages, embedded signing). */}}
{{- define "intranet.url.sign" -}}
{{- printf "%s://%s" (include "intranet.scheme" .) .Values.hosts.sign -}}
{{- end -}}

{{/* In-cluster base URL of a service. */}}
{{- define "intranet.svc.url" -}}
{{- $s := index .root.Values.services .name -}}
{{- printf "http://%s:%d" (include "intranet.svcName" .) (int $s.port) -}}
{{- end -}}

{{/* Container image of a service: <registry>/<prefix>-<name>:<tag>[@<digest>] unless overridden. */}}
{{- define "intranet.image" -}}
{{- $g := .root.Values.image -}}
{{- $i := .cfg.image | default dict -}}
{{- $reg := default $g.registry $i.registry -}}
{{- $repo := default (printf "%s-%s" $g.prefix (default .name $i.name)) $i.repository -}}
{{- $ref := ternary (printf "%s/%s" $reg $repo) $repo (ne $reg "") -}}
{{- $ref = printf "%s:%s" $ref (default (default .root.Chart.AppVersion $g.tag) $i.tag) -}}
{{- ternary (printf "%s@%s" $ref $i.digest) $ref (ne (default "" $i.digest) "") -}}
{{- end -}}

{{/* Secret name: explicit value or <fullname>-<suffix>. */}}
{{- define "intranet.secretName" -}}
{{- default (printf "%s-%s" (include "intranet.fullname" .root) .suffix) .secret -}}
{{- end -}}

{{/* Service ports as JSON: [{name, port, kind}] with kind app|metrics. */}}
{{- define "intranet.ports" -}}
{{- $cfg := .cfg -}}
{{- $l := list (dict "name" "http" "port" (int $cfg.port) "kind" "app") -}}
{{- range $n, $p := $cfg.extraPorts -}}
{{- $l = append $l (dict "name" $n "port" (int $p) "kind" "app") -}}
{{- end -}}
{{- if $cfg.metricsPort -}}
{{- $l = append $l (dict "name" "metrics" "port" (int $cfg.metricsPort) "kind" "metrics") -}}
{{- end -}}
{{- toJson $l -}}
{{- end -}}

{{/* Services called by a service (JSON list of keys): url injections, explicit calls, routes, delegates, internal Permify. */}}
{{- define "intranet.callees" -}}
{{- $cfg := .cfg -}}
{{- $l := list -}}
{{- range $cfg.urls -}}{{- $l = append $l . -}}{{- end -}}
{{- range $cfg.calls -}}{{- $l = append $l . -}}{{- end -}}
{{- range $p, $s := $cfg.routes -}}{{- $l = append $l $s -}}{{- end -}}
{{- range $cfg.delegates -}}{{- $l = append $l . -}}{{- end -}}
{{- if and (has "permify" $cfg.uses) (not .root.Values.connections.permify.addr) -}}
{{- $l = append $l "permify" -}}
{{- end -}}
{{- $l | uniq | sortAlpha | toJson -}}
{{- end -}}

{{/* Enabled services that call .name (JSON list of keys). */}}
{{- define "intranet.callers" -}}
{{- $out := list -}}
{{- range $n, $_ := .root.Values.services -}}
{{- $c := include "intranet.svc" (dict "root" $.root "name" $n) | fromJson -}}
{{- if and $c.enabled (has $.name (include "intranet.callees" (dict "root" $.root "cfg" $c) | fromJsonArray)) -}}
{{- $out = append $out $n -}}
{{- end -}}
{{- end -}}
{{- toJson $out -}}
{{- end -}}

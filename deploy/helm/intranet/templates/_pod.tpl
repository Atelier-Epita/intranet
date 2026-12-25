{{/* Probe spec from the simplified {type: http|grpc|tcp|exec, path, port, command, *Seconds, *Threshold} model. */}}
{{- define "intranet.probe" -}}
{{- $out := dict -}}
{{- if eq .type "http" -}}
{{- $_ := set $out "httpGet" (dict "path" .path "port" .port) -}}
{{- else if eq .type "grpc" -}}
{{- $_ := set $out "grpc" (dict "port" (int .port)) -}}
{{- else if eq .type "exec" -}}
{{- $_ := set $out "exec" (dict "command" .command) -}}
{{- else -}}
{{- $_ := set $out "tcpSocket" (dict "port" .port) -}}
{{- end -}}
{{- $p := . -}}
{{- range $k := list "initialDelaySeconds" "periodSeconds" "timeoutSeconds" "successThreshold" "failureThreshold" -}}
{{- with index $p $k -}}{{- $_ := set $out $k (int .) -}}{{- end -}}
{{- end -}}
{{- toYaml $out -}}
{{- end -}}

{{/*
Files mounted from Secrets or ConfigMaps (JSON list of {name, secret | configMap, items, path}): authorities of the TLS connections used
by the service and certificate of the chart's Permify.
*/}}
{{- define "intranet.secretFiles" -}}
{{- $c := .root.Values.connections -}}
{{- $l := list -}}
{{- $uses := dict "kafka" (list "kafka") "valkey" (list "valkey" "documensoServer") "permify" (list "permify") "immudb" (list "immudb") -}}
{{- with .root.Values.app.internalCA -}}
{{- if and (or .secret .configMap) $.cfg.commonEnv -}}
{{- $l = append $l (dict "name" "ca-internal" "secret" .secret "configMap" .configMap "items" (list .key) "path" "/etc/atelier/ca/internal") -}}
{{- end -}}
{{- end -}}
{{- range $conn, $by := $uses -}}
{{- $tls := (index $c $conn).tls -}}
{{- $used := false -}}
{{- range $by -}}{{- if has . $.cfg.uses -}}{{- $used = true -}}{{- end -}}{{- end -}}
{{- if and $used $tls.enabled (or $tls.ca.secret $tls.ca.configMap) -}}
{{- $l = append $l (dict "name" (printf "ca-%s" $conn) "secret" $tls.ca.secret "configMap" $tls.ca.configMap "items" (list $tls.ca.key) "path" (printf "/etc/atelier/ca/%s" $conn)) -}}
{{- end -}}
{{- end -}}
{{- if and (has "permifyServer" .cfg.uses) $c.permify.tls.enabled -}}
{{- $l = append $l (dict "name" "server-tls" "secret" (include "intranet.secretName" (dict "root" .root "secret" $c.permify.tls.serverSecret "suffix" "permify-tls")) "items" (list "tls.crt" "tls.key") "path" "/etc/permify/tls") -}}
{{- end -}}
{{- toJson $l -}}
{{- end -}}

{{/* Container, volumes and scheduling of a service pod, indented by the caller. */}}
{{- define "intranet.podSpec" -}}
{{- $root := .root -}}
{{- $cfg := .cfg -}}
{{- $sel := include "intranet.selectorLabels" . | fromYaml -}}
{{- $files := include "intranet.secretFiles" . | fromJsonArray -}}
{{- $permifyTLS := and (has "permifyServer" $cfg.uses) $root.Values.connections.permify.tls.enabled -}}
serviceAccountName: {{ ternary (include "intranet.svcName" .) (default "default" $cfg.serviceAccount.name) $cfg.serviceAccount.create }}
automountServiceAccountToken: {{ $cfg.serviceAccount.automount }}
{{- with $root.Values.image.pullSecrets }}
imagePullSecrets:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- with $cfg.podSecurityContext }}
securityContext:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- with $cfg.priorityClassName }}
priorityClassName: {{ . }}
{{- end }}
{{- with $cfg.runtimeClassName }}
runtimeClassName: {{ . }}
{{- end }}
terminationGracePeriodSeconds: {{ int $cfg.terminationGracePeriodSeconds }}
{{- with $cfg.initContainers }}
initContainers:
  {{- toYaml . | nindent 2 }}
{{- end }}
containers:
  - name: {{ .name }}
    image: {{ include "intranet.image" . | quote }}
    imagePullPolicy: {{ default $root.Values.image.pullPolicy ($cfg.image | default dict).pullPolicy }}
    {{- with $cfg.command }}
    command:
      {{- toYaml . | nindent 6 }}
    {{- end }}
    {{- $args := list -}}
    {{- range $cfg.args -}}{{- $args = append $args (tpl . $root) -}}{{- end -}}
    {{- with compact $args }}
    args:
      {{- toYaml . | nindent 6 }}
    {{- end }}
    ports:
      {{- range include "intranet.ports" . | fromJsonArray }}
      - {name: {{ .name }}, containerPort: {{ .port }}, protocol: TCP}
      {{- end }}
    {{- $env := concat (include "intranet.env" . | fromJsonArray) ($cfg.extraEnv | default list) }}
    {{- with $env }}
    env:
      {{- toYaml . | nindent 6 }}
    {{- end }}
    {{- with $cfg.envFrom }}
    envFrom:
      {{- toYaml . | nindent 6 }}
    {{- end }}
    {{- range $probe := list "startup" "liveness" "readiness" }}
    {{- with index $cfg.probes $probe }}
    {{- if .enabled }}
    {{- /* Kubernetes gRPC probes do not speak TLS: use the one shipped in the Permify image. */}}
    {{- if and $permifyTLS (eq .type "grpc") }}
    {{- $_ := set . "type" "exec" }}
    {{- $_ := set . "command" (list "/usr/local/bin/grpc_health_probe" (printf "-addr=localhost:%d" (int .port)) "-tls" "-tls-no-verify") }}
    {{- end }}
    {{ $probe }}Probe:
      {{- include "intranet.probe" . | nindent 6 }}
    {{- end }}
    {{- end }}
    {{- end }}
    {{- with $cfg.resources }}
    resources:
      {{- toYaml . | nindent 6 }}
    {{- end }}
    {{- with $cfg.securityContext }}
    securityContext:
      {{- toYaml . | nindent 6 }}
    {{- end }}
    {{- with $cfg.lifecycle }}
    lifecycle:
      {{- toYaml . | nindent 6 }}
    {{- end }}
    {{- if or $cfg.tmp.enabled $files $cfg.volumeMounts }}
    volumeMounts:
      {{- if $cfg.tmp.enabled }}
      - {name: tmp, mountPath: {{ $cfg.tmp.mountPath }}}
      {{- end }}
      {{- range $files }}
      - {name: {{ .name }}, mountPath: {{ .path }}, readOnly: true}
      {{- end }}
      {{- with $cfg.volumeMounts }}
      {{- toYaml . | nindent 6 }}
      {{- end }}
    {{- end }}
  {{- with $cfg.sidecars }}
  {{- toYaml . | nindent 2 }}
  {{- end }}
{{- if or $cfg.tmp.enabled $files $cfg.volumes }}
volumes:
  {{- if $cfg.tmp.enabled }}
  - name: tmp
    emptyDir: {sizeLimit: {{ $cfg.tmp.sizeLimit }}}
  {{- end }}
  {{- range $files }}
  - name: {{ .name }}
    {{- if .secret }}
    secret:
      secretName: {{ .secret }}
    {{- else }}
    configMap:
      name: {{ .configMap }}
    {{- end }}
      items:
        {{- range .items }}
        - {key: {{ . }}, path: {{ . }}}
        {{- end }}
  {{- end }}
  {{- with $cfg.volumes }}
  {{- toYaml . | nindent 2 }}
  {{- end }}
{{- end }}
{{- with $cfg.nodeSelector }}
nodeSelector:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- with $cfg.tolerations }}
tolerations:
  {{- toYaml . | nindent 2 }}
{{- end }}
{{- if $cfg.affinity }}
affinity:
  {{- toYaml $cfg.affinity | nindent 2 }}
{{- else if eq $cfg.antiAffinity "soft" }}
affinity:
  podAntiAffinity:
    preferredDuringSchedulingIgnoredDuringExecution:
      - weight: 100
        podAffinityTerm:
          topologyKey: kubernetes.io/hostname
          labelSelector:
            matchLabels:
              {{- $sel | toYaml | nindent 14 }}
{{- else if eq $cfg.antiAffinity "hard" }}
affinity:
  podAntiAffinity:
    requiredDuringSchedulingIgnoredDuringExecution:
      - topologyKey: kubernetes.io/hostname
        labelSelector:
          matchLabels:
            {{- $sel | toYaml | nindent 12 }}
{{- end }}
{{- if or $cfg.topologySpread.enabled $cfg.topologySpreadConstraints }}
topologySpreadConstraints:
  {{- if $cfg.topologySpread.enabled }}
  - maxSkew: {{ int $cfg.topologySpread.maxSkew }}
    topologyKey: {{ $cfg.topologySpread.topologyKey }}
    whenUnsatisfiable: {{ $cfg.topologySpread.whenUnsatisfiable }}
    labelSelector:
      matchLabels:
        {{- $sel | toYaml | nindent 8 }}
  {{- end }}
  {{- with $cfg.topologySpreadConstraints }}
  {{- toYaml . | nindent 2 }}
  {{- end }}
{{- end }}
{{- end -}}

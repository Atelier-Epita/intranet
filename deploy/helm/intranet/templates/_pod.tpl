{{/* Probe spec from the simplified {type: http|grpc|tcp, path, port, *Seconds, *Threshold} model. */}}
{{- define "intranet.probe" -}}
{{- $out := dict -}}
{{- if eq .type "http" -}}
{{- $_ := set $out "httpGet" (dict "path" .path "port" .port) -}}
{{- else if eq .type "grpc" -}}
{{- $_ := set $out "grpc" (dict "port" (int .port)) -}}
{{- else -}}
{{- $_ := set $out "tcpSocket" (dict "port" .port) -}}
{{- end -}}
{{- $p := . -}}
{{- range $k := list "initialDelaySeconds" "periodSeconds" "timeoutSeconds" "successThreshold" "failureThreshold" -}}
{{- with index $p $k -}}{{- $_ := set $out $k (int .) -}}{{- end -}}
{{- end -}}
{{- toYaml $out -}}
{{- end -}}

{{/* Container, volumes and scheduling of a service pod, indented by the caller. */}}
{{- define "intranet.podSpec" -}}
{{- $root := .root -}}
{{- $cfg := .cfg -}}
{{- $sel := include "intranet.selectorLabels" . | fromYaml -}}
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
    {{- if or $cfg.tmp.enabled $cfg.volumeMounts }}
    volumeMounts:
      {{- if $cfg.tmp.enabled }}
      - {name: tmp, mountPath: {{ $cfg.tmp.mountPath }}}
      {{- end }}
      {{- with $cfg.volumeMounts }}
      {{- toYaml . | nindent 6 }}
      {{- end }}
    {{- end }}
  {{- with $cfg.sidecars }}
  {{- toYaml . | nindent 2 }}
  {{- end }}
{{- if or $cfg.tmp.enabled $cfg.volumes }}
volumes:
  {{- if $cfg.tmp.enabled }}
  - name: tmp
    emptyDir: {sizeLimit: {{ $cfg.tmp.sizeLimit }}}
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

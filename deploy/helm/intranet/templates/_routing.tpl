{{/* Secret holding the TLS certificate of a certificates.<key> entry. */}}
{{- define "intranet.certSecret" -}}
{{- $c := index .root.Values.certificates .key | default dict -}}
{{- default (printf "%s-%s-tls" (include "intranet.fullname" .root) .key) $c.secretName -}}
{{- end -}}

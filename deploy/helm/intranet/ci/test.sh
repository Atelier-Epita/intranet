#!/usr/bin/env bash
# Tests of the chart: lint, schemas, secure defaults and refusal of unsafe values.
#   deploy/helm/intranet/ci/test.sh   (needs helm and go; KUBECONFORM overrides the go run command)
set -euo pipefail
chart=$(cd "$(dirname "$0")/.." && pwd)
kubeconform=${KUBECONFORM:-go run github.com/yannh/kubeconform/cmd/kubeconform@v0.8.0}
proxies=(--set 'trustedProxies.public={10.0.10.0/24}' --set 'trustedProxies.pods={10.244.0.0/16}')
rc=0
fail() { echo "FAIL: $*" >&2; rc=1; }

helm lint --strict "$chart"
for v in "$chart"/ci/*.yaml; do
  helm lint --strict "$chart" -f "$v"
  # shellcheck disable=SC2086 # command and its arguments
  helm template t "$chart" -f "$v" | $kubeconform -strict -ignore-missing-schemas -kubernetes-version 1.33.0 -summary
done

# refuses <expected message> <helm args...>
refuses() {
  local want=$1 out
  shift
  if out=$(helm template t "$chart" "$@" 2>&1); then
    fail "rendered with $*"
  elif ! grep -qF -- "$want" <<< "$out"; then
    fail "no \"$want\" with $*: $out"
  fi
}
refuses "trustedProxies: set public"
refuses "networkPolicy: enable cilium or kubernetes" "${proxies[@]}" --set networkPolicy.cilium.enabled=false
refuses "connections.valkey.credentials.key is required" "${proxies[@]}" --set connections.valkey.credentials.key=
refuses "connections.permify.apiKey.key is required" "${proxies[@]}" --set connections.permify.apiKey.key=
refuses "connections.kafka.credentials" "${proxies[@]}" --set connections.kafka.credentials.passwordKey=
for c in kafka valkey permify; do
  refuses "connections.$c.tls.enabled must be true" "${proxies[@]}" --set "connections.$c.tls.enabled=false"
done
refuses "secrets.principal" "${proxies[@]}" --set secrets.principal.serviceKeys=
refuses "Documenso needs its own S3 key" "${proxies[@]}" --set connections.s3.documenso.credentials.secret=t-intranet-s3
refuses "Documenso needs its own password" "${proxies[@]}" --set connections.valkey.documenso.credentials.secret=t-intranet-valkey
refuses "the mock bank is refused" "${proxies[@]}" --set services.bank-sync.env.BANK_PROVIDERS=mock

# count <n> <extended regex> <rendered manifests>
count() {
  local n
  n=$(grep -cE -- "$2" <<< "$3" || true)
  [ "$n" = "$1" ] || fail "$n lines match \"$2\", expected $1"
}
out=$(helm template t "$chart" "${proxies[@]}")
workloads=$(grep -c '^kind: Deployment' <<< "$out")
count "$workloads" '^kind: CiliumNetworkPolicy' "$out"
count 1 '--authn-enabled=true' "$out"
count 1 'key: signing-key$' "$out" # gateway only
count 1 'key: members-signing-key$' "$out"
count 0 'readOnlyRootFilesystem: false' "$out"
count 0 'ALLOW_INSECURE_INTERNAL' "$out"
grep -A1 'NEXT_PUBLIC_DISABLE_OIDC_SIGNUP' <<< "$out" | grep -q '"true"' || fail "Documenso sign-up is open"
out=$(helm template t "$chart" -f "$chart/ci/kubernetes.yaml")
count "$workloads" '^kind: NetworkPolicy' "$out"
count 0 '^kind: CiliumNetworkPolicy' "$out"

# rule <workload> <ingress|egress> <peer>: the network policy of the workload names the peer.
rule() {
  awk -v n="  name: t-intranet-$1" -v s="  $2:" -v p="component: $3" '
    /^---/ { ok = in_s = 0 } $0 == n { ok = 1 } /^  [a-z]/ { in_s = ($0 == s) } ok && in_s && $0 ~ (p "$") { f = 1 }
    END { exit !f }' <<< "$policies" || fail "$1: no $2 rule for $3"
}
policies=$(helm template t "$chart" "${proxies[@]}" -s templates/ciliumnetworkpolicy.yaml)
for s in authz files signatures borrowing discord events finance notifications projects; do
  rule members egress "$s"
  rule "$s" ingress members
done
rule borrowing egress members
rule members ingress borrowing

out=$(helm template t "$chart" "${proxies[@]}")
count 1 'value: https://sign.example.org$' "$(grep -A1 'name: DOCUMENSO_PUBLIC_URL' <<< "$out")"
count 1 'value: http://s3.example.org:3900$' "$(grep -A1 'name: S3_PUBLIC_ENDPOINT' <<< "$out")"
count 1 'value: 10.0.10.0/24,10.244.0.0/16$' "$out" # gateway: public proxies and web pods
count 0 'CRYPTO_KEK.*DECRYPT' "$out"
count "$(grep -c 'name: PRINCIPAL_PUBLIC_KEY' <<< "$out")" 'name: PRINCIPAL_SERVICE_KEYS$' "$out"
kek=$(grep -c 'name: CRYPTO_KEK_SOURCE' <<< "$out")
out=$(helm template t "$chart" "${proxies[@]}" --set secrets.kek.decryptKey=old-keks)
count "$kek" 'name: CRYPTO_KEK_DECRYPT$' "$out"
count "$kek" 'key: old-keks$' "$out"
out=$(helm template t "$chart" "${proxies[@]}" --set secrets.kek.source=barbican --set 'secrets.kek.barbicanDecryptSecretIds={a,b}')
count "$kek" 'name: CRYPTO_KEK_BARBICAN_DECRYPT_SECRET_IDS$' "$out"
count "$kek" 'value: a,b$' "$out"
out=$(helm template t "$chart" "${proxies[@]}" --set services.documenso.enabled=false)
count 1 'value: ""$' "$(grep -A1 'name: DOCUMENSO_PUBLIC_URL' <<< "$out")"

[ "$rc" = 0 ] && echo "chart tests passed"
exit "$rc"

#!/bin/sh
# Creates the principal keys of a deployment, one pair per signing service, as files for the Secret read by the
# Helm chart (secrets.principal):
#   tools/principal-keys.sh /secure/dir
#   kubectl create secret generic <fullname>-principal --from-file=/secure/dir
set -eu
umask 077
dir=${1:?usage: principal-keys.sh <empty directory>}
mkdir -p "$dir"
[ -z "$(ls -A "$dir")" ] || { echo "$dir is not empty" >&2; exit 1; }
der=$(mktemp)
trap 'rm -f "$der"' EXIT

# pair <private key file>: writes the base64 seed, prints the base64 public key.
pair() {
  openssl genpkey -algorithm ed25519 -outform DER -out "$der"
  tail -c 32 "$der" | openssl base64 -A > "$1"
  openssl pkey -inform DER -in "$der" -pubout -outform DER | tail -c 32 | openssl base64 -A
}

pub=$(pair "$dir/signing-key")
printf '%s' "$pub" > "$dir/public-key"
keys=
for s in members events borrowing projects signatures discord notifications finance search devices; do
  pub=$(pair "$dir/$s-signing-key")
  keys="$keys${keys:+,}$s=$pub"
done
printf '%s' "$keys" > "$dir/service-keys"
echo "keys written to $dir"

#!/bin/sh
# Configures the single-node Garage layout, the dev access key and buckets (idempotent).
set -eu
API="http://garage:3903/v2"
AUTH="Authorization: Bearer ${GARAGE_ADMIN_TOKEN}"
call() { curl -fsS -H "$AUTH" -H "Content-Type: application/json" "$@"; }

until call "$API/GetClusterHealth" >/dev/null 2>&1; do sleep 1; done
NODE=$(call "$API/GetClusterStatus" | jq -r '.nodes[0].id')
if [ "$(call "$API/GetClusterLayout" | jq '.roles | length')" = "0" ]; then
  call -X POST "$API/UpdateClusterLayout" \
    -d "{\"roles\":[{\"id\":\"$NODE\",\"zone\":\"dc1\",\"capacity\":10000000000,\"tags\":[]}]}" >/dev/null
  VERSION=$(call "$API/GetClusterLayout" | jq '.version + 1')
  call -X POST "$API/ApplyClusterLayout" -d "{\"version\":$VERSION}" >/dev/null
fi
call -X POST "$API/ImportKey" \
  -d "{\"accessKeyId\":\"${S3_ACCESS_KEY}\",\"secretAccessKey\":\"${S3_SECRET_KEY}\",\"name\":\"intranet-dev\"}" >/dev/null 2>&1 || true
for b in $S3_BUCKETS; do
  call -X POST "$API/CreateBucket" -d "{\"globalAlias\":\"$b\"}" >/dev/null 2>&1 || true
  ID=$(call "$API/GetBucketInfo?globalAlias=$b" | jq -r '.id')
  call -X POST "$API/AllowBucketKey" -d "{\"bucketId\":\"$ID\",\"accessKeyId\":\"${S3_ACCESS_KEY}\",\"permissions\":{\"read\":true,\"write\":true,\"owner\":true}}" >/dev/null
done
echo "garage ready"

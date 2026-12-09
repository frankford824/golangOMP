#!/usr/bin/env bash
# Build the three Go services exposed at the OA hostname.
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd)
destination=${1:?usage: bash deploy/oa-live/build-backend.sh NEW_OUTPUT_DIRECTORY}
destination=$(realpath -m -- "$destination")
if [[ -e "$destination" || -L "$destination" ]]; then
  echo "Output directory already exists: $destination" >&2
  exit 1
fi
parent=$(dirname "$destination")
mkdir -p -- "$parent"
stage=$(mktemp -d "$parent/.oa-backend.XXXXXXXX")
trap 'rm -rf -- "$stage"' EXIT
cd "$root"
export CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOWORK=off
case ${2:-all} in
  office) bins=(oa-extension);;
  im) bins=(oa-im oa-workflow);;
  all) bins=(oa-extension oa-im oa-workflow);;
  *) echo "Expected office, im or all" >&2; exit 2;;
esac
for bin in "${bins[@]}"; do
  pkg="./cmd/$bin"
  if [[ "$bin" == oa-workflow ]]; then pkg=./cmd/server; fi
  go build -trimpath -buildvcs=false -o "$stage/$bin" "$pkg"
done
(cd "$stage" && sha256sum "${bins[@]}" > SHA256SUMS)
chmod 755 "$stage"
mv -T -- "$stage" "$destination"
printf 'OA backend binaries: %s\n' "$destination"

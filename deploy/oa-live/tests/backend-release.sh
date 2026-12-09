#!/usr/bin/env bash
# Exercises the host deploy/rollback path without SSH, sudo, the network or a database.
set -euo pipefail
helper=$(cd "$(dirname "$0")/.." && pwd)/switch-backend.sh
tmp=$(mktemp -d)
upload=$(mktemp -d /tmp/oaback.XXXXXXXX)
trap 'rm -rf -- "$tmp" "$upload"' EXIT
export OABACK_RUNTIME_ROOT="$tmp" PATH="$tmp/bin:$PATH"
mkdir -p "$tmp/bin" "$tmp/run/lock"
for name in yongbo-oa-live yongbo-oa-im; do
  base="$tmp/srv/$name"
  mkdir -p "$base/releases/initial"
  ln -s "$base/releases/initial" "$base/current"
done
office="$tmp/srv/yongbo-oa-live/current"
im="$tmp/srv/yongbo-oa-im/current"
mkdir -p "$office/web" "$im/config"
echo web > "$office/web/index.html"
echo settings > "$im/config/workflow"
for file in "$office/oa-extension" "$im/oa-im" "$im/oa-workflow" "$im/centrifugo"; do
  echo initial > "$file"; chmod +x "$file"
done
cat >"$tmp/bin/systemctl" <<'SH'
#!/usr/bin/env bash
case "$1" in
  restart) echo "$2" >>"$OABACK_RUNTIME_ROOT/restarts";;
  is-active) exit 0;;
  *) exit 1;;
esac
SH
cat >"$tmp/bin/curl" <<'SH'
#!/usr/bin/env bash
case "${!#}" in
  *18095*) file=yongbo-oa-live/current/oa-extension;;
  *18195*) file=yongbo-oa-im/current/oa-im;;
  *18198*) file=yongbo-oa-im/current/oa-workflow;;
  *) exit 1;;
esac
! grep -qx broken "$OABACK_RUNTIME_ROOT/srv/$file"
SH
printf '#!/bin/sh\nexit 0\n' >"$tmp/bin/sleep"
chmod +x "$tmp/bin/"*
rev=0123456789012345678901234567890123456789
deploy() {
  local group=$1; shift
  local link="$office"
  if [[ "$group" == im ]]; then link="$im"; fi
  (cd "$upload"; sha256sum "$@" >SHA256SUMS)
  bash "$helper" deploy "$group" "$rev" "$upload" "$(sha256sum "$upload/SHA256SUMS" | cut -d' ' -f1)" "$(basename "$(readlink -f "$link")")"
}
echo office2 > "$upload/oa-extension"
deploy office oa-extension
[[ $(cat "$office/oa-extension") == office2 && $(cat "$office/web/index.html") == web ]]
[[ $(cat "$tmp/restarts") == yongbo-oa-live ]]
deploy office oa-extension
[[ $(wc -l < "$tmp/restarts") == 1 ]]
echo im2 >"$upload/oa-im"; echo initial >"$upload/oa-workflow"
deploy im oa-im oa-workflow
[[ $(cat "$im/oa-im") == im2 && $(tail -1 "$tmp/restarts") == yongbo-oa-im ]]
[[ $(wc -l < "$tmp/restarts") == 2 && $(cat "$im/centrifugo") == initial && $(cat "$im/config/workflow") == settings ]]
before=$(readlink -f "$im")
echo im3 >"$upload/oa-im"; echo broken >"$upload/oa-workflow"
if deploy im oa-im oa-workflow; then echo 'Expected readiness failure' >&2; exit 1; fi
[[ $(readlink -f "$im") == "$before" && $(cat "$im/oa-im") == im2 && $(cat "$im/oa-workflow") == initial ]]
if bash "$helper" deploy im "$rev" "$upload" "$(printf '0%.0s' {1..64})"; then exit 1; fi
[[ $(readlink -f "$im") == "$before" ]]
if bash "$helper" deploy im "$rev" "$upload" "$(sha256sum "$upload/SHA256SUMS" | cut -d' ' -f1)" stale; then exit 1; fi
[[ $(readlink -f "$im") == "$before" ]]
bash "$helper" rollback office
[[ $(cat "$office/oa-extension") == initial && $(cat "$im/oa-im") == im2 ]]
bash "$helper" rollback im
[[ $(cat "$im/oa-im") == initial && $(cat "$im/oa-workflow") == initial ]]
bash "$helper" status office
bash "$helper" status im
echo 'PASS release switch, no-op, changed services, manifest rejection, failed startup and rollback'

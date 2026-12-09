#!/usr/bin/env bash
# Host half of ./oa. Existing releases provide the web assets, gateway and runtime config.
set -euo pipefail
action=${1:?action}
unit=${2:?unit}
# Local release tests exercise identical link operations below a temporary root.
runtime=${OABACK_RUNTIME_ROOT:-}
case "$unit" in
  office)
    base="$runtime"/srv/yongbo-oa-live
    lock="$runtime"/run/lock/yongbo-oa-live-deploy.lock
    bins=(oa-extension)
    services=(yongbo-oa-live)
    urls=(http://127.0.0.1:18095/oa-api/health)
    ;;
  im)
    base="$runtime"/srv/yongbo-oa-im
    lock="$runtime"/run/lock/yongbo-oa-im-deploy.lock
    bins=(oa-im oa-workflow)
    services=(yongbo-oa-im yongbo-oa-im-workflow)
    urls=(http://127.0.0.1:18195/ready http://127.0.0.1:18198/ready)
    ;;
  *) exit 2;;
esac
exec 9>"$lock"
flock -w 60 9
prior=$(realpath -e "$base/current")
[[ -L "$base/current" && $(dirname "$prior") == "$base/releases" ]]
if [[ "$action" == prepare ]]; then
  printf '%s %s\n' "$(mktemp -d /tmp/oaback.XXXXXXXX)" "$(basename "$prior")"
  exit 0
fi
healthy() {
  systemctl is-active --quiet "${services[$1]}" &&
    curl --fail --silent --show-error --max-time 2 "${urls[$1]}" >/dev/null 2>&1
}
if [[ "$action" == status ]]; then
  echo "current=$prior"
  [[ ! -f "$prior/OABACK_COMMIT" ]] || cat "$prior/OABACK_COMMIT"
  [[ ! -f "$prior/OABACK_PARENT" ]] || echo "rollback=$(cat "$prior/OABACK_PARENT")"
  for i in "${!bins[@]}"; do
    if healthy "$i"; then echo "${services[i]} ready"; else echo "${services[i]} unavailable"; exit 1; fi
  done
  exit 0
fi
changed=()
case "$action" in
  deploy)
    rev=${3:?commit}; src=${4:?upload directory}; checksum=${5:?manifest digest}
    [[ "$rev" =~ ^[a-f0-9]{40}$ && "$src" =~ ^/tmp/oaback\.[a-zA-Z0-9]+$ && "$checksum" =~ ^[a-f0-9]{64}$ ]]
    (cd "$src"; echo "$checksum  SHA256SUMS" | sha256sum -c -; sha256sum -c SHA256SUMS)
    for i in "${!bins[@]}"; do
      test -s "$src/${bins[i]}"
      cmp -s "$prior/${bins[i]}" "$src/${bins[i]}" || changed+=("$i")
    done
    if (( ${#changed[@]} == 0 )); then
      for i in "${!bins[@]}"; do healthy "$i"; done
      echo "$unit already serves these binaries ($prior)"; exit 0
    fi
    [[ ${6:?expected live release} == "$(basename "$prior")" ]] || {
      echo "Concurrent release detected; run ./oa deploy $unit again to publish the latest commit." >&2; exit 1
    }
    stage=$(mktemp -d "$base/releases/.prepare.XXXXXXXX")
    trap 'rm -rf -- "$stage"' EXIT
    next="$base/releases/oa-${rev:0:12}-${stage##*.}"
    cp -a --reflink=auto "$prior/." "$stage/"
    for i in "${changed[@]}"; do install -m755 "$src/${bins[i]}" "$stage/${bins[i]}"; done
    printf '%s\n' "$(basename "$prior")" >"$stage/OABACK_PARENT"
    printf '%s\n' "$rev" >"$stage/OABACK_COMMIT"
    cp "$src/SHA256SUMS" "$stage/OABACK_SHA256SUMS"
    (cd "$stage"; sha256sum -c OABACK_SHA256SUMS)
    chmod --reference="$prior" "$stage"
    mv -T -- "$stage" "$next"
    ;;
  rollback)
    [[ -f "$prior/OABACK_PARENT" ]] || { echo "No earlier ./oa release recorded for $unit" >&2; exit 1; }
    parent=$(cat "$prior/OABACK_PARENT")
    [[ "$parent" == "$(basename "$parent")" ]]
    next=$(realpath -e "$base/releases/$parent")
    [[ $(dirname "$next") == "$base/releases" && "$next" != "$prior" ]]
    for i in "${!bins[@]}"; do
      test -x "$next/${bins[i]}"
      cmp -s "$prior/${bins[i]}" "$next/${bins[i]}" || changed+=("$i")
    done
    ;;
  *) exit 2;;
esac
select_release() {
  ln -sfn "$1" "$base/current.next.$$"
  mv -Tf "$base/current.next.$$" "$base/current"
}
restart_and_check() {
  local i attempt
  for i in "${changed[@]}"; do systemctl restart "${services[i]}" || return 1; done
  for i in "${!bins[@]}"; do
    for attempt in {1..20}; do healthy "$i" && break; sleep 1; done
    healthy "$i" || { echo "${services[i]} failed readiness" >&2; return 1; }
  done
}
restore() {
  trap - ERR INT TERM HUP
  select_release "$prior"
  if restart_and_check; then echo "Restored $prior" >&2; else echo "Recovery failed: inspect systemd journal" >&2; fi
  exit 1
}
trap restore ERR INT TERM HUP
select_release "$next"
restart_and_check
trap - ERR INT TERM HUP
printf '%s %s %s -> %s\n' "$(date -Is)" "$action" "$prior" "$next" | tee -a "$base/oaback-releases.log"

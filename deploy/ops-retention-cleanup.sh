#!/usr/bin/env bash
set -euo pipefail
umask 077
base=/root/ecommerce_ai
policy="$base/ops/retention/retention.py"
if [[ ! -f "$policy" ]]; then
  policy="$(cd "$(dirname "$0")" && pwd)/retention.py"
fi
# A backup can take several minutes. The nightly job can wait; deployments
# must fail fast if another writer currently owns the lock.
if [[ "$#" == 1 && "$1" == --apply ]]; then
  [[ ! -L "$base/run" && ! -L "$base/run/ops-retention.lock" ]] || exit 1
  exec 9>>"$base/run/ops-retention.lock"
  flock -w 1800 9 || { logger -p daemon.err -t ecommerce-retention "Lock timeout"; exit 1; }
fi
if ! ionice -c3 nice -n 15 python3 -B "$policy" "$@"; then
  logger -p daemon.err -t ecommerce-retention "Retention failed; review the release and retention logs."
  exit 1
fi

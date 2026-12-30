# Sourced by release and backup entry points. Reuse fd 9 only if it points
# at the right lock, then actually acquire it (also for inherited descriptors).
retention_lock() {
  local base="$1" scripts="$2" lock="$1/run/ops-retention.lock"
  [[ "$base" = /* && "$base" != / && "$(realpath -m "$base")" = "$base" ]] || {
    echo "Unsafe deployment base" >&2; return 1;
  }
  [[ ! -L "$base/run" && ! -L "$lock" ]] || { echo "Unsafe retention lock" >&2; return 1; }
  mkdir -p "$base/run"
  if [[ ! /proc/$$/fd/9 -ef "$lock" ]]; then
    exec 9>>"$lock"
  fi
  flock -n 9 || { echo "A release, backup or retention job is active" >&2; return 1; }
  # A server-installed policy takes precedence over release package options.
  RETENTION_POLICY="$base/ops/retention/retention.py"
  if [[ ! -f "$RETENTION_POLICY" ]]; then RETENTION_POLICY="$scripts/retention.py"; fi
  [[ -f "$RETENTION_POLICY" && ! -L "$RETENTION_POLICY" ]] || {
    echo "Missing retention policy" >&2; return 1;
  }
}

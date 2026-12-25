#!/bin/sh
set -eu

BASE_DIR="${BASE_DIR:-/var/www/elc-go}"
NETWORK="elc-go_default"
MIGRATE_IMAGE="migrate/migrate:v4.18.1"
MIGRATE_SSL="sslmode=disable"

if [ -z "${DATABASE_URL:-}" ]; then
  echo "migrate-all: DATABASE_URL not set" >&2
  exit 1
fi

# Order comes from scripts/migrate-order.txt (elc-go#19); a line is `module` (up) or `module@N`
# (goto N). A checkout without it (or without the helper) falls back to alphabetical order with a
# warning, so a deploy never breaks on this alone; production already has every table, so the
# order only matters on an empty database.
if [ -x "$BASE_DIR/scripts/migrate-modules.sh" ] && steps=$("$BASE_DIR/scripts/migrate-modules.sh" "$BASE_DIR"); then
  :
else
  echo "migrate-all: WARNING: no usable scripts/migrate-order.txt, using alphabetical order" >&2
  steps=$(for d in "$BASE_DIR"/internal/*/migrations; do basename "$(dirname "$d")"; done)
fi

for step in $steps; do
  mod=${step%@*}
  dir="$BASE_DIR/internal/$mod/migrations"
  table="schema_migrations_$(echo "$mod" | tr '-' '_')"
  db="${DATABASE_URL}?x-migrations-table=${table}&${MIGRATE_SSL}"
  run_migrate() { docker run --rm --network "$NETWORK" -v "$dir":/migrations "$MIGRATE_IMAGE" -path=/migrations -database "$db" "$@"; }
  if [ "$mod" = "$step" ]; then
    cmd=up
  else
    # `goto N` from a higher version would run DOWN migrations (data loss): only go forward.
    want=${step#*@}
    cur=$(run_migrate version 2>&1 | awk '{print $1}') || cur=0
    case $cur in '' | *[!0-9]*) cur=0 ;; esac
    if [ "$cur" -ge "$want" ]; then
      echo "migrate-all: $step (already at $cur, skipped: goto would go down)"
      continue
    fi
    cmd="goto $want"
  fi
  echo "migrate-all: $step"
  run_migrate $cmd
done

echo "migrate-all: done"

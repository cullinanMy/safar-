#!/usr/bin/env bash
# Migratsiyalarni tartib bilan qo'llaydi; qo'llanganlari schema_migrations jadvalida.
# Har bir fayl bitta tranzaksiyada: yarim qolmaydi.
set -euo pipefail
export PGHOST=postgres PGUSER=safar PGDATABASE=safar
until pg_isready -q; do sleep 1; done
psql -q -v ON_ERROR_STOP=1 -c "CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now());"
applied=0
for f in $(ls /migrations/*.sql | sort); do
  v=$(basename "$f" .sql)
  if [ "$(psql -tAq -c "SELECT 1 FROM schema_migrations WHERE version='$v'")" = "1" ]; then
    continue
  fi
  echo "migrate: $v"
  psql -q -v ON_ERROR_STOP=1 --single-transaction -f "$f" -c "INSERT INTO schema_migrations(version) VALUES ('$v')"
  applied=$((applied+1))
done
echo "migrate: tayyor ($applied ta yangi)"

#!/bin/bash
# Backup: pg_dump via server-image binary + live metrics snapshot.
set -euo pipefail
BASE="${BASE_URL:-http://localhost:8090}"
if [ -n "${DATABASE_URL:-}" ]; then
  PGSRV="${PG_CONTAINER:-atlas-pg}"
  docker exec -e PGPASSWORD=atlas_dev_only "$PGSRV" pg_dump -U atlas -d atlasdb -Fc -f /tmp/atlas-pg.dump 2>/dev/null || colima ssh -- docker exec -e PGPASSWORD=atlas_dev_only "$PGSRV" pg_dump -U atlas -d atlasdb -Fc -f /tmp/atlas-pg.dump
  echo BACKUP_PG_OK
fi
curl -sf "$BASE/metrics" | tee /tmp/atlas-metrics.json; echo
echo BACKUP_OK

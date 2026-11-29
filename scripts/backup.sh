#!/bin/bash
# Backup: pg_dump via server-image binary (version-matched), plus live metrics snapshot.
set -euo pipefail
BASE="${BASE_URL:-http://localhost:8090}"
if [ -n "${DATABASE_URL:-}" ]; then
  PGSRV="${PG_CONTAINER:-atlas-pg}"
  docker exec -e PGPASSWORD=atlas_dev_only "$PGSRV" pg_dump -U atlas -d atlasdb -Fc -f /tmp/atlas-pg.dump
  docker cp "$PGSRV:/tmp/atlas-pg.dump" /tmp/atlas-pg.dump
  echo "pg_dump: $(wc -c < /tmp/atlas-pg.dump) bytes"
  docker exec "$PGSRV" pg_restore --list /tmp/atlas-pg.dump | grep -cE "TABLE|INDEX"
fi
curl -sf "$BASE/metrics" | tee /tmp/atlas-metrics.json; echo
echo BACKUP_OK

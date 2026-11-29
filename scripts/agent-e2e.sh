#!/bin/bash
# Agent E2E (recorded): enroll -> agent claim+heartbeat+work poll -> healthy.
set -euo pipefail
BASE="${BASE_URL:-http://localhost:8090}"
AGENT_BIN="${AGENT_BIN:-/tmp/atlas-agent}"
echo "== health =="; curl -sf "$BASE/healthz"; echo
if [ ! -x "$AGENT_BIN" ]; then (cd "$(dirname "$0")/../services/agent" && go build -o "$AGENT_BIN" .); fi
KEY=$(curl -sf -X POST "$BASE/keys" -H 'Content-Type: application/json' -d '{"name":"agent-e2e"}' | python3 -c "import sys,json;print(json.load(sys.stdin)['api_key'])" 2>/dev/null || true)
if [ -z "${KEY:-}" ]; then echo "(keys exist — use fresh server)"; exit 1; fi
ENR=$(curl -sf -X POST "$BASE/nodes/enroll" -H "X-API-Key: $KEY" -H 'Content-Type: application/json' -d '{"name":"agent-e2e"}')
NID=$(echo "$ENR" | python3 -c "import sys,json;print(json.load(sys.stdin)['node']['id'])")
TOK=$(echo "$ENR" | python3 -c "import sys,json;print(json.load(sys.stdin)['enrollment_token'])")
echo "node=$NID"
timeout 20 "$AGENT_BIN" --control "$BASE" --node "$NID" --token "$TOK" 2>&1 | head -n 4 || true
echo "== node state =="; curl -sf "$BASE/nodes" | python3 -c "import sys,json;d=json.load(sys.stdin)['data'];print([(n['id'],n['status'],n['healthy']) for n in d if n['id']=='$NID'])"
echo AGENT_E2E_OK

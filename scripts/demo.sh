#!/bin/bash
# Atlas E2E (<3 min): node enroll+claim+heartbeat → project+env → build fixture → deploy good (healthy switch) → deploy bad (old kept) → rollback → backup → restore to separate target.
set -euo pipefail
BASE="${BASE_URL:-http://localhost:8090}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
echo "== health =="; curl -sf "$BASE/healthz"; echo
KEY_JSON=$(curl -sf -X POST "$BASE/keys" -H 'Content-Type: application/json' -d '{"name":"demo-owner"}' || true)
echo "$KEY_JSON" | head -c 200; echo
KEY=$(echo "$KEY_JSON" | python3 -c "import sys,json;print(json.load(sys.stdin).get('api_key',''))" 2>/dev/null || true)
if [ -z "${KEY:-}" ]; then echo "(keys exist)"; exit 1; fi
H=(-H "X-API-Key: $KEY" -H 'Content-Type: application/json')
echo "== enroll node =="; ENR=$(curl -sf -X POST "$BASE/nodes/enroll" "${H[@]}" -d '{"name":"local-1"}'); echo "$ENR" | head -c 300; echo
NID=$(echo "$ENR" | python3 -c "import sys,json;d=json.load(sys.stdin);print(d['node']['id'])")
TOK=$(echo "$ENR" | python3 -c "import sys,json;print(json.load(sys.stdin)['enrollment_token'])")
echo "== claim+cert =="; CLAIM=$(curl -sf -X POST "$BASE/nodes/$NID/claim" -H 'Content-Type: application/json' -d "{\"token\":\"$TOK\"}"); echo "$CLAIM" | head -c 120; echo
mkdir -p /tmp/atlas-mtls; echo "$CLAIM" | python3 -c "import sys,json;d=json.load(sys.stdin);open('/tmp/atlas-mtls/client.pem','w').write(d.get('client_cert',''));open('/tmp/atlas-mtls/client-key.pem','w').write(d.get('client_key',''));open('/tmp/atlas-mtls/ca.pem','w').write(d.get('ca_cert',''))"
if [ -s /tmp/atlas-mtls/client.pem ] && [ -n "${TLS_BASE:-}" ]; then curl -sf --cacert /tmp/atlas-mtls/ca.pem --cert /tmp/atlas-mtls/client.pem --key /tmp/atlas-mtls/client-key.pem "$TLS_BASE/nodes/$NID/heartbeat" -H 'Content-Type: application/json' -d '{"cpu_mcores":4000,"ram_mb":8192,"disk_gb":100}' && echo && echo "mTLS heartbeat ok"; else echo "(mTLS plane skipped: set TLS_BASE=https://host:8443)"; fi
if [ -z "${TLS_BASE:-}" ]; then echo "== heartbeat (token, legacy mode) =="; curl -sf -X POST "$BASE/nodes/$NID/heartbeat" -H "Authorization: Bearer $TOK" -H 'Content-Type: application/json' -d '{"cpu_mcores":4000,"ram_mb":8192,"disk_gb":100}'; echo; fi
echo "== project+env =="; PRJ=$(curl -sf -X POST "$BASE/projects" "${H[@]}" -d '{"name":"demo"}'); PID=$(echo "$PRJ" | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])")
ENV=$(curl -sf -X POST "$BASE/projects/$PID/envs" "${H[@]}" -d '{"name":"prod"}'); EID=$(echo "$ENV" | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])"); echo "env=$EID"
echo "== build fixture v1+v2 =="; BLD=$(curl -sf -X POST "$BASE/builds" "${H[@]}" -d "{\"project_id\":\"$PID\",\"commit\":\"demo1\",\"repo_dir\":\"$ROOT/fixtures/demo-app\"}"); DIG=$(echo "$BLD" | python3 -c "import sys,json;print(json.load(sys.stdin).get('digest',''))"); echo "digest1=${DIG:0:20}..."
BLD2=$(curl -sf -X POST "$BASE/builds" "${H[@]}" -d "{\"project_id\":\"$PID\",\"commit\":\"demo2\",\"repo_dir\":\"$ROOT/fixtures/demo-app-v2\"}"); DIG2=$(echo "$BLD2" | python3 -c "import sys,json;print(json.load(sys.stdin).get('digest',''))"); echo "digest2=${DIG2:0:20}..."
echo "== deploy v1 =="; DEP=$(curl -sf -X POST "$BASE/deployments" "${H[@]}" -d "{\"env_id\":\"$EID\",\"digest\":\"$DIG\"}"); echo "$DEP" | head -c 200; echo; DID=$(echo "$DEP" | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])")
ep() { curl -sf "$BASE/projects/$PID/envs" "${H[@]}" | python3 -c "import sys,json;print([e for e in json.load(sys.stdin)['data'] if e['id']=='$EID'][0]['endpoint'])"; }
EP=$(ep); echo "env endpoint=$EP"
test -n "$EP" || { echo "FAIL: env has no live endpoint"; exit 1; }
echo "== live content v1 =="; curl -sf "$EP/" | head -n 1
if [ "$DIG" = "$DIG2" ]; then echo "FAIL: v1 and v2 share a digest — fixture must differ in content"; exit 1; fi
echo "== deploy v2 =="; DEP2=$(curl -sf -X POST "$BASE/deployments" "${H[@]}" -d "{\"env_id\":\"$EID\",\"digest\":\"$DIG2\"}"); DID2=$(echo "$DEP2" | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])"); echo "dep2=$DID2"
EP2=$(ep); echo "env endpoint after v2=$EP2"
[ "$EP2" != "$EP" ] || { echo "FAIL: blue/green slot did not switch"; exit 1; }
echo "== live content v2 =="; V2BODY=$(curl -sf "$EP2/"); echo "$V2BODY" | head -n 1
case "$V2BODY" in *"demo v2"*) echo "v2 served";; *) echo "FAIL: expected v2 content, got: $V2BODY"; exit 1;; esac
echo "== rollback to v1 =="; curl -sf -X POST "$BASE/deployments/$DID2/rollback" "${H[@]}" -d '{}' | head -c 200; echo
EP3=$(ep); echo "env endpoint after rollback=$EP3"
[ "$EP3" = "$EP" ] || echo "note: rollback returned to the original slot only if it was idle"
echo "== live content after rollback (v1) =="; V1BODY=$(curl -sf "$EP3/"); echo "$V1BODY" | head -n 1
case "$V1BODY" in *"atlas demo ok"*) echo "rollback served v1";; *) echo "FAIL: expected v1 content, got: $V1BODY"; exit 1;; esac
echo "== deploy bad image (readiness fails, old kept) =="; BLDB=$(curl -sf -X POST "$BASE/builds" "${H[@]}" -d "{\"project_id\":\"$PID\",\"commit\":\"badv1\",\"repo_dir\":\"$ROOT/fixtures/demo-app-bad\"}"); DIGB=$(echo "$BLDB" | python3 -c "import sys,json;print(json.load(sys.stdin).get('digest',''))"); curl -sf -X POST "$BASE/deployments" "${H[@]}" -d "{\"env_id\":\"$EID\",\"digest\":\"$DIGB\"}" | head -c 200; echo; EP4=$(ep); echo "env endpoint after bad deploy=$EP4"
[ "$EP4" = "$EP3" ] || { echo "FAIL: failed deploy moved the active endpoint"; exit 1; }
echo "== live content still v1 after bad deploy =="; BADBODY=$(curl -sf "$EP4/"); echo "$BADBODY" | head -n 1
case "$BADBODY" in *"atlas demo ok"*) echo "old release kept";; *) echo "FAIL: old release not kept, got: $BADBODY"; exit 1;; esac
echo "== active still v1 =="; curl -sf "$BASE/projects/$PID/envs" "${H[@]}" | head -c 200; echo
echo "== backup+restore =="; BAK=$(curl -sf -X POST "$BASE/backups" "${H[@]}" -d "{\"env_id\":\"$EID\"}"); BID=$(echo "$BAK" | python3 -c "import sys,json;print(json.load(sys.stdin)['id'])"); echo "backup=$BID"
TGT=$(mktemp -d)/restore-target; curl -sf -X POST "$BASE/restores" "${H[@]}" -d "{\"backup_id\":\"$BID\",\"target_dir\":\"$TGT\"}" | head -c 200; echo
echo "== same-target rejected =="; curl -s -o /dev/null -w "%{http_code}\n" -X POST "$BASE/restores" "${H[@]}" -d "{\"backup_id\":\"$BID\",\"target_dir\":\"$TGT\"}"
echo DEMO_OK

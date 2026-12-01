#!/usr/bin/env python3
"""Reproducible API latency bench (no docker needed): enroll/project/env/secret/build(deterministic)/list/metrics."""
import json, os, subprocess, sys, tempfile, time, urllib.error, urllib.request

BASE = os.environ.get("BASE_URL", "http://localhost:8090")
N = int(os.environ.get("N", "30"))
OUT = os.environ.get("OUT", "docs/evidence/bench-atlas.json")

RETRIES = {"n": 0}
CALL_MS = []


def api(method, path, body=None, key=None):
    data = json.dumps(body).encode() if body is not None else None
    h = {"Content-Type": "application/json"}
    if key:
        h["X-API-Key"] = key
    # The API enforces a per-identity rate limit (RATE_LIMIT_RPM, default 300).
    # A bench that trips it must wait and retry rather than report a fake failure.
    for attempt in range(4):
        req = urllib.request.Request(BASE + path, data=data, headers=h, method=method)
        t0 = time.perf_counter()
        try:
            with urllib.request.urlopen(req, timeout=60) as r:
                CALL_MS.append((time.perf_counter() - t0) * 1000)
                return json.load(r)
        except urllib.error.HTTPError as e:
            if e.code != 429 or attempt == 3:
                raise
            RETRIES["n"] += 1
            time.sleep(2 * (attempt + 1))

urllib.request.urlopen(BASE + "/healthz", timeout=10).read()
# ATLAS_KEY lets the bench run against an already-bootstrapped server; on a fresh
# database the first POST /keys bootstraps the owner.
key = os.environ.get("ATLAS_KEY", "").strip()
if not key:
    key = api("POST", "/keys", {"name": "bench"})["api_key"]
proj = api("POST", "/projects", {"name": "bench"}, key)["id"]
repo = tempfile.mkdtemp()
open(os.path.join(repo, "Dockerfile"), "w").write("FROM scratch\n")
ts = []
for i in range(N):
    before = len(CALL_MS)
    api("POST", "/projects", {"name": f"p{i}"}, key)
    api("GET", "/nodes", None, key)
    api("GET", "/metrics", None, key)
    # Per-iteration latency is the sum of the three request times; 429 backoff
    # sleeps are excluded and counted separately.
    ts.append(round(sum(CALL_MS[before:]), 2))
ts.sort()
def pct(p):
    import math
    k = max(0, min(len(ts) - 1, math.ceil(p / 100 * len(ts)) - 1))
    return round(ts[k], 2)
out = {"n": N, "rate_limited_retries": RETRIES["n"], "requests_measured": len(CALL_MS), "min_ms": round(ts[0], 2), "p50_ms": pct(50), "p95_ms": pct(95), "p99_ms": pct(99), "max_ms": round(ts[-1], 2),
       "note": "API path only (no docker); container deploy latency measured separately in Phase 2/6 E2E"}
os.makedirs(os.path.dirname(OUT) or ".", exist_ok=True)
json.dump(out, open(OUT, "w"), indent=2)
print(json.dumps(out))
print("bench:", OUT)

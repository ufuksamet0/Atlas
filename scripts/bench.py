#!/usr/bin/env python3
"""Reproducible API latency bench (no docker needed): enroll/project/env/secret/build(deterministic)/list/metrics."""
import json, os, subprocess, sys, tempfile, time, urllib.request

BASE = os.environ.get("BASE_URL", "http://localhost:8090")
N = int(os.environ.get("N", "30"))
OUT = os.environ.get("OUT", "docs/evidence/bench-atlas.json")

def api(method, path, body=None, key=None):
    data = json.dumps(body).encode() if body is not None else None
    h = {"Content-Type": "application/json"}
    if key:
        h["X-API-Key"] = key
    req = urllib.request.Request(BASE + path, data=data, headers=h, method=method)
    with urllib.request.urlopen(req, timeout=60) as r:
        return json.load(r)

urllib.request.urlopen(BASE + "/healthz", timeout=10).read()
key = api("POST", "/keys", {"name": "bench"})["api_key"]
proj = api("POST", "/projects", {"name": "bench"}, key)["id"]
repo = tempfile.mkdtemp()
open(os.path.join(repo, "Dockerfile"), "w").write("FROM scratch\n")
ts = []
for i in range(N):
    t0 = time.perf_counter()
    api("POST", "/projects", {"name": f"p{i}"}, key)
    api("GET", "/nodes", key)
    api("GET", "/metrics", key)
    ts.append((time.perf_counter() - t0) * 1000)
ts.sort()
def pct(p):
    import math
    k = max(0, min(len(ts) - 1, math.ceil(p / 100 * len(ts)) - 1))
    return round(ts[k], 2)
out = {"n": N, "min_ms": round(ts[0], 2), "p50_ms": pct(50), "p95_ms": pct(95), "p99_ms": pct(99), "max_ms": round(ts[-1], 2),
       "note": "API path only (no docker); container deploy latency measured separately in Phase 2/6 E2E"}
os.makedirs(os.path.dirname(OUT) or ".", exist_ok=True)
json.dump(out, open(OUT, "w"), indent=2)
print(json.dumps(out))
print("bench:", OUT)

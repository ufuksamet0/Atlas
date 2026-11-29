#!/usr/bin/env python3
"""3-node scheduling bench (real docker via DOCKER_BIN).

Phases
  A  enroll 3 nodes (2 vCPU / 2 GB each) and heartbeat them
  B  build the fixture with the docker backend (real image id digest)
  C  6 rolling deploys into one env -> no capacity leak (reserved stays 1x)
  D  6 fresh envs -> scheduler spreads across nodes
  E  keep deploying until capacity is exhausted -> explicit 422 rejection

Asserts are hard: any invariant violation exits non-zero.
"""
import json, os, shlex, subprocess, sys, time, urllib.request, urllib.error

BASE = os.environ.get("BASE_URL", "http://localhost:8090")
OUT = os.environ.get("OUT", "docs/evidence/bench-nodes.json")
REPO = os.environ.get("REPO", os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "fixtures", "demo-app"))
NEED_CPU, NEED_RAM = 500, 512
NODE_CPU, NODE_RAM = 2000, 2048


def api(method, path, body=None, key=None, token=None):
    data = json.dumps(body).encode() if body is not None else None
    h = {"Content-Type": "application/json"}
    if key:
        h["X-API-Key"] = key
    if token:
        h["Authorization"] = "Bearer " + token
    req = urllib.request.Request(BASE + path, data=data, headers=h, method=method)
    try:
        with urllib.request.urlopen(req, timeout=180) as r:
            raw = r.read()
            return (json.loads(raw) if raw else {}), r.status
    except urllib.error.HTTPError as e:
        raw = e.read()
        try:
            return json.loads(raw), e.code
        except Exception:
            return {"raw": raw.decode("utf-8", "replace")}, e.code


def check(cond, msg):
    if not cond:
        print("FAIL:", msg)
        sys.exit(1)


def cleanup_containers():
    """Remove atlas env containers left by earlier runs so ports are free."""
    bin_ = shlex.split(os.environ.get("DOCKER_BIN", "docker"))
    ps = subprocess.run(bin_ + ["ps", "-aq", "--filter", "name=atlas-env-"], capture_output=True, text=True)
    ids = ps.stdout.split()
    if ids:
        subprocess.run(bin_ + ["rm", "-f"] + ids, capture_output=True, text=True)
    return len(ids)


urllib.request.urlopen(BASE + "/healthz", timeout=10).read()
cleaned = cleanup_containers()
key = api("POST", "/keys", {"name": "bench3"})[0]["api_key"]

# ---- A: nodes ---------------------------------------------------------------
nodes, toks = [], {}
for i in range(3):
    enr, code = api("POST", "/nodes/enroll", {"name": f"bench-n{i}"}, key)
    check(code in (200, 201), f"enroll n{i}: {code} {enr}")
    nid = enr["node"]["id"]
    toks[nid] = enr["enrollment_token"]
    _, c = api("POST", f"/nodes/{nid}/claim", {"token": enr["enrollment_token"]})
    check(c == 200, f"claim n{i}: {c}")
    nodes.append(nid)


def heartbeat_all():
    for nid in nodes:
        _, c = api("POST", f"/nodes/{nid}/heartbeat",
                   {"cpu_mcores": NODE_CPU, "ram_mb": NODE_RAM, "disk_gb": 100},
                   token=toks[nid])
        check(c == 200, f"heartbeat {nid}: {c}")


def reserved():
    data, _ = api("GET", "/nodes", key=key)
    return sum(n["reserved"]["ram_mb"] for n in data["data"])


heartbeat_all()

# ---- B: build ---------------------------------------------------------------
proj = api("POST", "/projects", {"name": "bench3"}, key)[0]["id"]
b, code = api("POST", "/builds", {"project_id": proj, "commit": "bench3", "repo_dir": REPO}, key)
check(code in (200, 201) and b.get("digest"), f"build: {code} {b}")
check(b.get("backend") == "docker", f"expected docker backend, got {b.get('backend')}")
digest = b["digest"]

# ---- C: rolling deploys, one env -------------------------------------------
env1 = api("POST", f"/projects/{proj}/envs", {"name": "prod"}, key)[0]["id"]
rolled, roll_wall, roll_times = 0, 0.0, []
for i in range(6):
    heartbeat_all()
    t0 = time.perf_counter()
    d, code = api("POST", "/deployments", {"env_id": env1, "digest": digest}, key)
    dt = (time.perf_counter() - t0) * 1000
    roll_wall += dt
    roll_times.append(round(dt, 1))
    check(code == 201 and d.get("status") == "succeeded", f"rolling deploy {i}: {code} {d}")
    rolled += 1
check(rolled == 6, "rolling deploys incomplete")
after_roll = reserved()
check(after_roll == NEED_RAM, f"capacity leak after rolling deploys: reserved={after_roll} expected={NEED_RAM}")

# ---- D: spread across nodes ------------------------------------------------
dist = {}
for i in range(6):
    heartbeat_all()
    env = api("POST", f"/projects/{proj}/envs", {"name": f"spread-{i}"}, key)[0]["id"]
    d, code = api("POST", "/deployments", {"env_id": env, "digest": digest}, key)
    check(code == 201 and d.get("status") == "succeeded", f"spread deploy {i}: {code} {d}")
    dist[d["node_id"]] = dist.get(d["node_id"], 0) + 1
check(len(dist) >= 2, f"scheduler did not spread: {dist}")

# ---- E: exhaustion ---------------------------------------------------------
capacity_deploys = len([1]) + 6  # env1 + spread envs
rejected, rej_body = 0, None
for i in range(12):
    heartbeat_all()
    env = api("POST", f"/projects/{proj}/envs", {"name": f"fill-{i}"}, key)[0]["id"]
    d, code = api("POST", "/deployments", {"env_id": env, "digest": digest}, key)
    if code == 422:
        rejected += 1
        rej_body = d
        break
    check(code == 201, f"fill deploy {i}: {code} {d}")
    capacity_deploys += 1
check(rejected == 1, f"expected an explicit 422 on exhaustion, got {rejected} ({rej_body})")

total_ram = 3 * NODE_RAM
max_fit = total_ram // NEED_RAM
def pct(vals, p):
    vals = sorted(vals)
    k = max(0, min(len(vals) - 1, -(-len(vals) * p // 100) - 1))
    return vals[k]


out = {
    "stale_containers_removed": cleaned,
    "build_backend": b.get("backend"),
    "digest": digest,
    "nodes": len(nodes),
    "node_capacity": {"cpu_mcores": NODE_CPU, "ram_mb": NODE_RAM},
    "rolling_deploys": rolled,
    "rolling_wall_ms": round(roll_wall, 1),
    "rolling_ms_each": roll_times,
    "rolling_p50_ms": pct(roll_times, 50),
    "rolling_p95_ms": pct(roll_times, 95),
    "rolling_reserved_ram_after": after_roll,
    "spread_distribution": dist,
    "scheduling_fits": capacity_deploys,
    "capacity_limit_expected": max_fit,
    "exhaustion_rejected": rejected,
    "exhaustion_error": rej_body,
    "note": "in-VM docker via DOCKER_BIN; real image-id digests; per-env lock serialises rollouts",
}
os.makedirs(os.path.dirname(OUT) or ".", exist_ok=True)
json.dump(out, open(OUT, "w"), indent=2)
print(json.dumps(out))
print("nodes bench:", OUT)

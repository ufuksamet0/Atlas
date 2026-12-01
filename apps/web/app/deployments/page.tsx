"use client";
import { useAccessKey } from "../_product/useAccessKey";
import { apiFetch } from "../_product/client";

import { useCallback, useEffect, useState } from "react";
import { API_BASE, shortDigest, when, type Deployment } from "../../lib/api";
import { Badge, Empty, ErrorPanel } from "../components/ui";

const KEY_STORE = "atlas.apiKey";

export default function DeploymentsPage() {
  const [key, setKey] = useAccessKey();
  const [rows, setRows] = useState<Deployment[] | null>(null);
  const [error, setError] = useState<{ status: number; detail: string } | null>(null);
  const [busy, setBusy] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);

  useEffect(() => {
    const saved = typeof window !== "undefined" ? sessionStorage.getItem(KEY_STORE) : null;
    if (saved) setKey(saved);
  }, []);

  const load = useCallback(async (k: string) => {
    if (!k) return;
    setError(null);
    const res = await apiFetch(`${API_BASE}/deployments?limit=50`, { headers: { "X-API-Key": k }, cache: "no-store" });
    if (!res.ok) {
      let detail = res.statusText;
      try {
        const body = await res.json();
        detail = body.detail || body.title || detail;
      } catch {
        /* keep statusText */
      }
      setRows(null);
      setError({ status: res.status, detail });
      return;
    }
    const body = (await res.json()) as { data: Deployment[] };
    setRows(body.data ?? []);
  }, []);

  useEffect(() => {
    if (key) {
      sessionStorage.setItem(KEY_STORE, key);
      void load(key);
    }
  }, [key, load]);

  async function rollback(d: Deployment) {
    if (!d.env_id) return;
    setBusy(d.id);
    setNotice(null);
    try {
      const res = await apiFetch(`${API_BASE}/deployments/${d.id}/rollback`, {
        method: "POST",
        headers: { "X-API-Key": key, "Content-Type": "application/json" },
        body: "{}",
      });
      const body = await res.json().catch(() => ({}));
      if (res.status === 201) {
        setNotice(`Rolled back ${d.env_id} to ${shortDigest(body.digest)} — readiness probe passed.`);
      } else if (res.status === 200 && body.status === "failed") {
        setNotice(`Rollback failed: ${body.failure ?? "readiness probe failed"} — previous release kept.`);
      } else {
        setNotice(`Rollback rejected (${res.status}): ${body.detail ?? body.title ?? "unknown error"}`);
      }
      await load(key);
    } finally {
      setBusy(null);
    }
  }

  return (
    <>
      <h1>Deployments</h1>
      <p className="lede">
        Every rollout starts the candidate in the idle blue/green slot and switches traffic only when the readiness
        probe answers. A failed candidate is discarded and the live release keeps serving.
      </p>

      <div className="field">
        <label htmlFor="apikey">API key (manage scope)</label>
        <input
          id="apikey"
          type="password"
          autoComplete="off"
          value={key}
          onChange={(e) => setKey(e.target.value.trim())}
          placeholder="at_…"
          aria-describedby="apikey-hint"
        />
        <p className="hint" id="apikey-hint">
          Kept in this tab&apos;s session storage only, never in a cookie or on disk. Bootstrap the first key with
          <span className="mono"> POST /keys</span>.
        </p>
      </div>

      {error && <ErrorPanel title={error.status === 401 ? "API key required" : "Could not load deployments"} detail={error.detail} />}
      {notice && <div className="panel" role="status">{notice}</div>}

      {!error && rows === null && <Empty>Enter an API key to load deployment history.</Empty>}
      {rows && rows.length === 0 && <Empty>No deployments yet. Build a digest and POST /deployments.</Empty>}

      {rows && rows.length > 0 && (
        <table>
          <caption>Newest first, limited to 50 rows.</caption>
          <thead>
            <tr>
              <th scope="col">Deployment</th>
              <th scope="col">Environment</th>
              <th scope="col">Digest</th>
              <th scope="col">Status</th>
              <th scope="col">When</th>
              <th scope="col"><span className="sr">Actions</span></th>
            </tr>
          </thead>
          <tbody>
            {rows.map((d) => (
              <tr key={d.id}>
                <td className="mono">{d.id}</td>
                <td className="mono">{d.env_id}</td>
                <td className="mono" title={d.digest}>{shortDigest(d.digest)}</td>
                <td>
                  <Badge value={d.status} />
                  {d.failure && <div className="hint">{d.failure}</div>}
                </td>
                <td className="mono">{when(d.created_at)}</td>
                <td>
                  <button className="btn" onClick={() => rollback(d)} disabled={busy === d.id}>
                    {busy === d.id ? "Rolling back…" : "Roll back"}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  );
}

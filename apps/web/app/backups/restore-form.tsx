"use client";
import { useAccessKey } from "../_product/useAccessKey";
import { apiFetch } from "../_product/client";

import { useState } from "react";
import { API_BASE } from "../../lib/api";

/** Restore needs a manage key and a fresh target directory; the API refuses an
 *  existing target so a restore can never overwrite a live deployment. */
export default function RestoreForm({ backupId }: { backupId: string }) {
  const [key, setKey] = useAccessKey();
  const [target, setTarget] = useState("");
  const [msg, setMsg] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setMsg(null);
    try {
      const res = await apiFetch(`${API_BASE}/restores`, {
        method: "POST",
        headers: { "X-API-Key": key, "Content-Type": "application/json" },
        body: JSON.stringify({ backup_id: backupId, target_dir: target }),
      });
      const body = await res.json().catch(() => ({}));
      if (res.ok) {
        setMsg(body.verified ? `Restored and verified at ${body.restored_to}.` : `Restored at ${body.restored_to} (not verified).`);
      } else {
        setMsg(`Rejected (${res.status}): ${body.detail ?? body.title ?? "unknown error"}`);
      }
    } catch (err) {
      setMsg(`Request failed: ${String(err)}`);
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="panel" onSubmit={submit} aria-labelledby="restore-h">
      <h2 id="restore-h" style={{ marginTop: 0 }}>Restore this backup</h2>
      <p className="hint" style={{ marginTop: 0 }}>
        Target must be a path that does not exist yet. The restore is verified before it is reported as complete.
      </p>
      <div className="field">
        <label htmlFor="rkey">API key (manage scope)</label>
        <input id="rkey" type="password" autoComplete="off" value={key} onChange={(e) => setKey(e.target.value.trim())} required />
      </div>
      <div className="field">
        <label htmlFor="rtarget">Target directory</label>
        <input id="rtarget" value={target} onChange={(e) => setTarget(e.target.value)} placeholder="/tmp/restore-target" required />
      </div>
      <button className="btn primary" type="submit" disabled={busy}>{busy ? "Restoring…" : "Restore"}</button>
      {msg && <p role="status" className="hint">{msg}</p>}
    </form>
  );
}

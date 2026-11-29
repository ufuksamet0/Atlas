import type { ReactNode } from "react";

const TONE: Record<string, string> = {
  ok: "ok",
  warn: "warn",
  err: "err",
};

/** Maps a domain status/health value onto a semantic badge tone. */
export function toneFor(value: string): string {
  const v = (value || "").toLowerCase();
  if (["succeeded", "healthy", "active", "verified", "ok", "provisioned", "completed"].includes(v)) return TONE.ok;
  if (["degraded", "pending", "running", "queued", "in_progress", "unknown"].includes(v)) return TONE.warn;
  if (["failed", "error", "revoked", "unhealthy"].includes(v)) return TONE.err;
  return TONE.warn;
}

export function Badge({ value }: { value: string }) {
  const tone = toneFor(value);
  return <span className={`badge ${tone}`}>{value || "unknown"}</span>;
}

export function ErrorPanel({ title, detail }: { title: string; detail: string }) {
  return (
    <div className="panel error" role="alert">
      <h3>{title}</h3>
      <p>{detail}</p>
    </div>
  );
}

export function Empty({ children }: { children: ReactNode }) {
  return <p className="empty">{children}</p>;
}

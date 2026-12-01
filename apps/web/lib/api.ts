import { apiFetch } from "../app/_product/client";
export const API_BASE = process.env.NEXT_PUBLIC_API || process.env.API_BASE || "/backend";

export type ApiError = { status: number; detail: string };

export type NodeView = {
  id: string;
  name: string;
  status: string;
  healthy: string;
  capacity: { cpu_mcores: number; ram_mb: number };
  reserved: { cpu_mcores: number; ram_mb: number };
  free: { cpu_mcores: number; ram_mb: number };
};

export type Deployment = {
  id: string;
  env_id: string;
  digest: string;
  node_id: string;
  status: string;
  failure?: string;
  created_at: string;
};

export type Domain = { id: string; name: string; status: string; verified: boolean; method?: string };
export type Route = { id: string; host: string; domain_id: string; env_id: string; target: string };
export type Backup = { id: string; env_id: string; status?: string; created_at: string; size_bytes?: number };

/** Server-side GET. Returns data or a structured error for the error panel. */
export async function getJSON<T>(path: string, key?: string): Promise<{ data: T | null; error: ApiError | null }> {
  try {
    const res = await apiFetch(`${API_BASE}${path}`, {
      cache: "no-store",
      headers: key ? { "X-API-Key": key } : undefined,
    });
    if (!res.ok) {
      let detail = res.statusText;
      try {
        const body = await res.json();
        detail = body.detail || body.title || detail;
      } catch {
        /* non-JSON error body */
      }
      return { data: null, error: { status: res.status, detail } };
    }
    return { data: (await res.json()) as T, error: null };
  } catch (e) {
    return { data: null, error: { status: 0, detail: `API unreachable at ${API_BASE}: ${String(e)}` } };
  }
}

export function shortDigest(d: string, n = 12): string {
  if (!d) return "—";
  const body = d.startsWith("sha256:") ? d.slice(7) : d;
  return body.slice(0, n);
}

export function when(iso: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  const diff = Date.now() - d.getTime();
  const mins = Math.round(diff / 60000);
  if (Number.isNaN(mins)) return iso;
  if (mins < 1) return "just now";
  if (mins < 60) return `${mins}m ago`;
  const hours = Math.round(mins / 60);
  if (hours < 24) return `${hours}h ago`;
  return `${Math.round(hours / 24)}d ago`;
}

export function mb(n: number): string {
  if (n >= 1024) return `${(n / 1024).toFixed(1)} GB`;
  return `${n} MB`;
}

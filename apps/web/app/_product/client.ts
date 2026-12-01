export const API_BASE = process.env.NEXT_PUBLIC_API || '/backend';
export const ACCESS_KEY = 'atlas.apiKey';
export function accessKey(): string {
  if (typeof window === 'undefined') return '';
  return sessionStorage.getItem(ACCESS_KEY) || '';
}
export function apiFetch(input: RequestInfo | URL, init: RequestInit = {}): Promise<Response> {
  const headers = new Headers(init.headers);
  const target = String(input);
  if ((target.startsWith(API_BASE) || target.startsWith('/backend')) && !headers.get('X-API-Key')) {
    const key = accessKey(); if (key) headers.set('X-API-Key', key);
  }
  return fetch(input, { ...init, headers, signal: init.signal || AbortSignal.timeout(120000) });
}
export async function request<T = any>(path: string, body?: unknown, method?: string): Promise<T> {
  const response = await apiFetch(API_BASE + path, {
    method: method || (body === undefined ? 'GET' : 'POST'),
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: 'no-store',
  });
  const result = await response.json().catch(() => ({}));
  if (!response.ok) throw new Error(typeof result.detail === 'string' ? result.detail : `Request failed (${response.status})`);
  return result as T;
}

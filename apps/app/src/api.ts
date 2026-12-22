// Client API: cookie sesi HttpOnly dikirim otomatis, CSRF double-submit lewat header.
export class ApiError extends Error { constructor(public status: number, msg: string) { super(msg); } }

const csrf = () => document.cookie.split('; ').find((c) => c.startsWith('tg_csrf='))?.split('=')[1] ?? '';
export const draftKeys = {
  get: (id: string) => { try { return localStorage.getItem('tg_draft_' + id) ?? ''; } catch { return ''; } },
  set: (id: string, k: string) => { try { localStorage.setItem('tg_draft_' + id, k); } catch { /* mode privat */ } },
  del: (id: string) => { try { localStorage.removeItem('tg_draft_' + id); } catch { /* */ } },
};

export async function api<T = any>(method: string, path: string, body?: unknown, draftFor?: string): Promise<T> {
  const headers: Record<string, string> = { 'X-CSRF-Token': csrf() };
  if (body !== undefined && !(body instanceof FormData) && typeof body !== 'string') headers['Content-Type'] = 'application/json';
  if (typeof body === 'string') headers['Content-Type'] = 'text/csv';
  if (draftFor) headers['X-Draft-Key'] = draftKeys.get(draftFor);
  const res = await fetch('/api/v1' + path, {
    method, credentials: 'same-origin', headers,
    body: body === undefined ? undefined : body instanceof FormData || typeof body === 'string' ? body : JSON.stringify(body),
  });
  const j = await res.json().catch(() => ({}));
  if (!res.ok) throw new ApiError(res.status, j.error || `Gagal (${res.status})`);
  return j as T;
}

export type User = { id: string; email?: string; phone?: string; name: string; role: string };
export type Inv = {
  id: string; user_id?: string; slug: string; theme: string; palette: string; status: string; package: string; cloud: string; content: any; settings: any;
  indexable: boolean; expires_at?: string; created_at: string; updated_at: string; public_url: string; draft_key?: string;
  package_spec: { name: string; gallery: number; gift_accounts: number; sessions: number; personal_links: boolean; csv_import: boolean; price: number };
};

export const STATUS_LABEL: Record<string, string> = { draft: 'Draft', pending_payment: 'Menunggu pembayaran', active: 'Aktif', expired: 'Kedaluwarsa', archived: 'Diarsipkan' };
// Registry tema dari server (tambah/edit/hapus lewat panel admin).
import { useEffect, useState } from 'react';
import type { ThemeEntry } from '@lirasa/schema';
let themeCache: Promise<ThemeEntry[]> | null = null;
export const fetchThemes = (fresh = false) => {
  if (!themeCache || fresh) themeCache = api<{ themes: ThemeEntry[] }>('GET', '/themes').then((r) => r.themes);
  return themeCache;
};
export function useThemes() {
  const [t, setT] = useState<ThemeEntry[] | null>(null);
  useEffect(() => { fetchThemes().then(setT); }, []);
  return t;
}

// Buat ulang tagihan untuk order yang sama (paket, jenis, dan promo sama) lalu langsung ke halaman pembayaran (iPaymu, Midtrans, atau Tripay).
// Tagihan lama yang masih pending tanpa link pembayaran dibatalkan dulu.
// Tagihan kartu internasional (gateway midtrans_card) dibuat ulang lewat kartu internasional juga.
export async function payAgain(o: { reference_id: string; invitation_id: string; package: string; kind: string; status: string; promo_code?: string; gateway?: string }) {
  if (o.status === 'pending') await api('POST', `/orders/${o.reference_id}/cancel`, {}).catch(() => undefined);
  const r = await api<{ order: { reference_id: string; payment_url?: string } }>('POST', '/orders', { invitation_id: o.invitation_id, package: o.package, kind: o.kind, promo: o.promo_code ?? '', international: o.gateway === 'midtrans_card' });
  if (r.order.payment_url) location.href = r.order.payment_url; else location.href = `/app/bayar/${r.order.reference_id}`;
}

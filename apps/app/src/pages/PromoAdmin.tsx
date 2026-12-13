import { useEffect, useState } from 'react';
import { PACKAGES, rupiah } from '@lirasa/schema';
import { api } from '../api';
import { Badge, Button, Card, Field, Input, Notice, Spinner, cx, fmtDateTime } from '../ui';

// Paket yang bisa dibeli (sama dengan Sellable di server).
const SELLABLE = ['hemat', 'esensial', 'signature'];
const PKG_NAME: Record<string, string> = Object.fromEntries(PACKAGES.map((p) => [p.code, p.name]));

type Promo = {
  code: string; description: string; kind: 'percent' | 'nominal'; value: number; max_discount: number | null; min_amount: number;
  quota: number | null; used: number; per_user_limit: number | null; packages: string[]; active: boolean;
  valid_from?: string | null; valid_until?: string | null; created_at?: string;
  paid_orders?: number; pending_orders?: number; total_discount?: number; revenue?: number;
};

type Form = {
  code: string; description: string; kind: 'percent' | 'nominal'; value: string; max_discount: string; min_amount: string;
  quota: string; per_user_limit: string; packages: string[]; active: boolean; valid_from: string; valid_until: string;
};

const empty: Form = { code: '', description: '', kind: 'percent', value: '', max_discount: '', min_amount: '', quota: '', per_user_limit: '', packages: [], active: true, valid_from: '', valid_until: '' };

// ISO ke nilai input datetime-local (zona waktu browser), dan sebaliknya.
const toLocal = (iso?: string | null) => {
  if (!iso) return '';
  const d = new Date(iso);
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
};
const fromLocal = (v: string) => (v ? new Date(v).toISOString() : null);
const num = (v: string) => (v.trim() === '' ? null : Math.round(Number(v)));

function status(p: Promo): [Parameters<typeof Badge>[0]['tone'], string] {
  const now = Date.now();
  if (!p.active) return ['muted', 'Nonaktif'];
  if (p.valid_until && new Date(p.valid_until).getTime() < now) return ['muted', 'Berakhir'];
  if (p.valid_from && new Date(p.valid_from).getTime() > now) return ['ragu', 'Terjadwal'];
  if (p.quota !== null && p.used >= p.quota) return ['tidak', 'Kuota habis'];
  return ['hadir', 'Berlaku'];
}

const potongan = (p: Promo) => p.kind === 'percent' ? `${p.value}%${p.max_discount ? `, maks ${rupiah(p.max_discount)}` : ''}` : rupiah(p.value);

export default function PromoAdmin({ canEdit }: { canEdit: boolean }) {
  const [promos, setPromos] = useState<Promo[] | null>(null);
  const [form, setForm] = useState<Form | null>(null);
  const [editing, setEditing] = useState<string | null>(null); // kode yang sedang diubah; null = kode baru
  const [orders, setOrders] = useState<{ code: string; list: any[] } | null>(null);
  const [note, setNote] = useState<{ tone: 'ok' | 'error'; text: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const load = () => api<{ promos: Promo[] }>('GET', '/admin/promos').then((r) => setPromos(r.promos ?? [])).catch((e) => setNote({ tone: 'error', text: e.message }));
  useEffect(() => { load(); }, []);

  const set = <K extends keyof Form>(k: K, v: Form[K]) => setForm((f) => (f ? { ...f, [k]: v } : f));
  const openNew = () => { setEditing(null); setForm({ ...empty }); setNote(null); };
  const openEdit = (p: Promo) => {
    setEditing(p.code); setNote(null);
    setForm({
      code: p.code, description: p.description ?? '', kind: p.kind, value: String(p.value), max_discount: p.max_discount ? String(p.max_discount) : '',
      min_amount: p.min_amount ? String(p.min_amount) : '', quota: p.quota === null ? '' : String(p.quota), per_user_limit: p.per_user_limit ? String(p.per_user_limit) : '',
      packages: p.packages ?? [], active: p.active, valid_from: toLocal(p.valid_from), valid_until: toLocal(p.valid_until),
    });
  };

  const body = (f: Form) => ({
    code: f.code.trim().toUpperCase(), description: f.description, kind: f.kind, value: num(f.value) ?? 0,
    max_discount: f.kind === 'percent' ? num(f.max_discount) : null, min_amount: num(f.min_amount) ?? 0,
    quota: num(f.quota), per_user_limit: num(f.per_user_limit), packages: f.packages, active: f.active,
    valid_from: fromLocal(f.valid_from), valid_until: fromLocal(f.valid_until),
  });

  const save = async () => {
    if (!form) return;
    setBusy(true); setNote(null);
    try {
      if (editing) await api('PUT', `/admin/promos/${encodeURIComponent(editing)}`, body(form));
      else await api('POST', '/admin/promos', body(form));
      setNote({ tone: 'ok', text: `Kode ${body(form).code} disimpan.` });
      setForm(null); load();
    } catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
    setBusy(false);
  };

  const toggle = async (p: Promo) => {
    setNote(null);
    try {
      await api('PUT', `/admin/promos/${encodeURIComponent(p.code)}`, { ...p, active: !p.active });
      setNote({ tone: 'ok', text: `Kode ${p.code} ${p.active ? 'dinonaktifkan' : 'diaktifkan'}.` }); load();
    } catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };

  const showOrders = async (code: string) => {
    if (orders?.code === code) { setOrders(null); return; }
    try { const r = await api<{ orders: any[] }>('GET', `/admin/promos/${encodeURIComponent(code)}/orders`); setOrders({ code, list: r.orders ?? [] }); }
    catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };

  if (!promos) return note ? <Notice tone="error">{note.text}</Notice> : <Spinner />;

  return (
    <div className="space-y-5">
      {note && <Notice tone={note.tone}>{note.text}</Notice>}
      <div className="flex items-center justify-between gap-3">
        <p className="text-sm text-muted">{canEdit ? 'Buat dan atur kode promo. Kode berlaku di checkout sesuai waktu, kuota, dan paket yang dipilih.' : 'Hanya superadmin yang bisa membuat atau mengubah kode promo.'}</p>
        {canEdit && !form && <Button variant="primary" onClick={openNew}>Kode baru</Button>}
      </div>

      {form && (
        <Card className="p-5">
          <h3 className="font-display text-[24px] mb-4">{editing ? `Ubah ${editing}` : 'Kode promo baru'}</h3>
          <div className="grid sm:grid-cols-2 gap-4">
            <Field label="Kode" hint="Huruf dan angka, 3 sampai 32 karakter"><Input className="font-mono uppercase" value={form.code} disabled={!!editing} onChange={(e) => set('code', e.target.value.toUpperCase().replace(/[^A-Z0-9]/g, ''))} placeholder="NIKAHHEMAT" /></Field>
            <Field label="Keterangan" hint="Untuk catatan admin, tidak tampil ke pembeli"><Input value={form.description} onChange={(e) => set('description', e.target.value)} placeholder="Promo pameran Desember" /></Field>
            <Field label="Jenis potongan">
              <div className="flex gap-2">
                {(['percent', 'nominal'] as const).map((k) => (
                  <button key={k} type="button" onClick={() => set('kind', k)} className={cx('h-11 px-4 rounded-md border text-sm flex-1', form.kind === k ? 'border-ink font-medium' : 'border-line text-muted')}>{k === 'percent' ? 'Persen' : 'Nominal (Rp)'}</button>
                ))}
              </div>
            </Field>
            <Field label={form.kind === 'percent' ? 'Besar potongan (%)' : 'Besar potongan (Rp)'}><Input type="number" min={1} max={form.kind === 'percent' ? 100 : undefined} value={form.value} onChange={(e) => set('value', e.target.value)} /></Field>
            {form.kind === 'percent' && <Field label="Maksimal potongan (Rp)" hint="Kosongkan bila tanpa batas"><Input type="number" min={1} value={form.max_discount} onChange={(e) => set('max_discount', e.target.value)} /></Field>}
            <Field label="Minimal belanja (Rp)" hint="Harga sebelum diskon. Kosongkan bila tanpa syarat"><Input type="number" min={0} value={form.min_amount} onChange={(e) => set('min_amount', e.target.value)} /></Field>
            <Field label="Kuota pemakaian" hint={editing ? `Sudah dipakai ${promos.find((p) => p.code === editing)?.used ?? 0}. Kosongkan bila tanpa batas` : 'Jumlah order lunas yang boleh memakai kode. Kosongkan bila tanpa batas'}><Input type="number" min={0} value={form.quota} onChange={(e) => set('quota', e.target.value)} /></Field>
            <Field label="Batas per akun" hint="Berapa kali satu akun boleh memakai. Kosongkan bila tanpa batas"><Input type="number" min={1} value={form.per_user_limit} onChange={(e) => set('per_user_limit', e.target.value)} /></Field>
            <Field label="Mulai berlaku" hint="Kosongkan untuk mulai sekarang"><Input type="datetime-local" value={form.valid_from} onChange={(e) => set('valid_from', e.target.value)} /></Field>
            <Field label="Berakhir" hint="Kosongkan bila tanpa batas waktu"><Input type="datetime-local" value={form.valid_until} onChange={(e) => set('valid_until', e.target.value)} /></Field>
            <Field label="Berlaku untuk paket" hint="Tidak dicentang semua berarti berlaku untuk semua paket">
              <div className="flex flex-wrap gap-4 pt-2">
                {SELLABLE.map((c) => (
                  <label key={c} className="flex items-center gap-2 text-sm">
                    <input type="checkbox" checked={form.packages.includes(c)} onChange={(e) => set('packages', e.target.checked ? [...form.packages, c] : form.packages.filter((x) => x !== c))} />{PKG_NAME[c] ?? c}
                  </label>
                ))}
              </div>
            </Field>
            <Field label="Status">
              <label className="flex items-center gap-2 text-sm pt-2"><input type="checkbox" checked={form.active} onChange={(e) => set('active', e.target.checked)} />Aktif</label>
            </Field>
          </div>
          <div className="flex gap-2 mt-5">
            <Button variant="primary" disabled={busy || !form.code || !form.value} onClick={save}>{busy ? 'Menyimpan…' : 'Simpan'}</Button>
            <Button onClick={() => setForm(null)}>Batal</Button>
          </div>
        </Card>
      )}

      <Card className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead><tr className="text-left text-xs uppercase tracking-[.06em] text-muted border-b border-line">{['Kode', 'Potongan', 'Syarat', 'Masa berlaku', 'Pemakaian', 'Hasil', 'Status', ''].map((h) => <th key={h} className="font-semibold px-4 py-3">{h}</th>)}</tr></thead>
          <tbody>
            {promos.length === 0 && <tr><td colSpan={8} className="px-4 py-8 text-center text-muted">Belum ada kode promo.</td></tr>}
            {promos.map((p) => {
              const [tone, label] = status(p);
              return (
                <tr key={p.code} className="border-b border-line last:border-b-0 align-top">
                  <td className="px-4 py-3"><span className="font-mono">{p.code}</span>{p.description && <span className="block text-xs text-muted">{p.description}</span>}</td>
                  <td className="px-4 py-3 whitespace-nowrap">{potongan(p)}</td>
                  <td className="px-4 py-3 text-xs text-muted">
                    {p.packages?.length ? p.packages.map((c) => PKG_NAME[c] ?? c).join(', ') : 'Semua paket'}
                    {p.min_amount > 0 && <span className="block">Min. {rupiah(p.min_amount)}</span>}
                    {p.per_user_limit && <span className="block">{p.per_user_limit}x per akun</span>}
                  </td>
                  <td className="px-4 py-3 text-xs whitespace-nowrap">{fmtDateTime(p.valid_from ?? undefined)}<span className="block text-muted">s/d {p.valid_until ? fmtDateTime(p.valid_until) : 'tanpa batas'}</span></td>
                  <td className="px-4 py-3 whitespace-nowrap">{p.used} / {p.quota === null ? '∞' : p.quota}{!!p.pending_orders && <span className="block text-xs text-muted">{p.pending_orders} menunggu bayar</span>}</td>
                  <td className="px-4 py-3 text-xs whitespace-nowrap">Omzet {rupiah(p.revenue ?? 0)}<span className="block text-muted">Diskon {rupiah(p.total_discount ?? 0)}</span></td>
                  <td className="px-4 py-3"><Badge tone={tone}>{label}</Badge></td>
                  <td className="px-4 py-3">
                    <div className="flex gap-2 justify-end">
                      <Button size="sm" onClick={() => showOrders(p.code)}>{orders?.code === p.code ? 'Tutup' : 'Order'}</Button>
                      {canEdit && <Button size="sm" onClick={() => openEdit(p)}>Ubah</Button>}
                      {canEdit && <Button size="sm" variant={p.active ? 'danger' : 'outline'} onClick={() => toggle(p)}>{p.active ? 'Nonaktifkan' : 'Aktifkan'}</Button>}
                    </div>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </Card>

      {orders && (
        <Card className="overflow-x-auto">
          <h3 className="px-4 pt-4 font-medium">Order dengan kode {orders.code}</h3>
          <table className="w-full text-sm mt-2">
            <thead><tr className="text-left text-xs uppercase tracking-[.06em] text-muted border-b border-line">{['Ref', 'Undangan', 'Pembeli', 'Paket', 'Harga', 'Diskon', 'Status', 'Dibuat'].map((h) => <th key={h} className="font-semibold px-4 py-3">{h}</th>)}</tr></thead>
            <tbody>
              {orders.list.length === 0 && <tr><td colSpan={8} className="px-4 py-6 text-center text-muted">Belum ada order.</td></tr>}
              {orders.list.map((o) => (
                <tr key={o.id} className="border-b border-line last:border-b-0">
                  <td className="px-4 py-3 font-mono text-[12px]">{o.reference_id}</td><td className="px-4 py-3">{o.slug ? `/${o.slug}` : '—'}</td><td className="px-4 py-3 text-muted">{o.buyer ?? '—'}</td>
                  <td className="px-4 py-3">{PKG_NAME[o.package] ?? o.package}</td><td className="px-4 py-3">{rupiah(o.amount)}</td><td className="px-4 py-3">{rupiah(o.discount)}</td>
                  <td className="px-4 py-3">{o.status}</td><td className="px-4 py-3 text-muted">{fmtDateTime(o.created_at)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>
      )}
    </div>
  );
}

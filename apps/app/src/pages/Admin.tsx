import { useEffect, useState } from 'react';
import { rupiah } from '@lirasa/schema';
import { api } from '../api';
import ThemesAdmin from './ThemesAdmin';
import PromoAdmin from './PromoAdmin';
import { Badge, Button, Card, Notice, Shell, Spinner, StatusBadge, cx, fmtDateTime, useAuth, useHalaman } from '../ui';

const TABS = ['Order', 'Promo', 'Tema', 'Pengguna', 'Pengaturan', 'Moderasi', 'Audit'] as const;
const ROLES = ['customer', 'reseller', 'admin', 'superadmin'] as const;
const ROLE_LABEL: Record<string, string> = { customer: 'Customer', reseller: 'Reseller', admin: 'Admin', superadmin: 'Superadmin' };

export default function Admin() {
  const { user } = useAuth();
  const isSuper = user?.role === 'superadmin';
  const [tab, setTab] = useState<(typeof TABS)[number]>(() => (new URLSearchParams(location.search).get('tab') as (typeof TABS)[number]) || 'Order');
  const [stats, setStats] = useState<Record<string, number> | null>(null);
  const [orders, setOrders] = useState<any[]>([]);
  const [users, setUsers] = useState<any[]>([]);
  const [wishes, setWishes] = useState<any[]>([]);
  const [audit, setAudit] = useState<any[]>([]);
  const [siteSettings, setSiteSettings] = useState<any>(null);
  const [editSettings, setEditSettings] = useState<{ brand_name?: string; brand_tagline?: string; contact_email?: string; contact_phone?: string; contact_address?: string; blog_title?: string; blog_url?: string; footer_text?: string }>({});
  const [note, setNote] = useState<{ tone: 'ok' | 'error'; text: string } | null>(null);
  const load = () => {
    const jobs: Promise<unknown>[] = [
      api('GET', '/admin/stats').then(setStats),
      api('GET', '/admin/orders').then((r) => setOrders(r.orders ?? [])),
      api('GET', '/admin/users').then((r) => setUsers(r.users ?? [])),
      api('GET', '/admin/wishes').then((r) => setWishes(r.wishes ?? [])),
      api('GET', '/admin/audit').then((r) => setAudit(r.audit ?? [])),
    ];
    // site-settings khusus superadmin; admin biasa mendapat 403 dan akan merusak Promise.all
    if (isSuper) jobs.push(api('GET', '/admin/site-settings').then((r) => { setSiteSettings(r); setEditSettings(r); }));
    return Promise.all(jobs).catch((e) => setNote({ tone: 'error', text: e.message }));
  };
  useEffect(() => { load(); }, []);
  const moderasi = useHalaman(wishes);
  if (user && user.role !== 'admin' && user.role !== 'superadmin') return <Shell><Notice tone="error">Halaman ini khusus admin.</Notice></Shell>;
  if (!stats) return <Shell wide>{note ? <Notice tone="error">{note.text}</Notice> : <Spinner />}</Shell>;

  const refund = async (ref: string, force: boolean) => {
    try { await api('POST', `/admin/orders/${ref}/refund`, { force }); setNote({ tone: 'ok', text: `Order ${ref} di-refund.` }); load(); }
    catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };
  const setRole = async (id: string, role: string) => {
    try { await api('PATCH', `/admin/users/${id}/role`, { role }); setNote({ tone: 'ok', text: `Role diubah menjadi ${ROLE_LABEL[role]}.` }); load(); }
    catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };
  const manualPay = async (ref: string) => {
    try { await api('POST', `/admin/orders/${ref}/pay`); setNote({ tone: 'ok', text: `Order ${ref} ditandai lunas.` }); load(); }
    catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };
  const setOrderStatus = async (ref: string, status: string) => {
    try { await api('POST', `/admin/orders/${ref}/status`, { status }); setNote({ tone: 'ok', text: `Status ${ref} diubah ke ${status}.` }); load(); }
    catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };
  const saveSettings = async () => {
    try { await api('PUT', '/admin/site-settings', editSettings); setNote({ tone: 'ok', text: 'Pengaturan disimpan. Jalankan rebuild frontend agar berlaku di halaman statis.' }); load(); }
    catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };
  const tabs = isSuper ? TABS : TABS.filter((t) => t !== 'Pengaturan');

  return (
    <Shell wide title="Panel admin" actions={<Badge tone={isSuper ? 'accent' : 'ink'}>{ROLE_LABEL[user?.role ?? '']}</Badge>}>
      <div className="grid grid-cols-2 md:grid-cols-5 border border-line rounded-md mb-8 bg-raised">
        {[['Omzet lunas', rupiah(stats.revenue ?? 0)], ['Omzet hari ini', rupiah(stats.revenue_today ?? 0)], ['Order lunas', stats.orders_paid ?? 0], ['Undangan aktif', stats.inv_active ?? 0], ['Pengguna', stats.users]].map(([l, v]) => (
          <div key={l as string} className="p-4 sm:p-5 border-r border-b md:border-b-0 border-line last:border-r-0"><span className="block text-xs font-semibold uppercase tracking-[.06em] text-muted">{l}</span><b className="font-display font-normal text-[34px] leading-[40px]">{v}</b></div>
        ))}
      </div>
      <div className="flex gap-1 overflow-x-auto border-b border-line mb-6" role="tablist">
        {tabs.map((t) => <button key={t} role="tab" aria-selected={tab === t} onClick={() => setTab(t)} className={cx('h-11 px-4 text-sm -mb-px border-b-2', tab === t ? 'border-accent text-ink font-medium' : 'border-transparent text-muted')}>{t}</button>)}
      </div>
      {note && <div className="mb-5"><Notice tone={note.tone}>{note.text}</Notice></div>}

      {tab === 'Order' && (
        <Card className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead><tr className="text-left text-xs uppercase tracking-[.06em] text-muted border-b border-line">{['Ref', 'Undangan', 'Pembeli', 'Paket', 'Nominal', 'Status', 'Callback', 'Dibuat', ''].map((h) => <th key={h} className="font-semibold px-4 py-3">{h}</th>)}</tr></thead>
            <tbody>{orders.map((o) => (
              <tr key={o.id} className="border-b border-line last:border-b-0">
                <td className="px-4 py-3 font-mono text-[12px]">{o.reference_id}</td><td className="px-4 py-3">/{o.slug}</td><td className="px-4 py-3 text-muted">{o.buyer}</td>
                <td className="px-4 py-3 capitalize">{o.package}{o.kind !== 'new' && <span className="text-muted"> · {o.kind}</span>}</td>
                <td className="px-4 py-3 font-mono">{rupiah(o.amount - o.discount)}{o.promo_code && <span className="block text-[11px] text-sage">{o.promo_code}</span>}</td>
                <td className="px-4 py-3"><StatusBadge s={o.status} /></td><td className="px-4 py-3 font-mono text-[12px]">{o.payment_events}×</td>
                <td className="px-4 py-3 text-muted text-[13px]">{fmtDateTime(o.created_at)}</td>
                <td className="px-4 py-3 text-right">
                  <div className="flex gap-2 justify-end items-center flex-wrap">
                    {isSuper && o.status === 'pending' && <Button size="sm" onClick={() => manualPay(o.reference_id)}>Tandai lunas</Button>}
                    {isSuper && <select aria-label={`Status ${o.reference_id}`} className="h-10 px-3 rounded-md border border-line bg-raised text-sm" value={o.status} onChange={(e) => setOrderStatus(o.reference_id, e.target.value)}>
                      {['pending', 'paid', 'expired', 'failed', 'refunded'].map((s) => <option key={s} value={s}>{s}</option>)}
                    </select>}
                    {o.status === 'paid' && (isSuper
                      ? <Button size="sm" variant="danger" onClick={() => { if (confirm(`Refund ${o.reference_id}?`)) refund(o.reference_id, false); }}>Refund</Button>
                      : <span className="text-[12px] text-muted">Refund: superadmin</span>)}
                  </div>
                </td>
              </tr>))}</tbody>
          </table>
        </Card>
      )}

      {tab === 'Promo' && <PromoAdmin canEdit={isSuper} />}
      {tab === 'Tema' && <ThemesAdmin />}

      {tab === 'Pengguna' && (
        <>
          <p className="text-sm text-muted mb-4">{isSuper ? 'Sebagai superadmin, Anda bisa mengubah role pengguna. Perubahan tercatat di audit.' : 'Hanya superadmin yang bisa mengubah role.'}</p>
          <Card className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead><tr className="text-left text-xs uppercase tracking-[.06em] text-muted border-b border-line">{['Pengguna', 'Role', 'Undangan', 'Bergabung'].map((h) => <th key={h} className="font-semibold px-4 py-3">{h}</th>)}</tr></thead>
              <tbody>{users.map((u) => (
                <tr key={u.id} className="border-b border-line last:border-b-0">
                  <td className="px-4 py-3"><b className="font-medium">{u.name || '—'}</b><span className="block text-muted text-[13px]">{u.email || '+' + u.phone}</span></td>
                  <td className="px-4 py-3">{isSuper && u.id !== user?.id
                    ? <select aria-label={`Role ${u.email}`} className="h-10 px-3 rounded-md border border-line bg-raised text-sm" value={u.role} onChange={(e) => setRole(u.id, e.target.value)}>{ROLES.map((r) => <option key={r} value={r}>{ROLE_LABEL[r]}</option>)}</select>
                    : <Badge tone={u.role === 'superadmin' ? 'accent' : u.role === 'admin' ? 'ink' : 'muted'}>{ROLE_LABEL[u.role]}</Badge>}</td>
                  <td className="px-4 py-3 font-mono">{u.invitations}</td><td className="px-4 py-3 text-muted text-[13px]">{fmtDateTime(u.created_at)}</td>
                </tr>))}</tbody>
            </table>
          </Card>
        </>
      )}

      {tab === 'Pengaturan' && isSuper && (
        <Card className="p-5 grid gap-4 max-w-xl">
          <div><h2 className="font-display text-2xl">Pengaturan situs</h2>
          <p className="text-sm text-muted">Merek, kontak, blog, dan footer untuk halaman publik. Berlaku setelah frontend di-rebuild.</p></div>
          {!siteSettings ? <Spinner /> : (
            <>
              {([['brand_name', 'Nama brand'], ['brand_tagline', 'Tagline'], ['contact_email', 'Email kontak'], ['contact_phone', 'Telepon/WA kontak'], ['contact_address', 'Alamat kontak'], ['blog_title', 'Judul blog'], ['blog_url', 'URL blog'], ['footer_text', 'Teks footer']] as const).map(([k, label]) => (
                <label key={k} className="grid gap-1 text-sm">
                  <span className="text-muted">{label}</span>
                  <input className="border border-line rounded px-3 py-2 bg-paper" value={(editSettings as Record<string, string>)?.[k] ?? ''} onChange={(e) => setEditSettings((s) => ({ ...s, [k]: e.target.value }))} />
                </label>
              ))}
              <div><Button variant="primary" onClick={saveSettings}>Simpan pengaturan</Button></div>
            </>
          )}
        </Card>
      )}

      {tab === 'Moderasi' && (
        <div className="grid md:grid-cols-2 gap-3">{moderasi.isi.map((w) => (
          <Card key={w.id} className={cx('p-4', w.is_hidden && 'border-dashed opacity-75')}>
            <div className="flex justify-between gap-2"><span className="text-sm"><b>{w.name}</b> <span className="text-muted">di /{w.slug}</span></span>{w.is_hidden && <Badge tone="tidak">Disembunyikan</Badge>}</div>
            <p className="text-sm leading-6 mt-1">{w.message}</p>
            <div className="flex justify-between items-center mt-2"><span className="font-mono text-[11px] text-muted">{fmtDateTime(w.created_at)}</span>
              <Button variant="text" size="sm" onClick={async () => { await api('PATCH', `/admin/wishes/${w.id}`, { is_hidden: !w.is_hidden }); load(); }}>{w.is_hidden ? 'Tampilkan' : 'Sembunyikan'}</Button></div>
          </Card>))}</div>
      )}
      {tab === 'Moderasi' && moderasi.nav}

      {tab === 'Audit' && (
        <Card className="divide-y divide-line">{audit.map((a, i) => (
          <div key={i} className="px-4 py-3 grid md:grid-cols-[160px_160px_1fr_auto] gap-2 text-sm">
            <span className="font-mono text-[12px]">{a.action}</span><span className="text-muted">{a.actor}</span><span className="font-mono text-[12px] truncate">{a.target} {a.diff}</span><span className="text-muted text-[12px]">{fmtDateTime(a.created_at)}</span>
          </div>
        ))}</Card>
      )}

    </Shell>
  );
}

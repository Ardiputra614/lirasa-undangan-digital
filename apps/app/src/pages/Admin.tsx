import { useEffect, useState } from 'react';
import { rupiah } from '@lirasa/schema';
import { api } from '../api';
import ThemesAdmin from './ThemesAdmin';
import { Badge, Button, Card, Notice, Shell, Spinner, StatusBadge, cx, fmtDateTime, useAuth, useHalaman } from '../ui';

const TABS = ['Order', 'Tema', 'Pengguna', 'Pengaturan', 'Hapus Undangan', 'Status Order', 'Moderasi', 'Audit'] as const;
const ROLES = ['customer', 'reseller', 'admin', 'superadmin'] as const;
const ROLE_LABEL: Record<string, string> = { customer: 'Customer', reseller: 'Reseller', admin: 'Admin', superadmin: 'Superadmin' };

export default function Admin() {
  const { user } = useAuth();
  const isSuper = user?.role === 'superadmin';
  const [tab, setTab] = useState<(typeof TABS)[number]>(() => (new URLSearchParams(location.hash.split('?')[1]).get('tab') as (typeof TABS)[number]) || 'Order');
  const [stats, setStats] = useState<Record<string, number> | null>(null);
  const [orders, setOrders] = useState<any[]>([]);
  const [users, setUsers] = useState<any[]>([]);
  const [wishes, setWishes] = useState<any[]>([]);
  const [audit, setAudit] = useState<any[]>([]);
  const [siteSettings, setSiteSettings] = useState<any>(null);
  const [editSettings, setEditSettings] = useState<{ brand_name?: string; brand_tagline?: string; contact_email?: string; contact_phone?: string; contact_address?: string; blog_title?: string; blog_url?: string; footer_text?: string }>({});
  const [note, setNote] = useState<{ tone: 'ok' | 'error'; text: string } | null>(null);
  const load = () => Promise.all([
    api('GET', '/admin/stats').then(setStats),
    api('GET', '/admin/orders').then((r) => setOrders(r.orders)),
    api('GET', '/admin/users').then((r) => setUsers(r.users)),
    api('GET', '/admin/wishes').then((r) => setWishes(r.wishes)),
    api('GET', '/admin/audit').then((r) => setAudit(r.audit)),
    api('GET', '/admin/site-settings').then(setSiteSettings),
  ]).catch((e) => setNote({ tone: 'error', text: e.message }));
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

  return (
    <Shell wide title="Panel admin" actions={<Badge tone={isSuper ? 'accent' : 'ink'}>{ROLE_LABEL[user?.role ?? '']}</Badge>}>
      <div className="grid grid-cols-2 md:grid-cols-5 border border-line rounded-md mb-8 bg-raised">
        {[['Omzet lunas', rupiah(stats.revenue ?? 0)], ['Omzet hari ini', rupiah(stats.revenue_today ?? 0)], ['Order lunas', stats.orders_paid ?? 0], ['Undangan aktif', stats.inv_active ?? 0], ['Pengguna', stats.users]].map(([l, v]) => (
          <div key={l as string} className="p-4 sm:p-5 border-r border-b md:border-b-0 border-line last:border-r-0"><span className="block text-xs font-semibold uppercase tracking-[.06em] text-muted">{l}</span><b className="font-display font-normal text-[34px] leading-[40px]">{v}</b></div>
        ))}
      </div>
      <div className="flex gap-1 overflow-x-auto border-b border-line mb-6" role="tablist">
        {TABS.map((t) => <button key={t} role="tab" aria-selected={tab === t} onClick={() => setTab(t)} className={cx('h-11 px-4 text-sm -mb-px border-b-2', tab === t ? 'border-accent text-ink font-medium' : 'border-transparent text-muted')}>{t}</button>)}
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
                <td className="px-4 py-3 text-right">{o.status === 'paid' && (isSuper
                  ? <Button size="sm" variant="danger" onClick={() => { if (confirm(`Refund ${o.reference_id}?`)) refund(o.reference_id, false); }}>Refund</Button>
                  : <span className="text-[12px] text-muted">Refund: superadmin</span>)}</td>
              </tr>))}</tbody>
          </table>
        </Card>
      )}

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
                    ? <select aria-label={`Role ${u.email}`} className="h-9 px-2 rounded-md border border-line bg-raised text-sm" value={u.role} onChange={(e) => setRole(u.id, e.target.value)}>{ROLES.map((r) => <option key={r} value={r}>{ROLE_LABEL[r]}</option>)}</select>
                    : <Badge tone={u.role === 'superadmin' ? 'accent' : u.role === 'admin' ? 'ink' : 'muted'}>{ROLE_LABEL[u.role]}</Badge>}</td>
                  <td className="px-4 py-3 font-mono">{u.invitations}</td><td className="px-4 py-3 text-muted text-[13px]">{fmtDateTime(u.created_at)}</td>
                </tr>))}</tbody>
            </table>
          </Card>
        </>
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

      {tab === 'Pengaturan' && isSuper && (
        <Card className="overflow-x-auto">
          <h3 className="font-display text-[24px] mb-6">Pengaturan Situs</h3>
          {note && <div className="mb-4"><Notice tone={note.tone}>{note.text}</Notice></div>}
          {!siteSettings && <Spinner />}
          {siteSettings && (
            <form onSubmit={async (e) => {
              e.preventDefault();
              try {
                await api("PUT", "/admin/site-settings", editSettings);
                setNote({ tone: "ok", text: "Pengaturan situs disimpan." });
                setEditSettings({});
                const s = await api("GET", "/admin/site-settings");
                setSiteSettings(s);
              } catch (err) { setNote({ tone: "error", text: (err as Error).message }); }
            }} className="grid md:grid-cols-3 gap-4">
              <Field label="Nama brand"><Input value={(editSettings.brand_name ?? siteSettings.brand_name) || ""} onChange={(e) => setEditSettings({ ...editSettings, brand_name: e.target.value })} /></Field>
              <Field label="Tagline"><Input value={(editSettings.brand_tagline ?? siteSettings.brand_tagline) || ""} onChange={(e) => setEditSettings({ ...editSettings, brand_tagline: e.target.value })} /></Field>
              <Field label="Email kontak"><Input type="email" value={(editSettings.contact_email ?? siteSettings.contact_email) || ""} onChange={(e) => setEditSettings({ ...editSettings, contact_email: e.target.value })} /></Field>
              <Field label="Telepon kontak"><Input value={(editSettings.contact_phone ?? siteSettings.contact_phone) || ""} onChange={(e) => setEditSettings({ ...editSettings, contact_phone: e.target.value })} /></Field>
              <Field label="Alamat kontak"><Input value={(editSettings.contact_address ?? siteSettings.contact_address) || ""} onChange={(e) => setEditSettings({ ...editSettings, contact_address: e.target.value })} /></Field>
              <Field label="Judul blog"><Input value={(editSettings.blog_title ?? siteSettings.blog_title) || ""} onChange={(e) => setEditSettings({ ...editSettings, blog_title: e.target.value })} /></Field>
              <Field label="URL blog"><Input value={(editSettings.blog_url ?? siteSettings.blog_url) || ""} onChange={(e) => setEditSettings({ ...editSettings, blog_url: e.target.value })} /></Field>
              <Field label="Teks footer"><Input value={(editSettings.footer_text ?? siteSettings.footer_text) || ""} onChange={(e) => setEditSettings({ ...editSettings, footer_text: e.target.value })} /></Field>
              <div className="md:col-span-3 flex gap-2">
                <Button type="submit" variant="primary">Simpan pengaturan</Button>
                <Button type="button" size="sm" onClick={() => setEditSettings({})}>Batal</Button>
              </div>
            </form>
          )}
          {siteSettings && (
            <div className="mt-8">
              <h4 className="text-xs font-semibold uppercase tracking-[.06em] text-muted mb-2">Nilai saat ini</h4>
              <table className="w-full text-sm">
                <tbody>
                  {[["Nama brand", siteSettings.brand_name], ["Tagline", siteSettings.brand_tagline], ["Email kontak", siteSettings.contact_email], ["Telepon kontak", siteSettings.contact_phone], ["Alamat kontak", siteSettings.contact_address], ["Judul blog", siteSettings.blog_title], ["URL blog", siteSettings.blog_url], ["Teks footer", siteSettings.footer_text], ["Diperbarui", siteSettings.updated_by ? siteSettings.updated_by + " · " + fmtDateTime(siteSettings.updated_at) : "—"]].map(([k, v]) => (
                    <tr key={k} className="border-b border-line last:border-b-0"><td className="px-4 py-3 text-muted w-1/3">{k}</td><td className="px-4 py-3 font-mono">{v}</td></tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Card>
      )}

      {tab === 'Hapus Undangan' && isSuper && (
        <Card className="overflow-x-auto">
          <h3 className="font-display text-[24px] mb-6">Hapus Undangan</h3>
          <p className="text-sm text-muted mb-6">Masukkan ID undangan yang akan dihapus permanen. Hanya undangan draft atau menunggu pembayaran yang direkomendasikan dihapus.</p>
          <form onSubmit={async (e) => {
            e.preventDefault();
            const id = (e.target as HTMLFormElement).elements.namedItem("invId") as HTMLInputElement;
            try {
              await api("DELETE", "/admin/invitations/" + id.value);
              setNote({ tone: "ok", text: "Undangan " + id.value + " dihapus." });
              id.value = "";
            } catch (err) { setNote({ tone: "error", text: (err as Error).message }); }
          }}>
            <div className="flex gap-2">
              <Field label="ID undangan"><Input name="invId" placeholder="contoh: draft-a1b2c3" /></Field>
              <Button type="submit" variant="danger" size="sm">Hapus</Button>
            </div>
          </form>
        </Card>
      )}

      {tab === 'Status Order' && isSuper && (
        <Card className="overflow-x-auto">
          <h3 className="font-display text-[24px] mb-6">Ubah Status Order</h3>
          <p className="text-sm text-muted mb-6">Ubah status order secara manual. Perubahan tercatat di audit log.</p>
          <form onSubmit={async (e) => {
            e.preventDefault();
            const ref = (e.target as HTMLFormElement).elements.namedItem("ordRef") as HTMLInputElement;
            const st = (e.target as HTMLFormElement).elements.namedItem("ordSt") as HTMLSelectElement;
            try {
              await api("POST", "/admin/orders/" + ref.value + "/status", { status: st.value });
              setNote({ tone: "ok", text: "Order " + ref.value + " diubah menjadi " + st.value + "." });
              load();
            } catch (err) { setNote({ tone: "error", text: (err as Error).message }); }
          }}>
            <div className="flex gap-2">
              <Field label="Ref order"><Input name="ordRef" placeholder="contoh: TDG-261122-8F3A21C0" /></Field>
              <Field label="Status baru"><select name="ordSt" className={inputCls}><option value="paid">Lunas</option><option value="pending">Menunggu</option><option value="expired">Kedaluwarsa</option><option value="failed">Gagal</option><option value="refunded">Dikembalikan</option></select></Field>
              <Button type="submit" variant="primary" size="sm">Ubah status</Button>
            </div>
          </form>
        </Card>
      )}
    </Shell>
  );
}

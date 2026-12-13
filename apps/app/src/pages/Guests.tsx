import { Fragment, useEffect, useRef, useState } from 'react';
import { api, type Inv } from '../api';
import { Badge, Button, Card, Field, Input, Notice, Shell, Spinner, Textarea, cx } from '../ui';

type G = { id: string; name: string; phone?: string; group?: string; pax_quota: number; token: string; opened_at?: string; link: string; wa_url: string; rsvp?: string };

const fill = (tpl: string, g: G, couple: string) => tpl.replace(/\{nama\}/g, g.name).replace(/\{link\}/g, g.link).replace(/\{mempelai\}/g, couple);

export default function Guests({ id }: { id: string }) {
  const [inv, setInv] = useState<Inv | null>(null);
  const [guests, setGuests] = useState<G[] | null>(null);
  const [tpl, setTpl] = useState('');
  const [personal, setPersonal] = useState(true);
  const [quota, setQuota] = useState(0);
  const [q, setQ] = useState('');
  const [form, setForm] = useState({ name: '', phone: '', group: '', pax_quota: 2 });
  const [csv, setCsv] = useState('');
  const [note, setNote] = useState<{ tone: 'ok' | 'error' | 'muted'; text: string } | null>(null);
  const [copied, setCopied] = useState('');
  // Isian yang sedang diubah. phone kosong = nomor lama tetap; clearPhone = hapus nomor.
  const [edit, setEdit] = useState<{ id: string; name: string; phone: string; clearPhone: boolean; group: string; pax_quota: number } | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);

  const load = async () => {
    const r = await api<{ guests: G[]; wa_template: string; personal_links: boolean; guest_quota: number }>('GET', `/invitations/${id}/guests`);
    setGuests(r.guests); setPersonal(r.personal_links); setQuota(r.guest_quota); setTpl((t) => t || r.wa_template);
  };
  useEffect(() => { api<Inv>('GET', `/invitations/${id}`).then(setInv); load(); }, [id]);
  if (!inv || !guests) return <Shell><Spinner /></Shell>;

  const couple = `${inv.content.couple.groom.short} & ${inv.content.couple.bride.short}`;
  const shown = guests.filter((g) => (g.name + ' ' + (g.group ?? '')).toLowerCase().includes(q.toLowerCase()));
  const opened = guests.filter((g) => g.opened_at).length;

  const add = async (e: React.FormEvent) => {
    e.preventDefault();
    try { await api('POST', `/invitations/${id}/guests`, form); setForm({ name: '', phone: '', group: form.group, pax_quota: 2 }); await load(); }
    catch (x) { setNote({ tone: 'error', text: (x as Error).message }); }
  };
  const importCsv = async (body: string) => {
    try {
      const r = await api<{ added: number; skipped: string[] }>('POST', `/invitations/${id}/guests/import`, body);
      setNote({ tone: 'ok', text: `${r.added} tamu ditambahkan.${r.skipped?.length ? ` Dilewati: ${r.skipped.join('; ')}` : ''}` });
      setCsv(''); await load();
    } catch (x) { setNote({ tone: 'error', text: (x as Error).message }); }
  };
  // Hapus tamu. Server menolak bila link sudah dibuka.
  const remove = async (g: G) => {
    try { await api('DELETE', `/invitations/${id}/guests/${g.id}`); setNote(null); await load(); }
    catch (x) { setNote({ tone: 'error', text: (x as Error).message }); }
  };
  // Simpan semua isian tamu. Nama hanya bisa diganti selama link belum dibuka.
  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!edit) return;
    const body: Record<string, unknown> = { name: edit.name, group: edit.group, pax_quota: edit.pax_quota };
    if (edit.clearPhone) body.phone = '';
    else if (edit.phone.trim()) body.phone = edit.phone;
    try { await api('PATCH', `/invitations/${id}/guests/${edit.id}`, body); setEdit(null); setNote({ tone: 'ok', text: 'Data tamu disimpan.' }); await load(); }
    catch (x) { setNote({ tone: 'error', text: (x as Error).message }); }
  };
  const saveTpl = async () => {
    await api('PATCH', `/invitations/${id}`, { settings: { ...inv.settings, wa_template: tpl } });
    setNote({ tone: 'ok', text: 'Template pesan disimpan.' });
  };
  const sendUrl = (g: G) => {
    const text = encodeURIComponent(fill(tpl, g, couple));
    const base = g.wa_url.split('?')[0];
    return `${base}?text=${text}`;
  };

  return (
    <Shell title="Tamu" crumbs={<><a href="/app/">Undangan saya</a> / {couple}</>}
      actions={<><Button size="sm" onClick={() => go(`/rsvp/${id}`)}>Lihat RSVP</Button></>}>
      <div className="grid grid-cols-3 border border-line rounded-md mb-8 bg-raised">
        {[['Tamu', guests.length], ['Sudah membuka', opened], ['Sudah RSVP', guests.filter((g) => g.rsvp).length]].map(([l, v]) => (
          <div key={l} className="p-4 sm:p-5 border-r border-line last:border-r-0"><span className="block text-xs font-semibold uppercase tracking-[.06em] text-muted">{l}</span><b className="font-display font-normal text-[40px] leading-[44px]">{v}</b></div>
        ))}
      </div>
      {quota > 0 && <div className="mb-6"><Notice>Kuota link nama tamu: {guests?.length ?? 0} dari {quota}. <a href={`/app/paket/${id}`} className="text-accent underline">Tambah kuota</a> Nama bisa diubah atau dihapus selama link belum dibuka.</Notice></div>}
      {!personal && <div className="mb-6"><Notice>Link personal per tamu tersedia di paket berbayar. <a href={`/app/paket/${id}`} className="text-accent underline">Upgrade</a></Notice></div>}
      {note && <div className="mb-6"><Notice tone={note.tone}>{note.text}</Notice></div>}

      <div className="grid lg:grid-cols-[minmax(0,1fr)_360px] gap-8 items-start">
        <section aria-labelledby="daftar">
          <div className="flex items-center justify-between gap-4 mb-3">
            <h2 id="daftar" className="font-display text-[28px]">Daftar tamu</h2>
            <Input placeholder="Cari nama atau grup" className="max-w-60 h-9 text-sm" value={q} onChange={(e) => setQ(e.target.value)} aria-label="Cari tamu" />
          </div>
          <Card className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead><tr className="text-left text-xs uppercase tracking-[.06em] text-muted border-b border-line">
                <th className="font-semibold px-4 py-3">Nama</th><th className="font-semibold px-2 py-3">Grup</th><th className="font-semibold px-2 py-3">Kuota</th><th className="font-semibold px-2 py-3">Status</th><th className="px-4 py-3 text-right font-semibold">Kirim</th></tr></thead>
              <tbody>
                {shown.map((g) => (<Fragment key={g.id}>
                  <tr className="border-b border-line last:border-b-0 align-top">
                    <td className="px-4 py-3"><b className="font-medium">{g.name}</b><span className="block font-mono text-[11px] text-muted mt-0.5">{g.phone ? '+' + g.phone : 'tanpa nomor'} · ?to={g.token}</span></td>
                    <td className="px-2 py-3 text-muted">{g.group || '—'}</td>
                    <td className="px-2 py-3 font-mono">{g.pax_quota}</td>
                    <td className="px-2 py-3">{g.rsvp ? <Badge tone={g.rsvp as 'hadir'}>{{ hadir: 'Hadir', tidak: 'Tidak hadir', ragu: 'Masih ragu' }[g.rsvp]}</Badge> : g.opened_at ? <Badge tone="ink">Dibuka</Badge> : <Badge tone="muted">Belum dibuka</Badge>}</td>
                    <td className="px-4 py-3 text-right whitespace-nowrap">
                      <button type="button" className="text-[13px] text-muted underline mr-3" onClick={() => setEdit(edit?.id === g.id ? null : { id: g.id, name: g.name, phone: '', clearPhone: false, group: g.group ?? '', pax_quota: g.pax_quota })}>{edit?.id === g.id ? 'Batal' : 'Ubah'}</button>
                      {!g.opened_at && <button type="button" className="text-[13px] text-muted underline mr-3" onClick={() => { if (confirm(`Hapus ${g.name}? Link-nya tidak berlaku lagi.`)) remove(g); }}>Hapus</button>}
                      <button type="button" className="text-[13px] text-muted underline mr-3" onClick={() => { navigator.clipboard?.writeText(g.link); setCopied(g.id); setTimeout(() => setCopied(''), 1500); }}>{copied === g.id ? 'Tersalin' : 'Salin link'}</button>
                      <a href={sendUrl(g)} target="_blank" rel="noopener" className={cx('inline-flex h-8 px-3 items-center rounded-md text-[13px] font-medium bg-accent text-raised', !personal && 'pointer-events-none opacity-50')}>Kirim</a>
                    </td>
                  </tr>
                  {edit?.id === g.id && (
                    <tr className="border-b border-line bg-paper">
                      <td colSpan={5} className="px-4 py-4">
                        <form onSubmit={save} className="grid gap-3 sm:grid-cols-[2fr_1.4fr_1.2fr_80px_auto] items-end">
                          <Field label="Nama di undangan"><Input required disabled={!!g.opened_at} value={edit.name} onChange={(e) => setEdit({ ...edit, name: e.target.value })} /></Field>
                          <Field label="Nomor WA"><Input inputMode="tel" disabled={edit.clearPhone} placeholder={g.phone ? `+${g.phone} (tetap)` : 'tanpa nomor'} value={edit.phone} onChange={(e) => setEdit({ ...edit, phone: e.target.value })} /></Field>
                          <Field label="Grup"><Input value={edit.group} onChange={(e) => setEdit({ ...edit, group: e.target.value })} /></Field>
                          <Field label="Kuota"><Input type="number" min={1} max={20} value={edit.pax_quota} onChange={(e) => setEdit({ ...edit, pax_quota: Number(e.target.value) })} /></Field>
                          <Button size="sm" variant="primary">Simpan</Button>
                        </form>
                        <div className="flex flex-wrap gap-x-4 gap-y-1 mt-2 text-xs text-muted">
                          {g.phone && <label className="inline-flex items-center gap-1.5"><input type="checkbox" checked={edit.clearPhone} onChange={(e) => setEdit({ ...edit, clearPhone: e.target.checked, phone: '' })} /> Hapus nomor WA</label>}
                          {g.opened_at && <span>Link sudah dibuka tamu, jadi nama tidak bisa diganti. Nomor, grup, dan kuota tetap bisa diubah.</span>}
                        </div>
                      </td>
                    </tr>
                  )}
                </Fragment>))}
                {shown.length === 0 && <tr><td colSpan={5} className="px-4 py-10 text-center text-muted">Belum ada tamu. Tambahkan satu per satu atau impor CSV.</td></tr>}
              </tbody>
            </table>
          </Card>
        </section>

        <aside className="space-y-6">
          <Card className="p-5">
            <h2 className="font-display text-[24px] mb-4">Tambah tamu</h2>
            <form onSubmit={add} className="space-y-4">
              <Field label="Nama di undangan"><Input required placeholder="Bapak Andi & Keluarga" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></Field>
              <div className="grid grid-cols-[1fr_90px] gap-3">
                <Field label="Nomor WA (opsional)"><Input inputMode="tel" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} /></Field>
                <Field label="Kuota"><Input type="number" min={1} max={20} value={form.pax_quota} onChange={(e) => setForm({ ...form, pax_quota: Number(e.target.value) })} /></Field>
              </div>
              <Field label="Grup"><Input placeholder="Keluarga, Kantor, …" value={form.group} onChange={(e) => setForm({ ...form, group: e.target.value })} /></Field>
              <Button variant="primary" className="w-full">Tambah tamu</Button>
            </form>
          </Card>
          <Card className="p-5">
            <h2 className="font-display text-[24px] mb-1">Impor CSV</h2>
            <p className="text-sm text-muted mb-4">Kolom: nama, nomor (opsional), grup, kuota. Pemisah koma atau titik koma.</p>
            <Textarea className="font-mono text-[13px]" placeholder={'nama;nomor;grup;kuota\nBapak Andi & Keluarga;0812...;Keluarga;4'} value={csv} onChange={(e) => setCsv(e.target.value)} />
            <p className="text-xs text-muted mt-2">Dengan mengimpor, Anda menyatakan sudah mendapat persetujuan pemilik nomor (UU PDP). Nomor disimpan terenkripsi.</p>
            <div className="flex gap-2 mt-3">
              <Button size="sm" variant="primary" disabled={!csv.trim()} onClick={() => importCsv(csv)}>Impor teks</Button>
              <Button size="sm" onClick={() => fileRef.current?.click()}>Pilih file .csv</Button>
              <input ref={fileRef} type="file" accept=".csv,text/csv" hidden onChange={async (e) => { const f = e.target.files?.[0]; if (f) importCsv(await f.text()); }} />
            </div>
          </Card>
          <Card className="p-5">
            <h2 className="font-display text-[24px] mb-1">Template pesan WhatsApp</h2>
            <p className="text-sm text-muted mb-3">Isian: <code className="font-mono text-xs">{'{nama}'}</code> <code className="font-mono text-xs">{'{link}'}</code> <code className="font-mono text-xs">{'{mempelai}'}</code></p>
            <Field label="Pesan"><Textarea className="min-h-56 text-[14px]" value={tpl} onChange={(e) => setTpl(e.target.value)} /></Field>
            <Button size="sm" className="mt-3" onClick={saveTpl}>Simpan template</Button>
          </Card>
        </aside>
      </div>
    </Shell>
  );
}

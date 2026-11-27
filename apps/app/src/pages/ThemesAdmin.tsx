// Panel registry tema: tambah, edit, nonaktifkan, dan hapus tema tanpa deploy.
import { useEffect, useState } from 'react';
import type { Palette, ThemeEntry } from '@niskala/schema';
import { api, fetchThemes } from '../api';
import { Badge, Button, Card, Field, Input, Notice, Spinner, Textarea, cx, inputCls, useAuth } from '../ui';

// Variabel CSS yang dipakai tiap layout, untuk membantu admin menyusun palet.
const LAYOUT_VARS: Record<string, string[]> = {
  botanikal: ['--bg', '--card', '--ink', '--muted', '--sage', '--sage-d', '--leaf', '--line', '--gold', '--petal'],
  mewah: ['--ivory', '--sand', '--ink', '--muted', '--gold', '--gold-l', '--gold-m', '--black', '--grey'],
  pawiwahan: ['--navy', '--navy2', '--navy3', '--line', '--gold', '--gold-l', '--cream', '--muted'],
};
// Ornamen foto bawaan: bunga asli CC0 (WordPress Photo Directory), latar dihapus di Cloudinary.
const ORN_BASE = 'https://res.cloudinary.com/mom5p8lb/image/upload/e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good/tandang/ornamen/src/';
const ORN_LIBRARY = ['mawar-pink', 'mawar-magenta', 'mawar-putih', 'peony', 'kamboja', 'melati'];
const SLOTS: [string, string][] = [['cover_main', 'Sampul — utama'], ['cover_accent', 'Sampul — aksen'], ['divider', 'Pembatas bagian'], ['closing', 'Penutup']];
type Slot = 'cover_main' | 'cover_accent' | 'divider' | 'closing';

function OrnamentEditor({ value, onChange }: { value: ThemeEntry['ornaments']; onChange: (v: ThemeEntry['ornaments']) => void }) {
  const v = value ?? {};
  return (
    <div className="grid md:grid-cols-2 gap-3">
      {SLOTS.map(([slot, label]) => {
        const url = v[slot as Slot] ?? '';
        return (
          <Card key={slot} className="p-3 flex gap-3 items-start">
            <div className="w-20 h-20 shrink-0 rounded-md border border-line bg-[repeating-conic-gradient(#eee_0_25%,#fff_0_50%)] bg-[length:12px_12px] flex items-center justify-center overflow-hidden">
              {url ? <img src={url} alt="" className="max-w-full max-h-full object-contain" /> : <span className="text-[10px] text-muted text-center px-1">SVG bawaan</span>}
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-xs font-semibold uppercase tracking-[.06em] text-muted mb-1">{label}</p>
              <select className={cx(inputCls, 'h-9 text-sm mb-2')} value={ORN_LIBRARY.find((n) => url === ORN_BASE + n) ?? (url ? 'custom' : '')}
                onChange={(e) => onChange({ ...v, [slot]: e.target.value === '' ? undefined : e.target.value === 'custom' ? url : ORN_BASE + e.target.value })}>
                <option value="">— SVG gambar tangan (bawaan layout) —</option>
                {ORN_LIBRARY.map((n) => <option key={n} value={n}>Foto: {n.replace('-', ' ')}</option>)}
                <option value="custom">URL Cloudinary lain…</option>
              </select>
              <Input className="h-9 text-[12px] font-mono" placeholder="https://res.cloudinary.com/…" value={url} onChange={(e) => onChange({ ...v, [slot]: e.target.value || undefined })} />
            </div>
          </Card>
        );
      })}
    </div>
  );
}

const empty = (layout: string): ThemeEntry => ({ slug: '', name: '', collection: '', layout, description: '', palettes: [{ key: 'utama', label: 'Utama', vars: {} }], default_palette: 'utama', active: true, sort: 100 });

function PaletteEditor({ p, layout, onChange, onRemove }: { p: Palette; layout: string; onChange: (p: Palette) => void; onRemove?: () => void }) {
  const vars = LAYOUT_VARS[layout] ?? Object.keys(p.vars);
  return (
    <Card className="p-4">
      <div className="grid grid-cols-[1fr_1fr_auto] gap-3 items-end mb-3">
        <Field label="Kunci"><Input className="h-9 font-mono text-sm" value={p.key} onChange={(e) => onChange({ ...p, key: e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, '-') })} /></Field>
        <Field label="Label"><Input className="h-9 text-sm" value={p.label} onChange={(e) => onChange({ ...p, label: e.target.value })} /></Field>
        {onRemove && <Button size="sm" variant="text" onClick={onRemove}>Hapus</Button>}
      </div>
      <p className="text-xs text-muted mb-2">Kosongkan untuk memakai warna bawaan layout.</p>
      <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
        {vars.map((v) => (
          <label key={v} className="flex items-center gap-2 border border-line rounded-md px-2 h-10 bg-paper">
            <input type="color" aria-label={v} className="w-6 h-6 border-0 bg-transparent p-0" value={/^#[0-9a-f]{6}$/i.test(p.vars[v] ?? '') ? p.vars[v] : '#ffffff'}
              onChange={(e) => onChange({ ...p, vars: { ...p.vars, [v]: e.target.value.toUpperCase() } })} />
            <span className="font-mono text-[11px] text-muted flex-1 truncate">{v}</span>
            {p.vars[v] ? <button type="button" className="text-[11px] text-muted underline" onClick={() => { const n = { ...p.vars }; delete n[v]; onChange({ ...p, vars: n }); }}>reset</button> : <span className="text-[11px] text-muted/60">bawaan</span>}
          </label>
        ))}
      </div>
    </Card>
  );
}

export default function ThemesAdmin() {
  const { user } = useAuth();
  const [list, setList] = useState<ThemeEntry[] | null>(null);
  const [layouts, setLayouts] = useState<string[]>([]);
  const [edit, setEdit] = useState<{ t: ThemeEntry; isNew: boolean } | null>(null);
  const [note, setNote] = useState<{ tone: 'ok' | 'error'; text: string } | null>(null);
  const load = () => api<{ themes: ThemeEntry[]; layouts: string[] }>('GET', '/admin/themes').then((r) => { setList(r.themes); setLayouts(r.layouts); });
  useEffect(() => { load(); }, []);
  if (!list) return <Spinner />;

  const save = async () => {
    if (!edit) return;
    setNote(null);
    try {
      await api(edit.isNew ? 'POST' : 'PUT', edit.isNew ? '/admin/themes' : `/admin/themes/${edit.t.slug}`, edit.t);
      setNote({ tone: 'ok', text: `Tema "${edit.t.name}" ${edit.isNew ? 'ditambahkan' : 'disimpan'}. Undangan yang memakainya ikut diperbarui.` });
      setEdit(null); fetchThemes(true); load();
    } catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };
  const toggle = async (t: ThemeEntry) => { await api('PUT', `/admin/themes/${t.slug}`, { ...t, active: !t.active }); fetchThemes(true); load(); };
  const del = async (t: ThemeEntry) => {
    if (!confirm(`Hapus permanen tema "${t.name}"?`)) return;
    try { await api('DELETE', `/admin/themes/${t.slug}`); setNote({ tone: 'ok', text: `Tema ${t.name} dihapus.` }); fetchThemes(true); load(); }
    catch (e) { setNote({ tone: 'error', text: (e as Error).message }); }
  };
  const set = (patch: Partial<ThemeEntry>) => setEdit((e) => (e ? { ...e, t: { ...e.t, ...patch } } : e));

  return (
    <div>
      <div className="flex items-start justify-between gap-4 mb-5 flex-wrap">
        <p className="text-sm text-muted max-w-2xl leading-6">Tema = layout + palet + nama. Tema baru dengan layout yang sudah ada bisa dibuat di sini tanpa deploy. Layout tersedia di build: <span className="font-mono text-ink">{layouts.join(', ')}</span>. Tema yang masih dipakai undangan tidak bisa dihapus, hanya dinonaktifkan.</p>
        <Button variant="primary" size="sm" onClick={() => setEdit({ t: empty(layouts[0] ?? 'botanikal'), isNew: true })}>Tambah tema</Button>
      </div>
      {note && <div className="mb-5"><Notice tone={note.tone}>{note.text}</Notice></div>}

      {edit && (
        <Card className="p-5 mb-6 border-ink">
          <h3 className="font-display text-[28px] mb-4">{edit.isNew ? 'Tema baru' : `Edit tema: ${edit.t.name}`}</h3>
          <div className="grid md:grid-cols-4 gap-4">
            <Field label="Slug" hint={edit.isNew ? 'Tidak bisa diganti setelah dibuat.' : undefined}><Input className="font-mono" disabled={!edit.isNew} value={edit.t.slug} onChange={(e) => set({ slug: e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, '-') })} /></Field>
            <Field label="Nama"><Input value={edit.t.name} onChange={(e) => set({ name: e.target.value })} /></Field>
            <Field label="Koleksi"><Input value={edit.t.collection} list="koleksi" onChange={(e) => set({ collection: e.target.value })} />
              <datalist id="koleksi">{[...new Set(list.map((t) => t.collection))].map((c) => <option key={c} value={c} />)}</datalist></Field>
            <Field label="Layout"><select className={inputCls} value={edit.t.layout} onChange={(e) => set({ layout: e.target.value })}>{layouts.map((l) => <option key={l}>{l}</option>)}</select></Field>
            <Field label="Urutan"><Input type="number" value={edit.t.sort} onChange={(e) => set({ sort: Number(e.target.value) })} /></Field>
            <Field label="Palet bawaan"><select className={inputCls} value={edit.t.default_palette} onChange={(e) => set({ default_palette: e.target.value })}>{edit.t.palettes.map((p) => <option key={p.key} value={p.key}>{p.label}</option>)}</select></Field>
            <label className="flex items-center gap-3 mt-7"><input type="checkbox" className="w-4 h-4 accent-[#A8462A]" checked={edit.t.active} onChange={(e) => set({ active: e.target.checked })} /><span className="text-sm">Aktif di katalog</span></label>
            <div className="md:col-span-4"><Field label="Deskripsi"><Textarea className="min-h-16" value={edit.t.description} onChange={(e) => set({ description: e.target.value })} /></Field></div>
          </div>
          <h4 className="text-xs font-semibold uppercase tracking-[.06em] text-muted mt-6 mb-1">Ornamen foto 3D</h4>
          <p className="text-xs text-muted mb-3">Bunga asli berlatar transparan (PNG/WebP di Cloudinary). Unggah foto baru ke Cloudinary dengan transformasi <code className="font-mono">e_background_removal/e_trim</code>, lalu tempel URL-nya. Kosongkan untuk memakai ornamen SVG.</p>
          <OrnamentEditor value={edit.t.ornaments} onChange={(o) => set({ ornaments: o })} />
          <h4 className="text-xs font-semibold uppercase tracking-[.06em] text-muted mt-6 mb-3">Palet ({edit.t.palettes.length}/8)</h4>
          <div className="grid lg:grid-cols-2 gap-3">
            {edit.t.palettes.map((p, i) => <PaletteEditor key={i} p={p} layout={edit.t.layout}
              onChange={(np) => set({ palettes: edit.t.palettes.map((x, j) => (j === i ? np : x)) })}
              onRemove={edit.t.palettes.length > 1 ? () => set({ palettes: edit.t.palettes.filter((_, j) => j !== i) }) : undefined} />)}
          </div>
          <div className="flex gap-2 mt-5">
            <Button size="sm" disabled={edit.t.palettes.length >= 8} onClick={() => set({ palettes: [...edit.t.palettes, { key: `palet-${edit.t.palettes.length + 1}`, label: 'Palet baru', vars: {} }] })}>Tambah palet</Button>
            <div className="flex-1" />
            <Button size="sm" onClick={() => setEdit(null)}>Batal</Button>
            <Button size="sm" variant="primary" onClick={save}>Simpan tema</Button>
          </div>
        </Card>
      )}

      <Card className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead><tr className="text-left text-xs uppercase tracking-[.06em] text-muted border-b border-line">{['Tema', 'Koleksi', 'Layout', 'Palet', 'Ornamen', 'Dipakai', 'Status', ''].map((h) => <th key={h} className="font-semibold px-4 py-3">{h}</th>)}</tr></thead>
          <tbody>{list.map((t) => (
            <tr key={t.slug} className={cx('border-b border-line last:border-b-0', !t.active && 'opacity-60')}>
              <td className="px-4 py-3"><b className="font-medium">{t.name}</b><span className="block font-mono text-[11px] text-muted">{t.slug}</span></td>
              <td className="px-4 py-3">{t.collection}</td>
              <td className="px-4 py-3 font-mono text-[12px]">{t.layout}</td>
              <td className="px-4 py-3"><div className="flex gap-2 flex-wrap">{t.palettes.map((p) => <span key={p.key} title={p.label} className="inline-flex items-center gap-1 text-[12px] text-muted">
                <span className="flex">{(Object.values(p.vars).length ? Object.values(p.vars).slice(0, 3) : ['#ddd']).map((c, i) => <span key={i} className="w-3.5 h-3.5 rounded-full border border-line -ml-1 first:ml-0" style={{ background: c }} />)}</span>{p.label}</span>)}</div></td>
              <td className="px-4 py-3"><div className="flex -space-x-2">{Object.values(t.ornaments ?? {}).filter((u, i, a) => a.indexOf(u) === i).slice(0, 3).map((u) => <img key={u} src={u} alt="" className="w-8 h-8 object-contain" />)}{!Object.keys(t.ornaments ?? {}).length && <span className="text-[12px] text-muted">SVG</span>}</div></td>
              <td className="px-4 py-3 font-mono">{t.in_use ?? 0}</td>
              <td className="px-4 py-3">{t.active ? <Badge tone="hadir">Aktif</Badge> : <Badge tone="muted">Nonaktif</Badge>}</td>
              <td className="px-4 py-3 text-right whitespace-nowrap">
                <button className="text-[13px] text-muted underline mr-3" onClick={() => window.open(`/demo-${t.slug}`, '_blank')}>Demo</button>
                <button className="text-[13px] text-accent underline mr-3" onClick={() => setEdit({ t: structuredClone(t), isNew: false })}>Edit</button>
                <button className="text-[13px] text-muted underline mr-3" onClick={() => toggle(t)}>{t.active ? 'Nonaktifkan' : 'Aktifkan'}</button>
                {user?.role === 'superadmin' && <button className="text-[13px] text-danger underline disabled:no-underline disabled:opacity-40" disabled={(t.in_use ?? 0) > 0} title={(t.in_use ?? 0) > 0 ? 'Masih dipakai undangan' : ''} onClick={() => del(t)}>Hapus</button>}
              </td>
            </tr>))}</tbody>
        </table>
      </Card>
    </div>
  );
}

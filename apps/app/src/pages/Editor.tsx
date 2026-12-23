import { useCallback, useEffect, useRef, useState, type ComponentType } from 'react';
import { loadTheme, type ThemeProps } from '@lirasa/themes';
import { SALAM_PRESETS, cloudinaryURL, focalPosition, httpsLink, type EventItem, type Gift, type InvitationContent, type PageData, type Photo } from '@lirasa/schema';
import { api, ApiError, draftKeys, useThemes, type Inv } from '../api';
import { Button, Card, Field, Input, Notice, Shell, Spinner, StatusBadge, Textarea, cx, go, inputCls, useAuth } from '../ui';

const STEPS = ['Mempelai', 'Acara', 'Foto', 'Cerita', 'Musik'] as const;
const MUSIC = [
  { URL: '', Title: 'Tanpa musik' },
  { URL: 'https://res.cloudinary.com/tandang/video/upload/musik/gending-pelan.mp3', Title: 'Gending pelan — instrumental' },
  { URL: 'https://res.cloudinary.com/tandang/video/upload/musik/piano-pagi.mp3', Title: 'Piano pagi — instrumental' },
  { URL: 'https://res.cloudinary.com/tandang/video/upload/musik/kroncong-sore.mp3', Title: 'Keroncong sore — instrumental' },
];
const ALLOWED = ['image/jpeg', 'image/png', 'image/heic', 'image/heif'];

type SaveState = 'idle' | 'dirty' | 'saving' | 'saved' | 'offline' | 'error';

// ---------- Autosave: debounce 2 detik, salinan offline di localStorage ----------
function useAutosave(inv: Inv | null, payload: Record<string, unknown> | null) {
  const [state, setState] = useState<SaveState>('idle');
  const [savedAt, setSavedAt] = useState<Date | null>(null);
  const [error, setError] = useState('');
  const first = useRef(true);
  const key = inv ? `tg_offline_${inv.id}` : '';

  const flush = useCallback(async (body: Record<string, unknown>) => {
    if (!inv) return;
    setState('saving');
    try {
      await api('PATCH', `/invitations/${inv.id}`, body, inv.id);
      try { localStorage.removeItem(key); } catch { /* */ }
      setState('saved'); setSavedAt(new Date()); setError('');
    } catch (e) {
      if (e instanceof ApiError) { setState('error'); setError(e.message); return; }
      try { localStorage.setItem(key, JSON.stringify({ at: Date.now(), body })); } catch { /* */ }
      setState('offline');
    }
  }, [inv, key]);

  useEffect(() => {
    if (!payload || !inv) return;
    if (first.current) { first.current = false; return; }
    setState('dirty');
    try { localStorage.setItem(key, JSON.stringify({ at: Date.now(), body: payload })); } catch { /* */ }
    const t = setTimeout(() => flush(payload), 2000);
    return () => clearTimeout(t);
  }, [JSON.stringify(payload)]);

  // Sinkron ulang saat jaringan kembali.
  useEffect(() => {
    const on = () => { try { const x = JSON.parse(localStorage.getItem(key) || 'null'); if (x) flush(x.body); } catch { /* */ } };
    addEventListener('online', on);
    return () => removeEventListener('online', on);
  }, [key, flush]);
  return { state, savedAt, error };
}

function SaveIndicator({ s, at, error }: { s: SaveState; at: Date | null; error: string }) {
  const t = at?.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }).replace(':', '.');
  const label = { idle: 'Semua perubahan tersimpan', dirty: 'Perubahan belum disimpan', saving: 'Menyimpan…', saved: `Tersimpan ${t}`, offline: 'Offline — disimpan di perangkat ini', error }[s];
  return <span className={cx('text-[13px] font-mono', s === 'error' ? 'text-danger' : s === 'offline' ? 'text-accent' : 'text-muted')} role="status" aria-live="polite">{label}</span>;
}

// ---------- Live preview: komponen tema yang sama dengan halaman publik ----------
function Preview({ data }: { data: PageData }) {
  const [Comp, setComp] = useState<ComponentType<ThemeProps> | null>(null);
  const screen = useRef<HTMLDivElement>(null);
  useEffect(() => { let live = true; (loadTheme[data.theme] ?? loadTheme.botanikal)().then((m) => live && setComp(() => m.default)); return () => { live = false; }; }, [data.theme]);
  return (
    <div className="w-[390px] max-w-full h-[780px] border-[10px] border-ink rounded-[44px] overflow-hidden bg-black mx-auto">
      <div ref={screen} className="h-full overflow-y-auto overflow-x-hidden relative [--tg-cover-h:760px] [&_.tg-music]:absolute">
        {Comp ? <Comp key={data.theme} data={data} scrollRoot={screen} editor /> : <Spinner />}
      </div>
    </div>
  );
}

// ---------- Upload foto: signature dari Go, file langsung ke Cloudinary ----------
function PhotoSlot({ inv, label, photo, onChange, cloud, ratio = 'aspect-[4/5]' }: { inv: Inv; label: string; photo?: Photo; onChange: (p?: Photo) => void; cloud: string; ratio?: string }) {
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState('');
  const fileRef = useRef<HTMLInputElement>(null);
  const src = photo ? cloudinaryURL(cloud, photo, 480) : undefined;

  const upload = async (f: File) => {
    setErr('');
    if (!ALLOWED.includes(f.type) && !/\.(heic|heif)$/i.test(f.name)) { setErr('Format harus JPG, PNG, atau HEIC.'); return; }
    if (f.size > 20 * 1024 * 1024) { setErr('Ukuran maksimal 20 MB.'); return; }
    setBusy(true);
    try {
      const t = await api<{ upload_url: string; fields: Record<string, string> }>('POST', '/media/sign', { invitation_id: inv.id }, inv.id);
      const fd = new FormData();
      Object.entries(t.fields).forEach(([k, v]) => fd.append(k, v));
      fd.append('file', f);
      const res = await fetch(t.upload_url, { method: 'POST', body: fd });
      const j = await res.json();
      if (!res.ok) throw new Error(j.error?.message || 'Upload ke Cloudinary gagal');
      await api('POST', `/invitations/${inv.id}/media`, { public_id: j.public_id, width: j.width, height: j.height }, inv.id);
      onChange({ public_id: j.public_id, alt: label });
    } catch (e) { setErr((e as Error).message === 'Failed to fetch' ? 'Tidak bisa menghubungi Cloudinary. Periksa koneksi atau kredensial.' : (e as Error).message); }
    finally { setBusy(false); }
  };

  // Focal point manual: klik pada foto untuk menentukan titik fokus crop.
  const focal = (e: React.MouseEvent<HTMLDivElement>) => {
    if (!photo?.public_id) return;
    const r = e.currentTarget.getBoundingClientRect();
    onChange({ ...photo, focal_x: (e.clientX - r.left) / r.width, focal_y: (e.clientY - r.top) / r.height });
  };

  return (
    <div>
      <div onClick={focal} className={cx('relative bg-line/60 border border-line rounded-md overflow-hidden flex items-end p-2', ratio, photo?.public_id && 'cursor-crosshair')}>
        {src ? <img src={src} alt={label} className="absolute inset-0 w-full h-full object-cover" style={{ objectPosition: focalPosition(photo) }} /> : <span className="font-mono text-[11px] text-muted">[{label}]</span>}
        {photo?.focal_x != null && <span className="absolute w-4 h-4 -ml-2 -mt-2 rounded-full border-2 border-raised shadow-[0_0_0_1px_#1D1B18]" style={{ left: `${photo.focal_x * 100}%`, top: `${(photo.focal_y ?? .5) * 100}%` }} />}
      </div>
      <div className="flex items-center justify-between mt-2 gap-2">
        <span className="text-[13px] font-medium truncate">{label}</span>
        <div className="flex gap-3">
          {photo && <button type="button" className="text-[13px] text-muted underline" onClick={() => onChange(undefined)}>Hapus</button>}
          <button type="button" className="text-[13px] text-accent underline underline-offset-4" disabled={busy} onClick={() => fileRef.current?.click()}>{busy ? 'Mengunggah…' : photo ? 'Ganti' : 'Unggah'}</button>
        </div>
      </div>
      <input ref={fileRef} type="file" accept="image/jpeg,image/png,image/heic,image/heif,.heic" hidden onChange={(e) => e.target.files?.[0] && upload(e.target.files[0])} />
      {err && <p className="text-xs text-danger mt-1">{err}</p>}
    </div>
  );
}

// ---------- Helper tanggal untuk form acara ----------
const OFF: Record<string, string> = { WIB: '+07:00', WITA: '+08:00', WIT: '+09:00' };
const splitISO = (iso?: string) => (iso ? { d: iso.slice(0, 10), t: iso.slice(11, 16) } : { d: '', t: '' });
const joinISO = (d: string, t: string, tz: string) => (d && t ? `${d}T${t}:00${OFF[tz] ?? '+07:00'}` : '');

export default function Editor({ id }: { id: string }) {
  const { user } = useAuth();
  const themes = useThemes();
  const [inv, setInv] = useState<Inv | null>(null);
  const [c, setC] = useState<InvitationContent | null>(null);
  const [theme, setTheme] = useState('botanikal');
  const [palette, setPalette] = useState('default');
  const [slug, setSlug] = useState('');
  const [indexable, setIndexable] = useState(false);
  const [step, setStep] = useState(0);
  const [showPreview, setShowPreview] = useState(false);
  const [loadErr, setLoadErr] = useState('');
  const [msg, setMsg] = useState('');

  useEffect(() => {
    api<Inv>('GET', `/invitations/${id}`, undefined, id).then((x) => {
      let content = x.content;
      try { const off = JSON.parse(localStorage.getItem(`tg_offline_${id}`) || 'null'); if (off && off.at > new Date(x.updated_at).getTime() && off.body.content) content = off.body.content; } catch { /* */ }
      setInv(x); setC(content); setTheme(x.theme); setPalette(x.palette); setSlug(x.slug); setIndexable(x.indexable);
    }).catch((e) => setLoadErr((e as Error).message));
  }, [id]);

  // Link peta yang belum lengkap atau bukan https tidak ikut disimpan (server menolaknya), supaya isian lain tetap tersimpan.
  const content = c && { ...c, events: c.events?.map((e) => ({ ...e, maps_url: httpsLink(e.maps_url) })) };
  const payload = content ? { content, theme, palette, ...(slug !== inv?.slug && slug.length >= 3 ? { slug } : {}), indexable } : null;
  const save = useAutosave(inv, payload);

  if (loadErr) return <Shell><Notice tone="error">{loadErr}</Notice></Shell>;
  if (!inv || !c || !themes) return <Shell><Spinner /></Shell>;
  if (inv.status === 'archived' || Object.keys(c).length === 0) return <Shell><Notice tone="error">Undangan ini sudah dihapus dan tidak bisa diedit. <a className="underline" href="/app/tema">Buat undangan baru</a>.</Notice></Shell>;
  const th = themes.find((t) => t.slug === theme);
  const pal = th?.palettes.find((p) => p.key === palette) ?? th?.palettes[0];

  const set = (fn: (d: InvitationContent) => void) => setC((prev) => { const n = structuredClone(prev!); fn(n); return n; });
  const spec = inv.package_spec;
  const isDraft = inv.status === 'draft' || inv.status === 'pending_payment';
  const lim = (n: number) => (isDraft || n < 0 ? Infinity : n);
  const data: PageData = { slug: inv.slug, theme: th?.layout ?? 'botanikal', palette, vars: pal?.vars ?? {}, ornaments: th?.ornaments ?? null, preview: isDraft, branding: true, content: c, guest: { name: 'Bapak Andi Pratama & Keluarga', pax_quota: 2, token: '' }, api: '', cloud: inv.cloud };

  const updEvent = (i: number, patch: Partial<EventItem>) => set((d) => { d.events[i] = { ...d.events[i], ...patch }; });
  const updGift = (i: number, patch: Partial<Gift>) => set((d) => { d.gifts[i] = { ...d.gifts[i], ...patch }; });

  return (
    <Shell wide crumbs={<><a href="/app/">Undangan saya</a> / Editor</>}>
      {!user && <div className="mb-5"><Notice>Draft ini tersimpan di perangkat dan server tanpa akun. <a className="text-accent underline" href="/app/masuk">Masuk untuk menyimpan ke akun Anda</a> sebelum membagikan atau membayar.</Notice></div>}
      <div className="flex flex-wrap items-center gap-x-6 gap-y-3 mb-6 pb-5 border-b border-line">
        <div>
          <div className="flex items-center gap-3"><StatusBadge s={inv.status} /><span className="font-mono text-xs text-muted">{isDraft ? 'Pratinjau gratis' : `Paket ${spec.name}`}</span></div>
          <h1 className="font-display text-[36px] leading-10 mt-1">{c.couple.groom.short || 'Mempelai'} &amp; {c.couple.bride.short || 'Mempelai'}</h1>
        </div>
        <div className="flex items-center gap-2">
          <label className="text-xs font-semibold uppercase tracking-[.06em] text-muted" htmlFor="tema">Tema</label>
          <select id="tema" className={cx(inputCls, 'h-9 w-52 text-sm')} value={theme} onChange={(e) => { const t = themes.find((x) => x.slug === e.target.value);
              setTheme(e.target.value); setPalette(t?.default_palette ?? ''); }}>
            {[...new Set(themes.map((t) => t.collection))].map((col) => <optgroup key={col} label={col}>{themes.filter((t) => t.collection === col).map((t) => <option key={t.slug} value={t.slug}>{t.name}</option>)}</optgroup>)}
            {!th && <option value={theme}>{theme} (nonaktif)</option>}
          </select>
        </div>
        <div className="flex items-center gap-1.5" role="group" aria-label="Palet">
          {(th?.palettes ?? []).map((p) => <button key={p.key} type="button" aria-pressed={pal?.key === p.key} onClick={() => setPalette(p.key)}
            className={cx('h-9 pl-2 pr-3 rounded-full border text-[13px] inline-flex items-center gap-2', pal?.key === p.key ? 'bg-ink text-paper border-ink' : 'border-line text-muted hover:border-ink')}>
            <span className="flex">{Object.values(p.vars).slice(0, 3).map((col, i) => <span key={i} className="w-3.5 h-3.5 rounded-full border border-white/60 -ml-1 first:ml-0" style={{ background: col }} />)}</span>{p.label}</button>)}
        </div>
        <div className="ml-auto flex flex-wrap justify-end items-center gap-3">
          <SaveIndicator s={save.state} at={save.savedAt} error={save.error} />
          <Button size="sm" className="lg:hidden" onClick={() => setShowPreview((v) => !v)}>{showPreview ? 'Tutup pratinjau' : 'Pratinjau'}</Button>
          <Button size="sm" onClick={() => window.open('/' + inv.slug, '_blank')}>Buka link</Button>
          {isDraft && <Button size="sm" variant="primary" onClick={() => go(`/paket/${inv.id}`)}>Aktifkan undangan</Button>}
        </div>
      </div>

      <div className="grid lg:grid-cols-[minmax(0,1fr)_430px] gap-10 items-start">
        <div className={cx(showPreview && 'hidden lg:block')}>
          <ol className="grid grid-cols-5 border border-line rounded-md overflow-hidden mb-8" aria-label="Langkah">
            {STEPS.map((s, i) => <li key={s}><button type="button" onClick={() => setStep(i)} aria-current={step === i ? 'step' : undefined}
              className={cx('w-full h-14 text-left px-3 sm:px-4 border-r border-line last:border-r-0', step === i ? 'bg-ink text-paper' : 'bg-raised hover:bg-paper')}>
              <span className={cx('block font-mono text-[11px]', step === i ? 'text-paper/70' : 'text-accent')}>{String(i + 1).padStart(2, '0')}</span>
              <span className="block text-[13px] sm:text-sm font-medium truncate">{s}{i === 3 && <span className="opacity-60"> (opsional)</span>}</span></button></li>)}
          </ol>

          {step === 0 && (
            <div className="space-y-8">
              {(['groom', 'bride'] as const).map((k) => (
                <fieldset key={k} className="grid sm:grid-cols-[1fr_160px] gap-4">
                  <legend className="font-display text-[26px] mb-3">{k === 'groom' ? 'Mempelai pria' : 'Mempelai wanita'}</legend>
                  <Field label="Nama lengkap"><Input value={c.couple[k].name} onChange={(e) => set((d) => { d.couple[k].name = e.target.value; })} /></Field>
                  <Field label="Nama panggilan"><Input value={c.couple[k].short} onChange={(e) => set((d) => { d.couple[k].short = e.target.value; })} /></Field>
                  <div className="sm:col-span-2"><Field label="Keterangan orang tua"><Input value={c.couple[k].parents} onChange={(e) => set((d) => { d.couple[k].parents = e.target.value; })} /></Field></div>
                </fieldset>
              ))}
              <div className="grid sm:grid-cols-2 gap-4">
                <Field label="Kota"><Input value={c.city} onChange={(e) => set((d) => { d.city = e.target.value; })} /></Field>
              </div>
              <div>
                <p className="text-[13px] font-medium mb-2">Salam</p>
                <div className="flex flex-wrap gap-2 mb-3">
                  {SALAM_PRESETS.map(([nama, buka, tutup]) => (
                    <button key={nama} type="button" className={cx('h-8 px-3 rounded-full border text-[13px]', c.salam === buka && c.salam_penutup === tutup ? 'border-accent text-accent' : 'border-line text-muted')}
                      onClick={() => set((d) => { d.salam = buka; d.salam_penutup = tutup; })}>{nama}</button>
                  ))}
                </div>
                <div className="grid sm:grid-cols-2 gap-4">
                  <Field label="Salam pembuka"><Input placeholder={c.salam === undefined ? 'Bawaan template' : 'Tanpa salam'} value={c.salam ?? ''} onChange={(e) => set((d) => { d.salam = e.target.value; })} /></Field>
                  <Field label="Salam penutup"><Input placeholder={c.salam_penutup === undefined ? 'Bawaan template' : 'Tanpa salam'} value={c.salam_penutup ?? ''} onChange={(e) => set((d) => { d.salam_penutup = e.target.value; })} /></Field>
                </div>
              </div>
              <Field label="Kalimat pembuka"><Textarea value={c.intro} onChange={(e) => set((d) => { d.intro = e.target.value; })} /></Field>
              <div className="grid sm:grid-cols-[1fr_200px] gap-4">
                <Field label="Kutipan (opsional)"><Textarea value={c.quote?.Text ?? ''} onChange={(e) => set((d) => { d.quote = { Text: e.target.value, Source: d.quote?.Source ?? '' }; })} /></Field>
                <Field label="Sumber kutipan"><Input value={c.quote?.Source ?? ''} onChange={(e) => set((d) => { d.quote = { Text: d.quote?.Text ?? '', Source: e.target.value }; })} /></Field>
              </div>
            </div>
          )}

          {step === 1 && (
            <div className="space-y-6">
              {c.events.map((e, i) => {
                const s = splitISO(e.start), en = splitISO(e.end);
                return (
                  <Card key={e.id} className="p-5">
                    <div className="flex items-center justify-between mb-4"><span className="font-mono text-xs text-accent">Sesi {String(i + 1).padStart(2, '0')}</span>
                      {c.events.length > 1 && <Button variant="text" size="sm" onClick={() => set((d) => { d.events.splice(i, 1); })}>Hapus sesi</Button>}</div>
                    <div className="grid sm:grid-cols-4 gap-4">
                      <div className="sm:col-span-2"><Field label="Nama sesi"><Input value={e.name} onChange={(x) => updEvent(i, { name: x.target.value })} /></Field></div>
                      <Field label="Tanggal"><Input type="date" value={s.d} onChange={(x) => updEvent(i, { start: joinISO(x.target.value, s.t, e.tz), end: e.end ? joinISO(x.target.value, en.t, e.tz) : undefined })} /></Field>
                      <Field label="Zona waktu"><select className={inputCls} value={e.tz} onChange={(x) => { const tz = x.target.value as EventItem['tz']; updEvent(i, { tz, start: joinISO(s.d, s.t, tz), end: e.end ? joinISO(s.d, en.t, tz) : undefined }); }}>
                        <option>WIB</option><option>WITA</option><option>WIT</option></select></Field>
                      <Field label="Mulai"><Input type="time" value={s.t} onChange={(x) => updEvent(i, { start: joinISO(s.d, x.target.value, e.tz) })} /></Field>
                      <Field label="Selesai (opsional)"><Input type="time" value={en.t} onChange={(x) => updEvent(i, { end: x.target.value ? joinISO(s.d, x.target.value, e.tz) : undefined })} /></Field>
                      <div className="sm:col-span-2"><Field label="Nama tempat"><Input value={e.venue} onChange={(x) => updEvent(i, { venue: x.target.value })} /></Field></div>
                      <div className="sm:col-span-2"><Field label="Alamat"><Input value={e.address} onChange={(x) => updEvent(i, { address: x.target.value })} /></Field></div>
                      <div className="sm:col-span-2"><Field label="Link Google Maps" error={e.maps_url && !httpsLink(e.maps_url) ? 'Link harus diawali https://' : undefined}><Input value={e.maps_url ?? ''} onChange={(x) => updEvent(i, { maps_url: x.target.value })} /></Field></div>
                    </div>
                  </Card>
                );
              })}
              <Button size="sm" disabled={c.events.length >= lim(spec.sessions)} onClick={() => set((d) => { d.events.push({ id: 'sesi' + (d.events.length + 1), name: 'Ngunduh mantu', start: d.events[0]?.start ?? '', tz: 'WIB', venue: '', address: '' }); })}>
                Tambah sesi {spec.sessions > 0 && !isDraft ? `(maks. ${spec.sessions})` : ''}</Button>
              <div className="grid sm:grid-cols-2 gap-4 pt-2">
                <Field label="Batas konfirmasi RSVP"><Input type="date" value={c.rsvp_deadline ?? ''} onChange={(e) => set((d) => { d.rsvp_deadline = e.target.value; })} /></Field>
                <Field label="Dress code (opsional)"><Input value={c.dress_code ?? ''} onChange={(e) => set((d) => { d.dress_code = e.target.value; })} /></Field>
              </div>
              <h2 className="font-display text-[26px] pt-4">Amplop digital</h2>
              {c.gifts.map((g, i) => (
                <div key={i} className="grid sm:grid-cols-[140px_1fr_1fr_auto] gap-3 items-end">
                  <Field label="Bank / e-wallet"><Input value={g.provider} onChange={(e) => updGift(i, { provider: e.target.value })} /></Field>
                  <Field label="Nomor"><Input inputMode="numeric" className="font-mono" value={g.number} onChange={(e) => updGift(i, { number: e.target.value.replace(/[^\d]/g, '') })} /></Field>
                  <Field label="Atas nama"><Input value={g.holder} onChange={(e) => updGift(i, { holder: e.target.value })} /></Field>
                  <Button size="sm" variant="text" onClick={() => set((d) => { d.gifts.splice(i, 1); })}>Hapus</Button>
                </div>
              ))}
              <Button size="sm" disabled={c.gifts.length >= lim(spec.gift_accounts)} onClick={() => set((d) => { d.gifts.push({ provider: '', number: '', holder: '' }); })}>Tambah rekening</Button>
              {!isDraft && spec.gift_accounts >= 0 && c.gifts.length >= spec.gift_accounts && <p className="text-xs text-muted">Paket {spec.name} maksimal {spec.gift_accounts} rekening. <a className="text-accent underline" href={`/app/paket/${inv.id}`}>Upgrade</a></p>}
            </div>
          )}

          {step === 2 && (
            <div className="space-y-8">
              <Notice>Foto diunggah langsung dari HP ke Cloudinary (JPG, PNG, HEIC, maks. 20 MB), tanpa perlu dikecilkan. Klik foto untuk mengatur titik fokus crop.</Notice>
              <div className="grid grid-cols-2 sm:grid-cols-3 gap-5">
                <PhotoSlot inv={inv} cloud={inv.cloud} label="Foto sampul" photo={c.cover} onChange={(p) => set((d) => { d.cover = p; })} />
                <PhotoSlot inv={inv} cloud={inv.cloud} label="Foto pria" photo={c.couple.groom.photo} onChange={(p) => set((d) => { d.couple.groom.photo = p; })} />
                <PhotoSlot inv={inv} cloud={inv.cloud} label="Foto wanita" photo={c.couple.bride.photo} onChange={(p) => set((d) => { d.couple.bride.photo = p; })} />
              </div>
              <div>
                <div className="flex items-baseline justify-between mb-3"><h2 className="font-display text-[26px]">Galeri</h2><span className="font-mono text-xs text-muted">{c.gallery.length}{isDraft ? '' : ` / ${spec.gallery}`} foto</span></div>
                <div className="grid grid-cols-3 sm:grid-cols-4 gap-4">
                  {c.gallery.map((p, i) => <PhotoSlot key={i} inv={inv} cloud={inv.cloud} ratio="aspect-square" label={`Foto ${i + 1}`} photo={p.public_id || p.url ? p : undefined}
                    onChange={(np) => set((d) => { if (np) d.gallery[i] = np; else d.gallery.splice(i, 1); })} />)}
                  <button type="button" disabled={!isDraft && c.gallery.length >= spec.gallery} onClick={() => set((d) => { d.gallery.push({ alt: `Foto ${d.gallery.length + 1}` }); })}
                    className="aspect-square border border-dashed border-line rounded-md text-sm text-muted hover:border-ink">+ Slot foto</button>
                </div>
              </div>
              <div className="grid sm:grid-cols-2 gap-4">
                <Field label="Keterangan galeri"><Input value={c.gallery_note ?? ''} onChange={(e) => set((d) => { d.gallery_note = e.target.value; })} /></Field>
                <Field label="Kredit fotografer"><Input value={c.gallery_credit ?? ''} onChange={(e) => set((d) => { d.gallery_credit = e.target.value; })} /></Field>
              </div>
            </div>
          )}

          {step === 3 && (
            <div className="space-y-5">
              <p className="text-muted">Bagian cerita tampil di undangan hanya bila diisi.</p>
              {(c.story ?? []).map((s, i) => (
                <Card key={i} className="p-5 grid sm:grid-cols-[120px_1fr] gap-4">
                  <Field label="Tahun"><Input value={s.Year} onChange={(e) => set((d) => { d.story![i].Year = e.target.value; })} /></Field>
                  <Field label="Judul"><Input value={s.Title} onChange={(e) => set((d) => { d.story![i].Title = e.target.value; })} /></Field>
                  <div className="sm:col-span-2"><Field label="Cerita"><Textarea value={s.Text} onChange={(e) => set((d) => { d.story![i].Text = e.target.value; })} /></Field></div>
                  <div><Button variant="text" size="sm" onClick={() => set((d) => { d.story!.splice(i, 1); })}>Hapus</Button></div>
                </Card>
              ))}
              <Button size="sm" onClick={() => set((d) => { d.story = [...(d.story ?? []), { Year: '', Title: '', Text: '' }]; })}>Tambah babak cerita</Button>
            </div>
          )}

          {step === 4 && (
            <div className="space-y-8">
              <Field label="Musik latar" hint="Musik baru diputar setelah tamu menekan &quot;Buka undangan&quot;, tidak pernah otomatis.">
                <select className={inputCls} value={c.music?.URL ?? ''} onChange={(e) => set((d) => { const m = MUSIC.find((x) => x.URL === e.target.value)!; d.music = m.URL ? m : undefined; })}>
                  {MUSIC.map((m) => <option key={m.URL} value={m.URL}>{m.Title}</option>)}
                </select>
              </Field>
              <Field label="Alamat undangan" hint="Huruf kecil, angka, dan tanda hubung.">
                <div className="flex items-center"><span className="h-11 px-3 inline-flex items-center border border-r-0 border-line rounded-l-md bg-paper text-sm text-muted">{location.host}/</span>
                  <Input className="rounded-l-none" value={slug} onChange={(e) => setSlug(e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, '-'))} /></div>
              </Field>
              <label className="flex gap-3 items-start">
                <input type="checkbox" className="mt-1 w-4 h-4 accent-[#A8462A]" checked={indexable} onChange={(e) => setIndexable(e.target.checked)} />
                <span><b className="text-sm">Tampilkan di Google</b><span className="block text-sm text-muted">Bawaan: tidak. Halaman undangan tidak diindeks mesin pencari dan data tamu tidak pernah ada di HTML publik.</span></span>
              </label>
            </div>
          )}

          <div className="flex justify-between mt-10 pt-6 border-t border-line">
            <Button disabled={step === 0} onClick={() => setStep((s) => s - 1)}>Kembali</Button>
            {step < STEPS.length - 1 ? <Button variant="primary" onClick={() => setStep((s) => s + 1)}>Lanjut: {STEPS[step + 1]}</Button>
              : <Button variant="primary" onClick={async () => {
                if (!user) { go('/masuk'); return; }
                try { const r = await api<{ needs_payment: boolean }>('POST', `/invitations/${inv.id}/publish`, {}); r.needs_payment ? go(`/paket/${inv.id}`) : setMsg('Perubahan sudah tayang.'); }
                catch (e) { setMsg((e as Error).message); }
              }}>{isDraft ? 'Selesai, pilih paket' : 'Terbitkan perubahan'}</Button>}
          </div>
          {msg && <div className="mt-4"><Notice>{msg}</Notice></div>}
        </div>
        <aside className={cx('lg:sticky lg:top-20', !showPreview && 'hidden lg:block')} aria-label="Pratinjau langsung">
          <p className="font-mono text-xs text-muted text-center mb-3">Pratinjau langsung · tamu contoh</p>
          <Preview data={data} />
        </aside>
      </div>
    </Shell>
  );
}

export { draftKeys };

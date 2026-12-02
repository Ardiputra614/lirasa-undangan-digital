import { useEffect, useState } from 'react';
import { api, draftKeys, STATUS_LABEL, useThemes, type Inv } from '../api';
import { Button, Card, Notice, Shell, Spinner, StatusBadge, fmtDate, go, useAuth } from '../ui';

export function Home() {
  const { user } = useAuth();
  const [list, setList] = useState<Inv[] | null>(null);
  
  // Superadmin redirect ke admin panel
  if (user?.role === 'superadmin') { go('/admin'); return null; }
  
  useEffect(() => { if (user) api<{ invitations: Inv[] }>('GET', '/invitations').then((r) => setList(r.invitations)); }, [user]);
  if (!user) { go('/masuk'); return null; }
  return (
    <Shell title="Undangan saya" actions={<Button variant="primary" onClick={() => go('/tema')}>Buat undangan baru</Button>}>
      {!list ? <Spinner /> : list.length === 0 ? <Notice>Belum ada undangan. Pilih tema untuk mulai, gratis sampai Anda siap membayar.</Notice> : (
        <div className="grid gap-4">
          {list.map((inv) => {
            const c = inv.content?.couple;
            return (
              <Card key={inv.id} className="p-5 grid md:grid-cols-[1fr_auto] gap-4 items-center">
                <div>
                  <div className="flex items-center gap-3 mb-1"><StatusBadge s={inv.status} /><span className="font-mono text-xs text-muted">{inv.package_spec.name} · tema {inv.theme}</span></div>
                  <h2 className="font-display text-[30px] leading-9">{c?.groom?.short} &amp; {c?.bride?.short}</h2>
                  <p className="text-sm text-muted">{location.host}/{inv.slug} · {inv.status === 'active' ? (inv.expires_at ? `aktif sampai ${fmtDate(inv.expires_at)}` : 'arsip selamanya') : STATUS_LABEL[inv.status]}</p>
                </div>
                <div className="flex gap-2 flex-wrap">
                  <Button size="sm" onClick={() => go(`/edit/${inv.id}`)}>Edit</Button>
                  <Button size="sm" onClick={() => go(`/tamu/${inv.id}`)}>Tamu</Button>
                  <Button size="sm" onClick={() => go(`/rsvp/${inv.id}`)}>RSVP</Button>
                  {inv.status === 'active' ? <Button size="sm" onClick={() => window.open('/' + inv.slug, '_blank')}>Lihat</Button>
                    : <Button size="sm" variant="primary" onClick={() => go(`/paket/${inv.id}`)}>Aktifkan</Button>}
                  {inv.status !== 'active' && (
                    <Button size="sm" variant="danger" onClick={async () => {
                      if (!confirm('Hapus undangan ini? Daftar tamu, RSVP, dan ucapan ikut terhapus, dan tagihan yang belum dibayar dibatalkan.')) return;
                      try { await api('DELETE', `/invitations/${inv.id}`); setList((l) => (l ?? []).filter((x) => x.id !== inv.id)); }
                      catch (e) { alert((e as Error).message); }
                    }}>Hapus</Button>
                  )}
                </div>
              </Card>
            );
          })}
        </div>
      )}
    </Shell>
  );
}

// "Pakai tema ini": langsung membuat draft tanpa login (US-01).
export function ThemePick() {
  const themes = useThemes();
  const [err, setErr] = useState('');
  const pick = async (slug: string) => {
    try {
      const inv = await api<Inv>('POST', '/invitations', { theme: slug });
      if (inv.draft_key) { draftKeys.set(inv.id, inv.draft_key); try { localStorage.setItem('tg_pending_draft', inv.id); } catch { /* */ } }
      go(`/edit/${inv.id}`);
    } catch (e) { setErr((e as Error).message); }
  };
  useEffect(() => { const t = new URLSearchParams(location.search).get('pakai'); if (t) pick(t); }, []);
  return (
    <Shell title="Pilih tema" crumbs={<a href="/app/">Undangan saya</a>}>
      <p className="text-muted mb-6 max-w-xl">Draft dibuat langsung, tanpa perlu masuk. Anda diminta masuk saat menyimpan pertama kali.</p>
      {err && <Notice tone="error">{err}</Notice>}
      {!themes ? <Spinner /> : [...new Set(themes.map((t) => t.collection))].map((col) => (
        <section key={col} className="mb-10">
          <h2 className="font-display text-[30px] mb-4">{col}</h2>
          <div className="grid md:grid-cols-3 gap-5">
            {themes.filter((t) => t.collection === col).map((t) => (
              <Card key={t.slug} className="overflow-hidden flex flex-col">
                <iframe title={`Demo ${t.name}`} src={`/demo-${t.slug}`} loading="lazy" className="w-full h-[420px] border-0 border-b border-line bg-paper" />
                <div className="p-5 flex flex-col gap-3 flex-1">
                  <div className="flex items-start justify-between gap-3">
                    <div><p className="font-mono text-xs text-muted">{t.palettes.length} palet</p><h3 className="font-display text-[28px] leading-8">{t.name}</h3></div>
                    <Button variant="primary" size="sm" onClick={() => pick(t.slug)}>Pakai tema ini</Button>
                  </div>
                  <p className="text-sm text-muted leading-6">{t.description}</p>
                </div>
              </Card>
            ))}
          </div>
        </section>
      ))}
    </Shell>
  );
}

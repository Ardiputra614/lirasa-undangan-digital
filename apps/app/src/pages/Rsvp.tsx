import { useEffect, useState } from 'react';
import { api, type Inv } from '../api';
import { Badge, Button, Card, Notice, Shell, Spinner, fmtDateTime, useHalaman } from '../ui';

type R = { id: string; name: string; status: 'hadir' | 'tidak' | 'ragu'; pax: number; message?: string; updated_at: string };
type W = { id: string; name: string; message: string; is_hidden: boolean; created_at: string };
const LBL = { hadir: 'Hadir', tidak: 'Tidak hadir', ragu: 'Masih ragu' } as const;

export default function Rsvp({ id }: { id: string }) {
  const [inv, setInv] = useState<Inv | null>(null);
  const [data, setData] = useState<{ rsvps: R[]; summary: Record<string, number> } | null>(null);
  const [wishes, setWishes] = useState<W[]>([]);
  const [filter, setFilter] = useState<'semua' | R['status']>('semua');
  const [err, setErr] = useState('');
  const load = () => Promise.all([
    api('GET', `/invitations/${id}/rsvps`).then(setData),
    api<{ wishes: W[] }>('GET', `/invitations/${id}/wishes`).then((r) => setWishes(r.wishes)),
  ]);
  useEffect(() => { api<Inv>('GET', `/invitations/${id}`).then(setInv); load(); const t = setInterval(load, 15000); return () => clearInterval(t); }, [id]);
  const baris = useHalaman((data?.rsvps ?? []).filter((r) => filter === 'semua' || r.status === filter));
  const ucapan = useHalaman(wishes);
  if (!inv || !data) return <Shell><Spinner /></Shell>;
  const s = data.summary;
  const couple = `${inv.content.couple.groom.short} & ${inv.content.couple.bride.short}`;

  const exportXlsx = async () => {
    setErr('');
    const res = await fetch(`/api/v1/invitations/${id}/rsvps.xlsx`, { credentials: 'same-origin' });
    if (!res.ok) { setErr((await res.json()).error); return; }
    const a = document.createElement('a'); a.href = URL.createObjectURL(await res.blob()); a.download = `rsvp-${inv.slug}.xlsx`; a.click();
  };
  const toggle = async (w: W) => { await api('PATCH', `/invitations/${id}/wishes/${w.id}`, { is_hidden: !w.is_hidden }); load(); };

  return (
    <Shell title="RSVP & ucapan" crumbs={<><a href="#/">Undangan saya</a> / {couple}</>}
      actions={<><Button size="sm" onClick={() => (location.hash = `/tamu/${id}`)}>Kelola tamu</Button><Button size="sm" variant="primary" onClick={exportXlsx}>Export Excel</Button></>}>
      {err && <div className="mb-5"><Notice tone="error">{err}</Notice></div>}
      <div className="grid grid-cols-2 md:grid-cols-5 border border-line rounded-md mb-8 bg-raised">
        {[['Hadir', s.hadir, 'text-sage'], ['Tidak hadir', s.tidak, 'text-danger'], ['Masih ragu', s.ragu, 'text-muted'], ['Total orang hadir', s.pax, 'text-ink'], ['Tamu membuka', `${s.opened}/${s.guests}`, 'text-ink']].map(([l, v, c]) => (
          <div key={l as string} className="p-4 sm:p-5 border-r border-b md:border-b-0 border-line last:border-r-0"><span className="block text-xs font-semibold uppercase tracking-[.06em] text-muted">{l}</span><b className={`font-display font-normal text-[44px] leading-[48px] ${c}`}>{v}</b></div>
        ))}
      </div>
      <div className="grid lg:grid-cols-[minmax(0,1fr)_380px] gap-8 items-start">
        <section>
          <div className="flex gap-2 mb-3" role="group" aria-label="Saring">
            {(['semua', 'hadir', 'tidak', 'ragu'] as const).map((f) => <button key={f} aria-pressed={filter === f} onClick={() => setFilter(f)}
              className={`h-9 px-3 rounded-full border text-[13px] ${filter === f ? 'bg-ink text-paper border-ink' : 'border-line text-muted'}`}>{f === 'semua' ? 'Semua' : LBL[f]}</button>)}
          </div>
          <Card className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead><tr className="text-left text-xs uppercase tracking-[.06em] text-muted border-b border-line"><th className="font-semibold px-4 py-3">Nama</th><th className="font-semibold px-2 py-3">Kehadiran</th><th className="font-semibold px-2 py-3">Orang</th><th className="font-semibold px-4 py-3">Diperbarui</th></tr></thead>
              <tbody>{baris.isi.map((r) => <tr key={r.id} className="border-b border-line last:border-b-0">
                <td className="px-4 py-3"><b className="font-medium">{r.name}</b>{r.message && <span className="block text-muted text-[13px] mt-0.5 line-clamp-1">“{r.message}”</span>}</td>
                <td className="px-2 py-3"><Badge tone={r.status}>{LBL[r.status]}{r.status === 'hadir' ? ` · ${r.pax}` : ''}</Badge></td>
                <td className="px-2 py-3 font-mono">{r.pax}</td><td className="px-4 py-3 text-muted text-[13px]">{fmtDateTime(r.updated_at)}</td></tr>)}
                {baris.isi.length === 0 && <tr><td colSpan={4} className="px-4 py-10 text-center text-muted">Belum ada konfirmasi.</td></tr>}
              </tbody>
            </table>
          </Card>
          {baris.nav}
        </section>
        <aside>
          <h2 className="font-display text-[28px] mb-3">Moderasi ucapan</h2>
          <p className="text-sm text-muted mb-4">Ucapan dengan kata kasar disembunyikan otomatis. Anda bisa menampilkan atau menyembunyikan kapan saja.</p>
          <div className="space-y-3">{ucapan.isi.map((w) => (
            <Card key={w.id} className={`p-4 ${w.is_hidden ? 'opacity-70 border-dashed' : ''}`}>
              <div className="flex justify-between gap-3"><b className="text-sm">{w.name}</b>{w.is_hidden && <Badge tone="tidak">Disembunyikan</Badge>}</div>
              <p className="text-sm leading-6 mt-1">{w.message}</p>
              <div className="flex justify-between items-center mt-2"><span className="font-mono text-[11px] text-muted">{fmtDateTime(w.created_at)}</span>
                <Button variant="text" size="sm" onClick={() => toggle(w)}>{w.is_hidden ? 'Tampilkan' : 'Sembunyikan'}</Button></div>
            </Card>))}</div>
          {ucapan.nav}
        </aside>
      </div>
    </Shell>
  );
}

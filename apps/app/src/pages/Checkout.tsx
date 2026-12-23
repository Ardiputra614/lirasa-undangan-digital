import { useEffect, useState } from 'react';
import { PACKAGES, RANK, rupiah } from '@lirasa/schema';
import { api, payAgain, type Inv } from '../api';
import { Button, Card, Field, Input, Notice, Shell, Spinner, StatusBadge, cx, fmtDate, go, useAuth, paketPilihan } from '../ui';


export function Checkout({ id }: { id: string }) {
  const { user } = useAuth();
  const [inv, setInv] = useState<Inv | null>(null);
  // Paket yang diklik di halaman harga sudah terpilih di sini.
  const [pkg, setPkg] = useState(() => PACKAGES.find((p) => p.price > 0 && p.code === paketPilihan.ambil())?.code ?? 'esensial');
  const [promo, setPromo] = useState('');
  const [promoRes, setPromoRes] = useState<{ discount: number; code: string } | null>(null);
  const [err, setErr] = useState('');
  const [busy, setBusy] = useState(false);
  const [pending, setPending] = useState<{ reference_id: string; payment_url?: string; expires_at: string } | null>(null);
  // Pilihan "bayar dari luar negeri": kartu kredit/debit internasional lewat Midtrans, hanya bila server menyediakannya.
  const [cardIntl, setCardIntl] = useState(false);
  const [intl, setIntl] = useState(false);
  useEffect(() => { api<{ payment?: { card_intl?: boolean } }>('GET', '/packages').then((r) => setCardIntl(!!r.payment?.card_intl)).catch(() => setCardIntl(false)); }, []);
  useEffect(() => { api<Inv>('GET', `/invitations/${id}`).then((x) => { setInv(x); if (x.status === 'active') setPkg('signature'); }); }, [id]);
  useEffect(() => {
    if (!user) return;
    api<{ orders: { reference_id: string; invitation_id: string; status: string; payment_url?: string; expires_at: string }[] }>('GET', '/orders')
      .then((r) => setPending(r.orders.find((o) => o.invitation_id === id && o.status === 'pending' && o.payment_url && new Date(o.expires_at).getTime() > Date.now()) ?? null))
      .catch(() => setPending(null));
  }, [id, user]);
  if (!user) { go('/masuk'); return null; }
  if (!inv) return <Shell><Spinner /></Shell>;

  const active = inv.status === 'active';
  const sel = PACKAGES.find((p) => p.code === pkg)!;
  const upgradable = !active || RANK[pkg] > RANK[inv.package];
  const archived = inv.status === 'archived';
  const price = !upgradable ? 0 : active ? sel.price - inv.package_spec.price : sel.price;
  const disc = promoRes?.discount ?? 0;

  const checkPromo = async () => {
    setErr('');
    try { setPromoRes(await api('POST', '/promo/check', { code: promo, package: pkg, invitation_id: id })); } catch (e) { setPromoRes(null); setErr((e as Error).message); }
  };
  const pay = async () => {
    setBusy(true); setErr('');
    try {
      const r = await api<{ order: { reference_id: string; payment_url?: string; status: string } }>('POST', '/orders', { invitation_id: id, package: pkg, promo: promoRes ? promo : '', international: cardIntl && intl });
      if (r.order.payment_url) location.href = r.order.payment_url; else go(`/bayar/${r.order.reference_id}`);
    } catch (e) { setErr((e as Error).message); setBusy(false); }
  };

  return (
    <Shell title={active ? 'Upgrade paket' : 'Aktifkan undangan'} crumbs={<><a href="/app/">Undangan saya</a> / Paket</>}>
      <p className="text-muted mb-6 max-w-2xl">{active ? 'Upgrade cukup bayar selisih; masa aktif dihitung dari pembayaran pertama.' : 'Bayar sekali per acara. Semua tema boleh dipakai di paket mana pun.'}</p>
      <div className="grid md:grid-cols-3 gap-4 mb-8" role="radiogroup" aria-label="Paket">
        {PACKAGES.filter((p) => p.price > 0).map((p) => (
          <button key={p.code} type="button" role="radio" aria-checked={pkg === p.code} disabled={active && RANK[p.code] <= RANK[inv.package]} onClick={() => { setPkg(p.code); setPromoRes(null); }}
            className={cx('text-left p-5 rounded-md border bg-raised flex flex-col disabled:opacity-50', pkg === p.code ? 'border-ink shadow-[inset_0_0_0_1px_#1D1B18]' : 'border-line hover:border-ink/50')}>
            <div className="flex justify-between items-center"><span className="font-display text-[28px]">{p.name}</span>{p.popular && <span className="font-mono text-[11px] text-accent">Paling laris</span>}</div>
            <b className="text-[22px] font-semibold mt-1">{rupiah(p.price)}</b>
            <p className="text-[13px] text-muted mt-1 mb-3">{p.tagline}</p>
            <ul className="text-[13px] leading-6 space-y-0.5 border-t border-line pt-3">{p.features.map((f) => <li key={f}>— {f}</li>)}</ul>
          </button>
        ))}
      </div>
      <div className="grid md:grid-cols-[1fr_380px] gap-8 items-start">
        <Card className="p-5">
          <div className="flex items-end gap-3">
            <div className="flex-1"><Field label="Kode promo"><Input className="font-mono uppercase" value={promo} onChange={(e) => { setPromo(e.target.value); setPromoRes(null); }} placeholder="PAMERAN10" /></Field></div>
            <Button disabled={!promo} onClick={checkPromo}>Pakai</Button>
          </div>
          {promoRes && <p className="text-sm text-sage mt-2">Kode {promoRes.code} berlaku: hemat {rupiah(promoRes.discount)}.</p>}
          <p className="text-[13px] text-muted mt-5 leading-6">Bayar dengan QRIS, Virtual Account, e-wallet, Alfamart/Indomaret, atau kartu. Undangan aktif otomatis setelah pembayaran terverifikasi. Refund penuh dalam 7 hari bila undangan belum dibuka lebih dari 20 tamu.</p>
          {cardIntl && (
            <label className="flex items-start gap-3 mt-4 text-sm cursor-pointer">
              <input type="checkbox" className="mt-1" checked={intl} onChange={(e) => setIntl(e.target.checked)} />
              <span>
                <b className="font-semibold">Bayar dari luar negeri</b> (kartu kredit/debit internasional Visa, Mastercard, JCB, Amex)
                <span className="block text-[13px] text-muted">Paying from abroad? Use an international card. Price is charged in Indonesian rupiah (IDR); your bank converts it to your currency.</span>
              </span>
            </label>
          )}
        </Card>
        <Card className="p-5">
          <h2 className="font-display text-[26px] mb-3">Ringkasan</h2>
          <dl className="text-sm space-y-2">
            <div className="flex justify-between"><dt>{active ? 'Selisih ke' : 'Paket'} {sel.name}</dt><dd className="font-mono">{rupiah(price)}</dd></div>
            {disc > 0 && <div className="flex justify-between text-sage"><dt>Promo</dt><dd className="font-mono">−{rupiah(disc)}</dd></div>}
            <div className="flex justify-between border-t border-line pt-3 text-base font-semibold"><dt>Total</dt><dd className="font-mono">{rupiah(Math.max(0, price - disc))}</dd></div>
          </dl>
          {archived
            ? <div className="mt-5"><Notice tone="error">Undangan ini sudah diarsipkan dan tidak bisa dibayar. Buat undangan baru untuk acara Anda.</Notice></div>
            : <Button variant="primary" className="w-full mt-5" disabled={busy || !upgradable} onClick={pay}>{busy ? 'Membuat tagihan…' : 'Bayar sekarang'}</Button>}
          {pending && !archived && (
            <div className="mt-3 text-sm">
              <Notice tone="muted">Anda punya tagihan yang belum dibayar, berlaku sampai {fmtDate(pending.expires_at)}.</Notice>
              <Button className="w-full mt-2" onClick={() => (location.href = pending.payment_url!)}>Lanjutkan pembayaran</Button>
              <a className="block text-center mt-2 text-accent underline underline-offset-4" href="/app/pesanan">Lihat semua pesanan</a>
            </div>
          )}
          {err && <div className="mt-3"><Notice tone="error">{err}</Notice></div>}
        </Card>
      </div>
    </Shell>
  );
}

// Halaman sukses: terbarui otomatis; server mengecek ulang ke gateway pembayaran (iPaymu, Midtrans, atau Tripay) setiap dipanggil.
export function PayStatus({ ref }: { ref: string }) {
  const [d, setD] = useState<any>(null);
  const [retrying, setRetrying] = useState(false);
  const [err, setErr] = useState('');
  useEffect(() => {
    let n = 0;
    const tick = () => api('GET', `/orders/${ref}`).then((r) => { setD(r); if (r.order.status === 'pending' && n++ < 60) t = setTimeout(tick, 3000); }).catch((e) => setErr(e.message));
    let t = setTimeout(tick, 0);
    return () => clearTimeout(t);
  }, [ref]);
  if (err) return <Shell><Notice tone="error">{err}</Notice></Shell>;
  if (!d) return <Shell><Spinner /></Shell>;
  const o = d.order, inv = d.invitation;
  const paid = o.status === 'paid';
  return (
    <Shell>
      <div className="max-w-xl mx-auto py-10">
        <p className="font-mono text-xs text-accent mb-3">{paid ? 'Pembayaran diterima' : o.status === 'pending' ? 'Menunggu pembayaran' : 'Tagihan ditutup'}</p>
        <h1 className="font-display text-[56px] leading-[56px] mb-4">{paid ? 'Undangan Anda sudah aktif.' : o.status === 'pending' ? 'Kami menunggu konfirmasi pembayaran.' : 'Tagihan kedaluwarsa.'}</h1>
        <p className="text-muted leading-7 mb-8">{paid ? `Watermark sudah hilang dan link siap dibagikan. Invoice dikirim ke email dan WhatsApp Anda.` : o.status === 'pending' ? 'Halaman ini terbarui otomatis. Status hanya berubah setelah pembayaran diverifikasi ulang ke penyedia pembayaran.' : 'Silakan buat tagihan baru dari halaman pembayaran.'}</p>
        <Card className="p-5 mb-6">
          <dl className="grid grid-cols-2 gap-y-3 text-sm">
            <dt className="text-muted">Nomor order</dt><dd className="font-mono">{o.reference_id}</dd>
            <dt className="text-muted">Paket</dt><dd className="capitalize">{o.package} {o.kind === 'upgrade' ? '(upgrade)' : o.kind === 'extend' ? '(perpanjang)' : ''}</dd>
            <dt className="text-muted">Dibayar</dt><dd className="font-mono">{rupiah(o.amount - o.discount)}</dd>
            <dt className="text-muted">Status</dt><dd><StatusBadge s={o.status} /></dd>
            <dt className="text-muted">Undangan</dt><dd><StatusBadge s={inv.status} /></dd>
            <dt className="text-muted">Aktif sampai</dt><dd>{inv.expires_at ? fmtDate(inv.expires_at) : paid ? 'Selamanya' : '—'}</dd>
          </dl>
        </Card>
        <div className="flex gap-3 flex-wrap">
          {paid ? <><Button variant="primary" onClick={() => go(`/tamu/${inv.id}`)}>Kirim ke tamu</Button><Button onClick={() => window.open('/' + inv.slug, '_blank')}>Lihat undangan</Button></>
            : o.status === 'pending' && o.payment_url ? <Button variant="primary" onClick={() => (location.href = o.payment_url)}>Lanjutkan pembayaran</Button>
              : <Button variant="primary" disabled={retrying} onClick={async () => { setRetrying(true); try { await payAgain({ ...o, invitation_id: inv.id }); } catch (e) { setErr((e as Error).message); setRetrying(false); } }}>{retrying ? 'Membuat tagihan…' : 'Bayar lagi'}</Button>}
        </div>
      </div>
    </Shell>
  );
}

import { useEffect, useState } from 'react';
import { rupiah } from '@lirasa/schema';
import { api, payAgain } from '../api';
import { Button, Card, Notice, Shell, Spinner, StatusBadge, fmtDate, go } from '../ui';

type Order = {
  reference_id: string; invitation_id: string; package: string; kind: string; amount: number; discount: number;
  status: string; promo_code?: string; payment_url?: string; expires_at: string; paid_at?: string; created_at: string;
};

const KIND: Record<string, string> = { new: '', upgrade: ' (upgrade)', extend: ' (perpanjang)' };

// Riwayat pesanan: tagihan yang belum dibayar bisa dilanjutkan atau dibatalkan, seperti di toko online.
export function Orders() {
  const [list, setList] = useState<Order[] | null>(null);
  const [err, setErr] = useState('');
  const load = () => api<{ orders: Order[] }>('GET', '/orders').then((r) => setList(r.orders)).catch((e) => setErr((e as Error).message));
  useEffect(() => { load(); }, []);

  const cancel = async (ref: string) => {
    if (!confirm('Batalkan tagihan ini? Anda bisa membuat tagihan baru kapan saja.')) return;
    setErr('');
    try { await api('POST', `/orders/${ref}/cancel`, {}); await load(); } catch (e) { setErr((e as Error).message); }
  };

  if (!list) return <Shell>{err ? <Notice tone="error">{err}</Notice> : <Spinner />}</Shell>;
  const now = Date.now();
  return (
    <Shell>
      <h1 className="font-display text-[40px] leading-[44px] mb-2">Pesanan saya</h1>
      <p className="text-muted mb-6">Riwayat tagihan dan pembayaran Anda.</p>
      {err && <div className="mb-4"><Notice tone="error">{err}</Notice></div>}
      {list.length === 0 && <Card className="p-5 text-muted">Belum ada pesanan.</Card>}
      <div className="space-y-3">
        {list.map((o) => {
          const live = o.status === 'pending' && new Date(o.expires_at).getTime() > now;
          const status = o.status === 'pending' && !live ? 'expired' : o.status;
          return (
            <Card key={o.reference_id} className="p-5">
              <div className="flex flex-wrap items-center gap-3 justify-between">
                <div>
                  <p className="font-mono text-xs text-muted">{o.reference_id}</p>
                  <p className="font-medium capitalize">{o.package}{KIND[o.kind] ?? ''}</p>
                  <p className="text-sm text-muted">Dibuat {fmtDate(o.created_at)}{live ? ` · bayar sebelum ${fmtDate(o.expires_at)}` : ''}</p>
                </div>
                <div className="text-right">
                  <p className="font-mono">{rupiah(Math.max(0, o.amount - o.discount))}</p>
                  <StatusBadge s={status} />
                </div>
              </div>
              <div className="flex gap-2 flex-wrap mt-4">
                {live && !o.payment_url && <Button size="sm" variant="primary" onClick={() => payAgain(o).catch((e) => setErr((e as Error).message))}>Bayar lagi</Button>}
                {live && o.payment_url && <Button size="sm" variant="primary" onClick={() => (location.href = o.payment_url!)}>Lanjutkan pembayaran</Button>}
                {live && <Button size="sm" variant="danger" onClick={() => cancel(o.reference_id)}>Batalkan</Button>}
                {live && <Button size="sm" onClick={() => go(`/bayar/${o.reference_id}`)}>Cek status</Button>}
                {status === 'paid' && <Button size="sm" onClick={() => go(`/bayar/${o.reference_id}`)}>Lihat detail</Button>}
                {(status === 'expired' || status === 'failed') && <Button size="sm" variant="primary" onClick={() => payAgain(o).catch((e) => setErr((e as Error).message))}>Bayar lagi</Button>}
              </div>
            </Card>
          );
        })}
      </div>
    </Shell>
  );
}

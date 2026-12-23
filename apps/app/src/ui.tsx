import { createContext, useContext, useEffect, useState, type ReactNode, type ButtonHTMLAttributes, type InputHTMLAttributes } from 'react';
import { api, type User } from './api';

// ---------- Router path (history API; server punya fallback SPA untuk /app/*) ----------
const pathOf = () => { const p = location.pathname.replace(/^\/app\/?/, '/'); return (p || '/') + location.search; };
export function usePath() {
  const [p, setP] = useState(pathOf);
  useEffect(() => { const f = () => setP(pathOf()); addEventListener('popstate', f); return () => removeEventListener('popstate', f); }, []);
  return p;
}
export const go = (p: string) => { history.pushState(null, '', '/app' + p); dispatchEvent(new PopStateEvent('popstate')); };

// ---------- Pilihan pengunjung sebelum punya akun ----------
// Tema & paket yang diklik di situs depan disimpan selama tab terbuka, supaya tidak hilang saat daftar atau masuk.
const simpan = (k: string) => ({
  ambil: () => { try { return sessionStorage.getItem(k) ?? ''; } catch { return ''; } },
  isi: (v: string) => { try { sessionStorage.setItem(k, v); } catch { /* mode privat */ } },
  hapus: () => { try { sessionStorage.removeItem(k); } catch { /* */ } },
});
export const temaPilihan = simpan('tg_tema');
export const paketPilihan = simpan('tg_paket');
/** Halaman setelah masuk: lanjut memakai tema yang tadi dipilih, atau beranda. */
export const setelahMasuk = () => { const t = temaPilihan.ambil(); return t ? `/tema?pakai=${encodeURIComponent(t)}` : '/'; };

// ---------- Sesi ----------
type Ctx = { user: User | null; loading: boolean; refresh: () => Promise<void> };
const AuthCtx = createContext<Ctx>({ user: null, loading: true, refresh: async () => {} });
export const useAuth = () => useContext(AuthCtx);
export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);
  const refresh = async () => { try { setUser((await api<{ user: User }>('GET', '/me')).user); } catch { setUser(null); } finally { setLoading(false); } };
  useEffect(() => { refresh(); }, []);
  return <AuthCtx.Provider value={{ user, loading, refresh }}>{children}</AuthCtx.Provider>;
}

// ---------- Komponen dasar ----------
const cx = (...c: (string | false | undefined | null)[]) => c.filter(Boolean).join(' ');
export { cx };

type BtnProps = ButtonHTMLAttributes<HTMLButtonElement> & { variant?: 'primary' | 'outline' | 'text' | 'danger'; size?: 'sm' | 'md' };
export function Button({ variant = 'outline', size = 'md', className, ...p }: BtnProps) {
  return <button {...p} className={cx('inline-flex items-center justify-center gap-2 rounded-md font-medium transition-colors whitespace-nowrap',
    size === 'md' ? 'h-11 px-5 text-sm' : 'h-9 px-3 text-[13px]',
    variant === 'primary' && 'bg-accent text-raised border border-accent hover:bg-[#93391F]',
    variant === 'outline' && 'border border-ink/80 text-ink bg-transparent hover:bg-ink/5',
    variant === 'text' && 'px-0 h-auto text-accent underline underline-offset-4',
    variant === 'danger' && 'border border-danger text-danger hover:bg-danger/5', className)} />;
}

export function Field({ label, hint, children, error }: { label: string; hint?: string; children: ReactNode; error?: string }) {
  return (
    <label className="block">
      <span className="block text-xs font-semibold uppercase tracking-[.06em] text-muted mb-2">{label}</span>
      {children}
      {hint && !error && <span className="block text-xs text-muted mt-1.5">{hint}</span>}
      {error && <span className="block text-xs text-danger mt-1.5">{error}</span>}
    </label>
  );
}

export const inputCls = 'w-full h-11 px-3 rounded-md border border-line bg-raised text-[15px] text-ink placeholder:text-muted/70 focus:border-ink';
export function Input(p: InputHTMLAttributes<HTMLInputElement>) { return <input {...p} className={cx(inputCls, p.className)} />; }
export function Textarea(p: React.TextareaHTMLAttributes<HTMLTextAreaElement>) { return <textarea {...p} className={cx(inputCls, 'h-auto py-2.5 min-h-24 leading-6', p.className)} />; }

export function Card({ children, className }: { children: ReactNode; className?: string }) {
  return <div className={cx('bg-raised border border-line rounded-md', className)}>{children}</div>;
}

export function Badge({ tone, children }: { tone: 'hadir' | 'tidak' | 'ragu' | 'accent' | 'muted' | 'ink'; children: ReactNode }) {
  const c = { hadir: 'text-sage', tidak: 'text-danger', ragu: 'text-muted', accent: 'text-accent', muted: 'text-muted', ink: 'text-ink' }[tone];
  return <span className={cx('inline-flex items-center h-5 px-2 rounded-[2px] border border-current text-xs font-semibold leading-5 whitespace-nowrap', c)}>{children}</span>;
}

export function StatusBadge({ s }: { s: string }) {
  const map: Record<string, [Parameters<typeof Badge>[0]['tone'], string]> = {
    draft: ['muted', 'Draft'], pending_payment: ['accent', 'Menunggu bayar'], active: ['hadir', 'Aktif'], expired: ['tidak', 'Kedaluwarsa'], archived: ['muted', 'Diarsipkan'],
    pending: ['accent', 'Pending'], paid: ['hadir', 'Lunas'], refunded: ['ragu', 'Refund'], failed: ['tidak', 'Gagal'],
  };
  const [t, l] = map[s] ?? ['muted', s];
  return <Badge tone={t}>{l}</Badge>;
}

export function Notice({ tone = 'muted', children }: { tone?: 'muted' | 'error' | 'ok'; children: ReactNode }) {
  return <div role={tone === 'error' ? 'alert' : 'status'} className={cx('text-sm leading-6 px-4 py-3 rounded-md border',
    tone === 'error' && 'border-danger/40 text-danger bg-danger/5', tone === 'ok' && 'border-sage/40 text-sage bg-sage/5', tone === 'muted' && 'border-line text-muted bg-raised')}>{children}</div>;
}

export function Wordmark() { return <a href="/" aria-label="Lirasa, ke beranda" className="font-display text-[22px] sm:text-[26px] leading-none text-ink">Lirasa<span className="block font-sans text-[10px] tracking-[.08em] text-muted">by ARVEPoS</span></a>; }

export function Shell({ children, wide, title, actions, crumbs }: { children: ReactNode; wide?: boolean; title?: ReactNode; actions?: ReactNode; crumbs?: ReactNode }) {
  const { user, loading } = useAuth();
  return (
    <div className="min-h-screen">
      <header className="border-b border-line bg-paper/95 sticky top-0 z-30 backdrop-blur-[2px]">
        <div className={cx('mx-auto px-4 sm:px-5 h-14 flex items-center gap-3 sm:gap-6', wide ? 'max-w-[1400px]' : 'max-w-5xl')}>
          <Wordmark />
          <nav className="flex gap-2 sm:gap-5 text-[13px] sm:text-sm text-muted whitespace-nowrap overflow-x-auto" aria-label="Utama">
            {user?.role !== 'superadmin' && (
              <>
                <a href="/app/" className="hover:text-ink">Undangan saya</a>
                <a href="/app/pesanan" className="hover:text-ink">Pesanan</a>
                <a href="/app/tema" className="hover:text-ink">Tema</a>
              </>
            )}
            {(user?.role === 'admin' || user?.role === 'superadmin') && <a href="/app/admin" className="hover:text-ink">Admin</a>}
          </nav>
          <div className="ml-auto text-sm text-muted flex items-center gap-4">
            {!loading && <span className="hidden sm:inline text-xs">{user?.email || (user?.phone ? '+' + user.phone : '')}</span>}
            {user ? <Button variant="text" size="sm" onClick={async () => { try { await api('POST', '/auth/logout', {}); } catch { /* tetap keluar di sisi klien */ } go('/masuk'); location.reload(); }}>Keluar</Button>
              : <a href="/app/masuk" className="text-accent underline underline-offset-4">Masuk</a>}
          </div>
        </div>
      </header>
      <main className={cx('mx-auto px-5 py-8', wide ? 'max-w-[1400px]' : 'max-w-5xl')}>
        {crumbs && <div className="text-[13px] text-muted mb-2">{crumbs}</div>}
        {(title || actions) && <div className="flex items-end justify-between gap-4 mb-6 flex-wrap"><h1 className="font-display text-[40px] leading-[44px]">{title}</h1><div className="flex gap-2 flex-wrap">{actions}</div></div>}
        {children}
      </main>
    </div>
  );
}

export function Spinner() { return <div className="text-sm text-muted py-16 text-center">Memuat…</div>; }

export const rp = (n: number) => 'Rp' + n.toLocaleString('id-ID');
export const fmtDate = (iso?: string) => iso ? new Date(iso).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' }) : '—';
export const fmtDateTime = (iso?: string) => iso ? new Date(iso).toLocaleString('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }) : '—';

/** Daftar dipotong 5 per halaman; kontrol hanya muncul bila lebih dari satu halaman. */
export function useHalaman<T>(list: T[], per = 5) {
  const [h, setH] = useState(0);
  const total = Math.max(1, Math.ceil(list.length / per));
  const hal = Math.min(h, total - 1);
  const nav = total > 1 ? (
    <nav className="flex items-center justify-between gap-3 mt-3 text-sm text-muted" aria-label="Halaman">
      <Button size="sm" disabled={hal === 0} onClick={() => setH(hal - 1)}>Sebelumnya</Button>
      <span aria-live="polite">{hal + 1} / {total}</span>
      <Button size="sm" disabled={hal >= total - 1} onClick={() => setH(hal + 1)}>Berikutnya</Button>
    </nav>) : null;
  return { isi: list.slice(hal * per, (hal + 1) * per), nav };
}

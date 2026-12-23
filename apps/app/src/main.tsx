import { createRoot } from 'react-dom/client';
import { useEffect } from 'react';
import { AuthProvider, usePath, useAuth, Spinner, go, setelahMasuk } from './ui';
import Login from './pages/Login';
import { Home, ThemePick } from './pages/Home';
import Editor from './pages/Editor';
import Guests from './pages/Guests';
import Rsvp from './pages/Rsvp';
import { Checkout, PayStatus } from './pages/Checkout';
import { Orders } from './pages/Orders';
import Admin from './pages/Admin';

function Router() {
  const { loading, user } = useAuth();
  const path = usePath().split('?')[0];
  const [, a, b] = path.split('/');

  // Intercept klik link /app/* agar tidak full-reload (SPA)
  useEffect(() => {
    const onClick = (e: MouseEvent) => {
      const el = (e.target as HTMLElement).closest?.('a');
      if (!el) return;
      const href = el.getAttribute('href') || '';
      if (href === '/app' || href.startsWith('/app/')) { e.preventDefault(); go(href.slice(4) || '/'); }
    };
    document.addEventListener('click', onClick);
    return () => document.removeEventListener('click', onClick);
  }, []);

  // Tunggu auth check selesai sebelum render route apapun
  if (loading) return <Spinner />;

  // Sudah masuk: halaman masuk tidak boleh diakses, arahkan ke beranda
  if (a === 'masuk' && user) { go(setelahMasuk()); return null; }

  // Redirect ke login jika route butuh auth tapi belum login
  const authRequired = (['', 'undanganku', 'tamu', 'rsvp', 'paket', 'pesanan', 'admin'].includes(a) || a === 'edit');
  if (authRequired && !user) { go('/masuk'); return null; }
  // Halaman undanganku khusus customer; staff diarahkan ke panel
  if (a === 'undanganku' && user && (user.role === 'admin' || user.role === 'superadmin')) { go('/admin'); return null; }

  switch (a) {
    case 'masuk': return <Login />;
    case 'tema': return <ThemePick />;
    case 'undanganku': return <Home />;
    case 'edit': return <Editor id={b} />;
    case 'tamu': return <Guests id={b} />;
    case 'rsvp': return <Rsvp id={b} />;
    case 'paket': return <Checkout id={b} />;
    case 'pesanan': return <Orders />;
    case 'bayar': return <PayStatus ref={b} />;
    case 'admin': return <Admin />;
    default: return <Home />;
  }
}

createRoot(document.getElementById('root')!).render(<AuthProvider><Router /></AuthProvider>);

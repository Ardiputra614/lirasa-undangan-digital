import { createRoot } from 'react-dom/client';
import { AuthProvider, useHash, useAuth, Spinner } from './ui';
import Login from './pages/Login';
import { Home, ThemePick } from './pages/Home';
import Editor from './pages/Editor';
import Guests from './pages/Guests';
import Rsvp from './pages/Rsvp';
import { Checkout, PayStatus } from './pages/Checkout';
import Admin from './pages/Admin';

function Router() {
  const { loading, user } = useAuth();
  const path = useHash().split('?')[0];
  const [, a, b] = path.split('/');
  
  // Tunggu auth check selesai sebelum render route apapun
  if (loading) return <Spinner />;
  
  // Redirect ke login jika route butuh auth tapi belum login
  const authRequired = ['', 'edit', 'tamu', 'rsvp', 'paket', 'admin'].includes(a);
  if (authRequired && !user) { location.hash = '/masuk'; return null; }
  
  switch (a) {
    case 'masuk': return <Login />;
    case 'tema': return <ThemePick />;
    case 'edit': return <Editor id={b} />;
    case 'tamu': return <Guests id={b} />;
    case 'rsvp': return <Rsvp id={b} />;
    case 'paket': return <Checkout id={b} />;
    case 'bayar': return <PayStatus ref={b} />;
    case 'admin': return <Admin />;
    default: return <Home />;
  }
}

createRoot(document.getElementById('root')!).render(<AuthProvider><Router /></AuthProvider>);

import { useState } from 'react';
import { ApiError, api } from '../api';
import { Button, Field, Input, Notice, Wordmark, go, useAuth, setelahMasuk, temaPilihan } from '../ui';

type Step = 'masuk' | 'kode' | 'daftar' | 'verifikasi' | 'lupa' | 'reset';

export default function Login() {
  const { refresh } = useAuth();
  // Datang dari "Pakai tema ini": hampir pasti pengunjung baru, jadi langsung tab Daftar.
  const [dariTema] = useState(() => temaPilihan.ambil() !== '');
  const [step, setStep] = useState<Step>(dariTema ? 'daftar' : 'masuk');
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [show, setShow] = useState(false);
  const [code, setCode] = useState('');
  const [info, setInfo] = useState('');
  const [err, setErr] = useState('');
  const [busy, setBusy] = useState(false);

  const done = async () => { await refresh(); go(setelahMasuk()); };
  const to = (s: Step, msg = '') => { setStep(s); setErr(''); setInfo(msg); setCode(''); };
  const run = (fn: () => Promise<void>) => async (e: React.FormEvent) => {
    e.preventDefault(); setErr(''); setBusy(true);
    try { await fn(); } catch (x) {
      if (x instanceof ApiError && x.status === 403 && step === 'masuk') to('verifikasi', x.message);
      else setErr((x as Error).message);
    } finally { setBusy(false); }
  };
  const emailOk = /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim());
  const pwOk = password.length >= 8 && password.length <= 72;

  const emailField = <Field label="Email"><Input type="email" autoComplete="email" inputMode="email" placeholder="nama@email.com" value={email} onChange={(e) => setEmail(e.target.value)} required /></Field>;
  const pwField = (label: string, auto: string) => (
    <Field label={label} hint={step === 'masuk' ? undefined : 'Minimal 8 karakter.'}>
      <div className="relative">
        <Input type={show ? 'text' : 'password'} autoComplete={auto} value={password} onChange={(e) => setPassword(e.target.value)} minLength={auto === 'new-password' ? 8 : undefined} maxLength={72} required className="pr-20" />
        <button type="button" onClick={() => setShow(!show)} className="absolute right-3 top-1/2 -translate-y-1/2 text-xs font-medium text-muted hover:text-ink">{show ? 'Sembunyikan' : 'Lihat'}</button>
      </div>
    </Field>
  );
  const codeField = <Field label="Kode 6 digit dari email"><Input inputMode="numeric" autoComplete="one-time-code" maxLength={6} className="font-mono tracking-[.4em] text-lg text-center" value={code} onChange={(e) => setCode(e.target.value.replace(/\D/g, ''))} required /></Field>;

  const title: Record<Step, string> = { masuk: 'Masuk ke Lirasa', kode: 'Kode masuk', daftar: 'Buat akun', verifikasi: 'Verifikasi email', lupa: 'Lupa kata sandi', reset: 'Kata sandi baru' };

  return (
    <div className="min-h-screen grid md:grid-cols-[1fr_520px]">
      <section className="hidden md:flex flex-col justify-between p-10 border-r border-line">
        <Wordmark />
        <div>
          <p className="text-xs font-semibold uppercase tracking-[.2em] text-accent mb-4">Undangan digital</p>
          <h1 className="font-display text-[64px] leading-[1] max-w-[13ch]">Undangan yang terasa disusun, bukan dirakit.</h1>
          <p className="text-muted mt-6 max-w-md leading-7">Masuk dengan email dan kata sandi, lalu lanjutkan draft undangan Anda.</p>
        </div>
        <p className="text-xs text-muted">Dengan masuk, Anda menyetujui kebijakan privasi Lirasa sesuai UU PDP No. 27/2022.</p>
      </section>
      <section className="flex flex-col justify-center p-6 sm:p-12 bg-raised">
        <div className="md:hidden mb-10"><Wordmark /></div>
        <h2 className="font-display text-[34px] leading-[38px] mb-6">{title[step]}</h2>
        {(step === 'masuk' || step === 'daftar') && (
          <div className="flex border border-line rounded-md p-1 mb-6" role="tablist">
            {(['masuk', 'daftar'] as const).map((t) => <button key={t} type="button" role="tab" aria-selected={step === t} onClick={() => to(t)}
              className={`flex-1 h-9 rounded text-sm font-medium ${step === t ? 'bg-ink text-paper' : 'text-muted'}`}>{t === 'masuk' ? 'Masuk' : 'Daftar'}</button>)}
          </div>
        )}
        {dariTema && (step === 'masuk' || step === 'daftar') && <p className="text-sm text-muted leading-6 mb-5">Tema pilihan Anda tersimpan. Daftar atau masuk, lalu langsung isi nama mempelai.</p>}
        {info && <div className="mb-5"><Notice tone="ok">{info}</Notice></div>}

        {step === 'masuk' && (
          <form onSubmit={run(async () => {
            const r = await api<{ next?: string; message?: string }>('POST', '/auth/login', { email, password });
            if (r.next === 'code') to('kode', r.message); else await done();
          })} className="space-y-5">
            {emailField}{pwField('Kata sandi', 'current-password')}
            <Button variant="primary" className="w-full" disabled={busy || !emailOk || !password}>{busy ? 'Memeriksa…' : 'Masuk'}</Button>
            <Button variant="text" type="button" onClick={() => to('lupa')}>Lupa kata sandi?</Button>
          </form>
        )}
        {step === 'kode' && (
          <form onSubmit={run(async () => { await api('POST', '/auth/login', { email, password, code }); await done(); })} className="space-y-5">
            <p className="text-sm text-muted">Akun Super Admin perlu kode dari email <b className="text-ink">{email}</b>. Cek juga folder Spam. Berlaku 15 menit.</p>
            {codeField}
            <Button variant="primary" className="w-full" disabled={busy || code.length !== 6}>Masuk</Button>
            <Button variant="text" type="button" onClick={() => to('masuk')}>Kembali</Button>
          </form>
        )}
        {step === 'daftar' && (
          <form onSubmit={run(async () => { const r = await api<{ message: string }>('POST', '/auth/register', { name, email, password }); to('verifikasi', r.message); })} className="space-y-5">
            <Field label="Nama"><Input autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} maxLength={80} /></Field>
            {emailField}{pwField('Kata sandi', 'new-password')}
            <Button variant="primary" className="w-full" disabled={busy || !emailOk || !pwOk}>{busy ? 'Mengirim kode…' : 'Daftar & kirim kode'}</Button>
          </form>
        )}
        {step === 'verifikasi' && (
          <form onSubmit={run(async () => { await api('POST', '/auth/verify', { email, code, password }); await done(); })} className="space-y-5">
            <p className="text-sm text-muted">Kode dikirim ke <b className="text-ink">{email}</b>. Cek juga folder Spam. Berlaku 15 menit.</p>
            {codeField}
            <Button variant="primary" className="w-full" disabled={busy || code.length !== 6}>Verifikasi & masuk</Button>
            <div className="flex justify-between">
              <Button variant="text" type="button" disabled={busy} onClick={run(async () => { const r = await api<{ message: string }>('POST', '/auth/resend', { email }); setInfo(r.message); })}>Kirim ulang kode</Button>
              <Button variant="text" type="button" onClick={() => to('masuk')}>Kembali</Button>
            </div>
          </form>
        )}
        {step === 'lupa' && (
          <form onSubmit={run(async () => { const r = await api<{ message: string }>('POST', '/auth/forgot', { email }); setPassword(''); to('reset', r.message); })} className="space-y-5">
            {emailField}
            <Button variant="primary" className="w-full" disabled={busy || !emailOk}>Kirim kode reset</Button>
            <Button variant="text" type="button" onClick={() => to('masuk')}>Kembali ke masuk</Button>
          </form>
        )}
        {step === 'reset' && (
          <form onSubmit={run(async () => { await api('POST', '/auth/reset', { email, code, password }); await done(); })} className="space-y-5">
            {codeField}{pwField('Kata sandi baru', 'new-password')}
            <Button variant="primary" className="w-full" disabled={busy || code.length !== 6 || !pwOk}>Simpan & masuk</Button>
            <Button variant="text" type="button" onClick={() => to('masuk')}>Kembali ke masuk</Button>
          </form>
        )}
        {err && <div className="mt-4"><Notice tone="error">{err}</Notice></div>}
      </section>
    </div>
  );
}

import { useCallback, useEffect, useRef, useState, type RefObject, type ReactNode } from 'react';
import { cloudinaryURL, focalPosition, httpsLink, icsFor, type EventItem, type PageData, type Photo as PhotoT } from '@lirasa/schema';
import './shared.css';
import './ornaments.css';

export type ThemeProps = {
  data: PageData;
  /** Kontainer scroll (frame HP di /dev/themes & preview editor). Kosong = window. */
  scrollRoot?: RefObject<HTMLElement | null>;
  /** Mode editor: tanpa animasi buka, tanpa kirim RSVP sungguhan. */
  editor?: boolean;
};

export const reducedMotion = () => typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;

/** Hitung mundur ke acara pertama. */
export function useCountdown(iso?: string) {
  const calc = () => {
    const ms = Math.max(0, (iso ? new Date(iso).getTime() : 0) - Date.now());
    return { d: Math.floor(ms / 864e5), h: Math.floor(ms / 36e5) % 24, m: Math.floor(ms / 6e4) % 60, s: Math.floor(ms / 1e3) % 60 };
  };
  const [t, setT] = useState(calc);
  useEffect(() => { setT(calc()); const id = setInterval(() => setT(calc()), 1000); return () => clearInterval(id); }, [iso]);
  return t;
}

/** Reveal sekali per bagian: opacity + translate 12px, 300 ms. */
export function useReveal(container: RefObject<HTMLElement | null>, scrollRoot?: RefObject<HTMLElement | null>, deps: unknown[] = []) {
  useEffect(() => {
    const el = container.current;
    if (!el) return;
    const items = el.querySelectorAll<HTMLElement>('.tg-reveal:not(.tg-in)');
    if (!('IntersectionObserver' in window) || reducedMotion()) { items.forEach((s) => s.classList.add('tg-in')); return; }
    const io = new IntersectionObserver((es) => es.forEach((e) => { if (e.isIntersecting) { e.target.classList.add('tg-in'); io.unobserve(e.target); } }),
      { root: scrollRoot?.current ?? null, threshold: 0.15 });
    items.forEach((s) => io.observe(s));
    return () => io.disconnect();
  }, deps);
}

/** Tombol "Buka undangan": tampilkan isi, gulir ke sana, mulai musik setelah tap. */
export function useOpen(scrollRoot: RefObject<HTMLElement | null> | undefined, startMusic: () => void) {
  const [opened, setOpened] = useState(false);
  const bodyRef = useRef<HTMLDivElement>(null);
  const open = useCallback(() => {
    setOpened(true);
    startMusic();
    requestAnimationFrame(() => {
      const b = bodyRef.current;
      if (!b) return;
      const behavior: ScrollBehavior = reducedMotion() ? 'auto' : 'smooth';
      const root = scrollRoot?.current;
      if (root) root.scrollTo({ top: b.offsetTop, behavior });
      else window.scrollTo({ top: b.getBoundingClientRect().top + window.scrollY, behavior });
    });
  }, [scrollRoot, startMusic]);
  return { opened, open, bodyRef };
}

/** Musik tidak pernah autoplay: hanya setelah tap "Buka undangan", dan tidak sama sekali bila reduced motion. */
export function useMusic(url?: string) {
  const audio = useRef<HTMLAudioElement | null>(null);
  const [playing, setPlaying] = useState(false);
  const start = useCallback(() => {
    if (!url || reducedMotion()) return;
    if (!audio.current) { audio.current = new Audio(url); audio.current.loop = true; }
    audio.current.play().then(() => setPlaying(true), () => setPlaying(false));
  }, [url]);
  const toggle = useCallback(() => {
    if (!url) return;
    if (!audio.current) { start(); return; }
    if (audio.current.paused) audio.current.play().then(() => setPlaying(true)); else { audio.current.pause(); setPlaying(false); }
  }, [url, start]);
  useEffect(() => () => audio.current?.pause(), []);
  return { start, toggle, playing, has: !!url };
}

export function MusicButton({ m }: { m: ReturnType<typeof useMusic> }) {
  if (!m.has) return null;
  return <button type="button" className="tg-music" onClick={m.toggle} aria-pressed={m.playing}>{m.playing ? 'Jeda musik' : 'Putar musik'}</button>;
}

export function PreviewBar({ data }: { data: PageData }) {
  if (!data.preview) return null;
  return <div className="tg-preview" role="note"><span>Pratinjau</span><span>Aktif penuh setelah pembayaran</span></div>;
}

/** Foto: gambar Cloudinary responsif bila ada, kotak penanda bila belum diunggah. */
export function Photo({ p, cloud, className, label, eager, sizes = '100vw', style }: { p?: PhotoT; cloud: string; className?: string; label: string; eager?: boolean; sizes?: string; style?: React.CSSProperties }) {
  const src = p ? cloudinaryURL(cloud, p, 960) : undefined;
  return (
    <div className={`tg-ph ${className ?? ''}`} style={style}>
      {src ? <img src={src} alt={p?.alt || label} style={{ objectPosition: focalPosition(p) }} loading={eager ? 'eager' : 'lazy'} decoding="async" sizes={sizes}
        srcSet={p?.public_id ? [480, 960, 1600].map((w) => `${cloudinaryURL(cloud, p, w)} ${w}w`).join(', ') : undefined} /> : <span aria-hidden="true">[{label}]</span>}
      {!src && <span className="tg-sr">{label}</span>}
    </div>
  );
}

export function useCopy() {
  const [copied, setCopied] = useState<string | null>(null);
  const copy = (v: string) => {
    const done = () => { setCopied(v); setTimeout(() => setCopied(null), 1600); };
    try { navigator.clipboard.writeText(v).then(done, done); } catch { done(); }
  };
  return { copied, copy };
}

export function saveCalendar(title: string, e: EventItem) {
  const blob = new Blob([icsFor(title, e, location.href.split('?')[0])], { type: 'text/calendar' });
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = `${e.id}.ics`;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}

export function openMap(e?: EventItem) {
  const url = httpsLink(e?.maps_url);
  if (url) window.open(url, '_blank', 'noopener');
}

export type RSVPStatus = 'hadir' | 'tidak' | 'ragu';

/** State + kirim RSVP. Tamu personal memakai token (jawaban bisa diubah); tamu umum mengisi nama. */
export function useRSVP(data: PageData, editor?: boolean) {
  const quota = data.guest?.pax_quota ?? 2;
  const [status, setStatus] = useState<RSVPStatus>('hadir');
  const [pax, setPax] = useState(quota);
  const [name, setName] = useState('');
  const [message, setMessage] = useState('');
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState(false);
  const [error, setError] = useState('');
  const [wishes, setWishes] = useState(data.content.wishes ?? []);
  useEffect(() => setWishes(data.content.wishes ?? []), [data.content.wishes]);

  const submit = async (ev: React.FormEvent) => {
    ev.preventDefault();
    setError('');
    if (!data.guest && !name.trim()) { setError('Mohon isi nama Anda.'); return; }
    if (editor) { setDone(true); return; }
    setBusy(true);
    try {
      const res = await fetch(`${data.api}/rsvp`, {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name, token: data.guest?.token ?? '', status, pax: status === 'tidak' ? 0 : pax, message }),
      });
      const j = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(j.error || 'Gagal mengirim, coba lagi.');
      setDone(true);
      if (message.trim()) setWishes((w) => [{ name: data.guest?.name ?? name, message, at: new Date().toISOString() }, ...w]);
      setMessage('');
    } catch (e) { setError((e as Error).message); } finally { setBusy(false); }
  };
  return { quota, status, setStatus, pax, setPax, name, setName, message, setMessage, busy, done, error, submit, wishes, needsName: !data.guest };
}

export const guestName = (d: PageData) => d.guest?.name ?? 'Bapak/Ibu/Saudara/i';

export function Chips({ value, onChange, labels, className }: { value: RSVPStatus; onChange: (v: RSVPStatus) => void; labels: [string, string, string]; className: string }) {
  const keys: RSVPStatus[] = ['hadir', 'tidak', 'ragu'];
  return <>{keys.map((k, i) => <button key={k} type="button" className={className} aria-pressed={value === k} onClick={() => onChange(k)}>{labels[i]}</button>)}</>;
}

export function Footer({ children }: { children: ReactNode }) { return <>{children}</>; }

/** Slot ornamen foto dari registry tema (Admin → Tema). */
export type OrnSlot = 'cover_main' | 'cover_accent' | 'divider' | 'closing';

/**
 * Ornamen foto 3D: bunga asli berlatar transparan dengan bayangan berlapis, melayang pelan,
 * dan bergeser mengikuti jari/gyroscope (parallax). Bila slot kosong, render `fallback` (SVG).
 */
export function PhotoOrn({ data, slot, fallback, className, style, depth = 14, rot = 0, flip, delay = 0, inline }: {
  data: PageData; slot: OrnSlot; fallback?: ReactNode; className?: string; style?: React.CSSProperties; depth?: number; rot?: number; flip?: boolean; delay?: number; inline?: boolean;
}) {
  const url = data.ornaments?.[slot];
  const [failed, setFailed] = useState(false);
  if (!url || failed) return <>{fallback ?? null}</>;
  const vars = { '--depth': `${depth}px`, '--rot': `${rot}deg`, '--flip': flip ? -1 : 1, '--d': `${delay}s` } as React.CSSProperties;
  return (
    <span className={`tg-porn ${inline ? 'tg-porn-inline' : ''} ${className ?? ''}`} style={{ ...vars, ...style }} aria-hidden="true">
      <img src={url} alt="" loading={slot.startsWith('cover') ? 'eager' : 'lazy'} decoding="async" onError={() => setFailed(true)} />
    </span>
  );
}

/** Parallax kedalaman: set --tg-px/--tg-py (-1..1) dari posisi jari atau kemiringan HP. */
export function useTilt(root: RefObject<HTMLElement | null>) {
  useEffect(() => {
    const el = root.current;
    if (!el || reducedMotion()) return;
    let raf = 0;
    const set = (x: number, y: number) => {
      cancelAnimationFrame(raf);
      raf = requestAnimationFrame(() => { el.style.setProperty('--tg-px', x.toFixed(3)); el.style.setProperty('--tg-py', y.toFixed(3)); });
    };
    const onPointer = (e: PointerEvent) => {
      const r = el.getBoundingClientRect();
      set(((e.clientX - r.left) / r.width - 0.5) * 2, ((e.clientY - r.top) / Math.max(1, Math.min(r.height, innerHeight)) - 0.5) * 2);
    };
    const onTilt = (e: DeviceOrientationEvent) => {
      if (e.gamma == null || e.beta == null) return;
      set(Math.max(-1, Math.min(1, e.gamma / 30)), Math.max(-1, Math.min(1, (e.beta - 45) / 30)));
    };
    el.addEventListener('pointermove', onPointer);
    addEventListener('deviceorientation', onTilt);
    return () => { el.removeEventListener('pointermove', onPointer); removeEventListener('deviceorientation', onTilt); cancelAnimationFrame(raf); };
  }, [root]);
}

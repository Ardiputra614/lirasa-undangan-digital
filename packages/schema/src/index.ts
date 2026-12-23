// Tipe bersama antara Go (internal/invitation.Content) dan frontend.
// Produksi: di-generate dari OpenAPI Go (lihat README). Ditulis tangan di sini agar sinkron dengan struct Go.

export type Photo = { public_id?: string; url?: string; alt: string; focal_x?: number; focal_y?: number };
export type Person = { name: string; short: string; parents: string; photo?: Photo };
export type EventItem = { id: string; name: string; start: string; end?: string; tz: 'WIB' | 'WITA' | 'WIT'; venue: string; address: string; maps_url?: string };
export type Gift = { provider: string; number: string; holder: string };
export type Story = { Year: string; Title: string; Text: string };
export type PubWish = { name: string; message: string; at: string };

export type InvitationContent = {
  couple: { groom: Person; bride: Person };
  city: string;
  intro: string;
  quote?: { Text: string; Source: string };
  /** Salam pembuka dan penutup. Tidak diisi = salam bawaan template; string kosong = tanpa salam. */
  salam?: string;
  salam_penutup?: string;
  events: EventItem[];
  cover?: Photo;
  gallery: Photo[];
  gallery_note?: string;
  gallery_credit?: string;
  story?: Story[];
  gifts: Gift[];
  dress_code?: string;
  music?: { URL: string; Title: string };
  rsvp_deadline?: string;
  wishes?: PubWish[];
};

/** Nama layout (komponen di packages/themes/src/layouts/). Tema di registry menunjuk ke salah satu layout. */
export type ThemeName = string;

export type PageData = {
  slug: string;
  theme: ThemeName;
  palette: string;
  /** Variabel CSS palet dari registry tema (server). */
  vars?: Record<string, string> | null;
  /** Ornamen foto per slot (cover_main, cover_accent, divider, closing). */
  ornaments?: Partial<Record<'cover_main' | 'cover_accent' | 'divider' | 'closing', string>> | null;
  /** Base URL ornamen layout Klasik (Cloudinary), mis. https://res.cloudinary.com/x/image/upload/f_auto,q_auto/tandang/klasik/ */
  assets?: string;
  preview: boolean;
  branding: boolean;
  content: InvitationContent;
  guest: { name: string; pax_quota: number; token: string } | null;
  api: string; // /api/v1/public/{slug}
  cloud: string;
};

export type Palette = { key: string; label: string; vars: Record<string, string> };
export type ThemeEntry = { slug: string; name: string; collection: string; tier?: string; layout: string; description: string;
  palettes: Palette[]; default_palette: string; active: boolean; sort: number; in_use?: number;
  ornaments?: Partial<Record<'cover_main' | 'cover_accent' | 'divider' | 'closing', string>> };

export type PackageCode = 'coba' | 'hemat' | 'esensial' | 'signature';

// Harga dan batasan per paket (sama dengan domain.Packages di server). Tema bebas di semua paket.
export const PACKAGES: { code: PackageCode; name: string; price: number; tagline: string; features: string[]; popular?: boolean }[] = [
  { code: 'coba', name: 'Coba', price: 0, tagline: 'Lihat dulu sebelum membayar.', features: ['Semua tema (pratinjau)', 'Link pratinjau 3 hari, dengan watermark'] },
  { code: 'hemat', name: 'Hemat', price: 75000, tagline: 'Cukup untuk acara keluarga.', features: ['Aktif sampai 3 bulan setelah acara', '100 link nama tamu', 'Undangan hanya bisa dibuka lewat link nama', 'RSVP, ucapan, peta, hitung mundur', 'Galeri 3 foto', '3 rekening amplop digital', '2 sesi acara'] },
  { code: 'esensial', name: 'Essentials', price: 129000, popular: true, tagline: 'Pilihan paling banyak dipakai.', features: ['Aktif sampai 3 bulan setelah acara', '300 link nama tamu + link umum', 'Impor CSV', 'RSVP, ucapan, peta, hitung mundur', 'Galeri 5 foto', '3 rekening amplop digital', '2 sesi acara'] },
  { code: 'signature', name: 'Signature', price: 249000, tagline: 'Untuk tamu banyak.', features: ['Aktif sampai 3 bulan setelah acara', 'Link nama tamu tanpa batas + link umum', 'Impor CSV & export RSVP ke Excel', 'Galeri 10 foto', '3 rekening amplop digital', '3 sesi acara', 'Branding platform bisa dihapus'] },
];

export const RANK: Record<string, number> = { coba: 0, hemat: 1, esensial: 2, signature: 3 };

// ---------- Format Indonesia ----------

const HARI = ['Minggu', 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu'];
const BULAN = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'];
const OFFSET: Record<string, number> = { WIB: 7, WITA: 8, WIT: 9 };

/** Tanggal di zona acara (bukan zona browser tamu). */
export function partsIn(iso: string, tz: string = 'WIB') {
  const d = new Date(iso);
  const local = new Date(d.getTime() + (OFFSET[tz] ?? 7) * 3600e3);
  return { y: local.getUTCFullYear(), m: local.getUTCMonth(), d: local.getUTCDate(), wd: local.getUTCDay(), hh: local.getUTCHours(), mm: local.getUTCMinutes() };
}
const p2 = (n: number) => String(n).padStart(2, '0');
/** "Sabtu, 13 Februari 2027" */
export const tanggal = (iso: string, tz = 'WIB') => { const p = partsIn(iso, tz); return `${HARI[p.wd]}, ${p.d} ${BULAN[p.m]} ${p.y}`; };
/** "08.00" */
export const jam = (iso: string, tz = 'WIB') => { const p = partsIn(iso, tz); return `${p2(p.hh)}.${p2(p.mm)}`; };
/** "13.02.2027" */
export const tanggalTitik = (iso: string, tz = 'WIB', short = false) => { const p = partsIn(iso, tz); return `${p2(p.d)}.${p2(p.m + 1)}.${short ? String(p.y).slice(2) : p.y}`; };
export const bulanTahun = (iso: string, tz = 'WIB') => { const p = partsIn(iso, tz); return `${BULAN[p.m]} ${p.y}`; };
export const tanggalPanjang = (ymd: string) => { const [y, m, d] = ymd.split('-').map(Number); return `${d} ${BULAN[m - 1]} ${y}`; };
export const rupiah = (n: number) => 'Rp' + n.toLocaleString('id-ID').replace(/,/g, '.');

/** Nomor rekening dikelompokkan 4 digit: "1234 5678 90" */
export const groupDigits = (s: string) => s.replace(/\D/g, '').replace(/(\d{4})(?=\d)/g, '$1 ');

export function waktuLalu(iso: string, now = Date.now()): string {
  const s = Math.max(0, (now - new Date(iso).getTime()) / 1000);
  if (s < 60) return 'baru saja';
  if (s < 3600) return `${Math.floor(s / 60)} menit lalu`;
  if (s < 86400) return `${Math.floor(s / 3600)} jam lalu`;
  if (s < 172800) return 'kemarin';
  return `${Math.floor(s / 86400)} hari lalu`;
}

/** Link luar yang aman: hanya https://. "maps.app.goo.gl/x" dan http:// dilengkapi jadi https://; selain itu undefined. */
export function httpsLink(v?: string): string | undefined {
  let s = (v ?? '').trim();
  if (!s) return undefined;
  if (/^http:\/\//i.test(s)) s = 'https://' + s.slice(7);
  else if (!/^[a-z][a-z0-9+.-]*:/i.test(s)) s = 'https://' + s.replace(/^\/+/, '');
  try { const u = new URL(s); return u.protocol === 'https:' && u.hostname.includes('.') ? s : undefined; } catch { return undefined; }
}

export function cloudinaryURL(cloud: string, p: Photo, w: number): string | undefined {
  if (p.url) return p.url;
  if (!p.public_id) return undefined;
  // c_limit tidak boleh digabung dengan gravity: Cloudinary menolak URL-nya dan foto tidak tampil.
  // Titik fokus diterapkan lewat focalPosition (CSS object-position).
  return `https://res.cloudinary.com/${cloud}/image/upload/c_limit,w_${w}/f_auto/q_auto/${p.public_id}`;
}

/** Titik fokus foto untuk CSS object-position, mis. "30% 40%". Kosong bila belum diatur. */
export function focalPosition(p?: Photo): string | undefined {
  return p && p.focal_x != null && p.focal_y != null ? `${Math.round(p.focal_x * 100)}% ${Math.round(p.focal_y * 100)}%` : undefined;
}

/** File .ics untuk "Simpan ke kalender". */
export function icsFor(title: string, e: EventItem, url: string): string {
  const f = (iso: string) => new Date(iso).toISOString().replace(/[-:]/g, '').replace(/\.\d{3}/, '');
  const end = e.end ?? new Date(new Date(e.start).getTime() + 2 * 3600e3).toISOString();
  return ['BEGIN:VCALENDAR', 'VERSION:2.0', 'PRODID:-//Lirasa//Undangan//ID', 'BEGIN:VEVENT', `UID:${e.id}-${f(e.start)}@tandang.id`, `DTSTAMP:${f(new Date().toISOString())}`,
    `DTSTART:${f(e.start)}`, `DTEND:${f(end)}`, `SUMMARY:${title} — ${e.name}`, `LOCATION:${e.venue}, ${e.address}`, `URL:${url}`, 'END:VEVENT', 'END:VCALENDAR'].join('\r\n');
}

export const SAMPLE: InvitationContent = {
  couple: {
    groom: { name: 'Raka Aditya Pratama', short: 'Raka', parents: 'Putra pertama Bapak Hendra Pratama & Ibu Wulan Sari' },
    bride: { name: 'Sekar Ayuningtyas', short: 'Sekar', parents: 'Putri kedua Bapak Bambang Suryo & Ibu Ratna Dewi' },
  },
  city: 'Bandung',
  intro: 'Dengan memohon rahmat Allah SWT, kami bermaksud menyelenggarakan pernikahan putra-putri kami.',
  quote: { Text: 'Dan di antara tanda-tanda kekuasaan-Nya ialah Dia menciptakan untukmu pasangan hidup dari jenismu sendiri.', Source: 'QS. Ar-Rum: 21' },
  events: [
    { id: 'akad', name: 'Akad Nikah', start: '2027-02-13T08:00:00+07:00', tz: 'WIB', venue: 'Masjid Pusdai', address: 'Jl. Diponegoro No. 63, Bandung', maps_url: 'https://maps.google.com/?q=Masjid+Pusdai+Bandung' },
    { id: 'resepsi', name: 'Resepsi', start: '2027-02-13T11:00:00+07:00', end: '2027-02-13T13:00:00+07:00', tz: 'WIB', venue: 'Graha Saraswati', address: 'Jl. Ir. H. Juanda No. 120, Bandung', maps_url: 'https://maps.google.com/?q=Graha+Saraswati+Bandung' },
  ],
  gallery: [{ alt: 'Foto 1' }, { alt: 'Foto 2' }, { alt: 'Foto 3' }, { alt: 'Foto 4' }],
  gallery_note: 'Bandung, musim hujan 2026.',
  gallery_credit: 'Foto: Studio Teduh',
  gifts: [{ provider: 'BCA', number: '1234567890', holder: 'Raka Aditya P.' }, { provider: 'Mandiri', number: '1300012345678', holder: 'Sekar Ayuningtyas' }],
  story: [
    { Year: '2019', Title: 'Pertama Bertemu', Text: 'Satu kelompok KKN di Garut. Raka lupa membawa jas hujan, Sekar meminjamkan payungnya.' },
    { Year: '2024', Title: 'Lamaran', Text: 'Dua keluarga bertemu di Bandung dan sepakat melangkah bersama.' },
    { Year: '2027', Title: 'Hari Bahagia', Text: 'Kami memutuskan melangkah bersama dalam ikatan pernikahan.' },
  ],
  dress_code: 'Busana: batik atau kebaya bernuansa biru dan krem.',
  rsvp_deadline: '2027-02-06',
  wishes: [
    { name: 'Dimas & Laras', message: 'Selamat, Raka dan Sekar. Semoga rumah kalian selalu ramai tawa.', at: new Date(Date.now() - 2 * 3600e3).toISOString() },
    { name: 'Tante Rini', message: 'Barakallahu lakuma wa baraka alaikuma. Sampai jumpa di Bandung.', at: new Date(Date.now() - 30 * 3600e3).toISOString() },
  ],
};

/** Pilihan salam di editor: [nama, pembuka, penutup]. */
export const SALAM_PRESETS: [string, string, string][] = [
  ['Islam', "Assalamu'alaikum Warahmatullahi Wabarakatuh", "Wassalamu'alaikum Warahmatullahi Wabarakatuh"],
  ['Kristen/Katolik', 'Salam sejahtera dalam kasih Tuhan', 'Tuhan memberkati'],
  ['Hindu', 'Om Swastiastu', 'Om Shanti Shanti Shanti Om'],
  ['Buddha', 'Namo Buddhaya', 'Sadhu Sadhu Sadhu'],
  ['Umum', 'Salam bahagia', 'Terima kasih'],
  ['Tanpa salam', '', ''],
];

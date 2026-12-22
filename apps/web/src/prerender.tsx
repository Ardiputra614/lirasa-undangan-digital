// Prerender web marketing ke HTML statis (PRD 7.2). Setiap halaman: satu <h1>, title <= 60,
// meta description 150-160 karakter, canonical, OG, dan JSON-LD. Dijalankan oleh scripts/build.mjs.
import { renderToStaticMarkup } from 'react-dom/server';
import { mkdirSync, writeFileSync, readFileSync, existsSync, cpSync } from 'node:fs';
import { join, dirname } from 'node:path';
import type { ReactNode } from 'react';
import { RoseSpray } from '../../../packages/themes/src/Ornaments';
import { PACKAGES, rupiah, type ThemeEntry } from '../../../packages/schema/src/index';
import { POSTS, type Post } from './posts';

const ROOT = join(process.cwd());
const OUT = join(ROOT, 'apps/web/dist');
const SITE = process.env.PUBLIC_URL ?? 'https://lirasa.arvepos.com';
const API = process.env.THEMES_API ?? 'http://localhost:8080/api/v1/themes';

// Tema diambil dari registry server saat build (agar tema baru dari admin ikut ter-prerender);
// bila server tidak tersedia, pakai salinan registry bawaan.
async function loadThemes(): Promise<ThemeEntry[]> {
  try {
    const r = await fetch(API, { signal: AbortSignal.timeout(3000) });
    if (r.ok) return (await r.json()).themes;
  } catch { /* fallback */ }
  return (JSON.parse(readFileSync(join(ROOT, 'packages/schema/themes.seed.json'), 'utf8')) as ThemeEntry[]).filter((t) => t.active).sort((a, b) => a.sort - b.sort);
}

type Meta = { path: string; title: string; description: string; jsonld?: object[]; noindex?: boolean; kelas?: string };
// Lirasa adalah produk ARVEPoS: hubungan induk ini membantu Google mengaitkan subdomain dengan arvepos.com.
const ARVEPOS = { '@type': 'Organization', name: 'ARVEPoS', url: 'https://arvepos.com' };
const org = { '@context': 'https://schema.org', '@type': 'Organization', name: 'Lirasa', alternateName: 'Lirasa by ARVEPoS', url: SITE, logo: `${SITE}/og/undangan.png`, parentOrganization: ARVEPOS };
const website = { '@context': 'https://schema.org', '@type': 'WebSite', name: 'Lirasa', url: SITE, inLanguage: 'id-ID', publisher: ARVEPOS };
const crumbs = (items: [string, string][]) => ({ '@context': 'https://schema.org', '@type': 'BreadcrumbList',
  itemListElement: items.map(([name, path], i) => ({ '@type': 'ListItem', position: i + 1, name, item: SITE + path })) });

function check(m: Meta) {
  if (m.title.length > 60) throw new Error(`title > 60 karakter: ${m.path} (${m.title.length})`);
  if (m.description.length < 150 || m.description.length > 160) throw new Error(`description harus 150-160 karakter: ${m.path} (${m.description.length})`);
}

const FONTS = 'https://fonts.googleapis.com/css2?family=Cormorant+Garamond:ital,wght@0,500;0,600;1,500&family=Plus+Jakarta+Sans:wght@400;500;600;700&display=swap';

function page(m: Meta, body: ReactNode) {
  check(m);
  const html = renderToStaticMarkup(<>{body}</>);
  const ld = [org, website, ...(m.jsonld ?? [])].map((j) => `<script type="application/ld+json">${JSON.stringify(j).replace(/</g, '\\u003c')}</script>`).join('\n');
  const doc = `<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${m.title}</title>
<meta name="description" content="${m.description}">
<link rel="canonical" href="${SITE}${m.path}">
${m.noindex ? '<meta name="robots" content="noindex">' : ''}
<meta property="og:type" content="website"><meta property="og:site_name" content="Lirasa">
<meta property="og:title" content="${m.title}"><meta property="og:description" content="${m.description}">
<meta property="og:url" content="${SITE}${m.path}"><meta property="og:image" content="${SITE}/og/undangan.png"><meta property="og:locale" content="id_ID">
<meta name="twitter:card" content="summary_large_image">
<link rel="preconnect" href="https://fonts.googleapis.com"><link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link rel="stylesheet" href="${FONTS}" media="print" onload="this.media='all'">
<noscript><link rel="stylesheet" href="${FONTS}"></noscript>
<link rel="stylesheet" href="/web.css">
${ld}
</head>
<body class="${m.kelas ?? ''}">${html}</body>
</html>`;
  const file = m.path === '/' ? join(OUT, 'index.html') : m.path.endsWith('.html') ? join(OUT, m.path) : join(OUT, m.path, 'index.html');
  mkdirSync(dirname(file), { recursive: true });
  writeFileSync(file, doc);
  return m.path;
}

// ---------- Komponen ----------
function Nav() {
  return (
    <header className="nav"><div className="wrap">
      <a href="/" className="brand">Lirasa<small>by ARVEPoS</small></a>
      <nav aria-label="Utama"><a href="/tema">Tema</a><a href="/harga">Harga</a><a href="/blog">Blog</a></nav>
      <a className="btn sm" href="/app/tema">Buat undangan</a>
      <div id="nav-user"><a className="login" href="/app/masuk">Masuk</a></div>
      <script>{`(function(){var el=document.getElementById('nav-user');if(!el)return;fetch('/api/v1/me',{credentials:'include'}).then(function(r){if(r.ok){return r.json();}throw new Error('belum masuk');}).then(function(d){var u=d.user||{};var nm=u.name||u.email||'Pengguna';var role=u.role||'';var href=(role==='superadmin'||role==='admin')?'/app/admin':'/app/undanganku';var initial=nm.charAt(0).toUpperCase();var icon='<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/></svg>';el.innerHTML='<a class="user-btn" href="'+href+'" aria-label="Akun '+nm+'" title="'+nm+' ('+role+')">'+initial+'</a><button type="button" class="logout-btn" aria-label="Keluar" title="Keluar">'+icon+'</button>';el.querySelector('.logout-btn').addEventListener('click',function(){var t=(document.cookie.split('; ').find(function(c){return c.indexOf('tg_csrf=')===0;})||'').slice(8);fetch('/api/v1/auth/logout',{method:'POST',credentials:'include',headers:{'X-CSRF-Token':t,'Content-Type':'application/json'},body:'{}'}).then(function(r){if(r.ok)location.reload();});});}).catch(function(){el.innerHTML='<a class="login" href="/app/masuk">Masuk</a>';});})()`}</script>
    </div></header>
  );
}
function Footer({ themes }: { themes: ThemeEntry[] }) {
  return (
    <footer className="foot"><div className="wrap foot-grid">
      <div><a href="/" className="brand">Lirasa<small>by ARVEPoS</small></a><p>Undangan digital dengan rasa editorial. Bayar sekali per acara, harga terbuka, privasi tamu terjaga.</p></div>
      <div><b>Undangan</b><a href="/undangan-pernikahan-digital">Pernikahan</a></div>
      <div><b>Tema</b>{themes.slice(0, 6).map((t) => <a key={t.slug} href={`/tema/${t.slug}`}>{t.name}</a>)}</div>
      <div><b>Lirasa</b><a href="/harga">Harga</a><a href="/blog">Blog</a><a href="/app/masuk">Masuk</a></div>
      <div><b>Bantuan</b><a href="/kontak">Kontak</a><a href="/kebijakan-privasi">Kebijakan privasi</a><a href="/syarat-ketentuan">Syarat &amp; ketentuan</a><a href="/kebijakan-refund">Kebijakan refund</a></div>
    </div><div className="wrap fine">© 2026 Lirasa by <a href="https://arvepos.com">ARVEPoS</a></div></footer>
  );
}
const Num = ({ n, children }: { n: string; children: ReactNode }) => <p className="num"><span>{n === "—" ? "—" : `${n} —`}</span> {children}</p>;
// Ornamen beranda: SVG gambar tangan, dirender saat build (tanpa JavaScript di browser).
const MAWAR = { ink: '#9C5A63', petal: '#F4C3C8', leaf: '#C3CBAE', accent: '#C98A7D' };
const Hati = ({ at }: { at: string }) => (
  <svg className={`hati ${at}`} viewBox="0 0 32 30" aria-hidden="true">
    <path d="M16 28 C 7 21, 2 16, 2 9.5 C 2 5, 5.500 2, 9.500 2 C 12.500 2, 15 4, 16 6.500 C 17 4, 19.500 2, 22.500 2 C 26.500 2, 30 5, 30 9.500 C 30 16, 25 21, 16 28 Z" />
  </svg>
);
const Pemisah = () => <div className="pemisah" aria-hidden="true"><Hati at="kecil" /><RoseSpray c={MAWAR} width={170} /><Hati at="kecil" /></div>;

// Gambar pratinjau (scripts/pratinjau-tema.mjs) jauh lebih ringan daripada iframe demo.
// Tema baru yang belum punya gambar tetap tampil lewat iframe.
const adaGambar = (slug: string) => existsSync(join(ROOT, 'apps/web/public/pratinjau', `${slug}.webp`));
function Pratinjau({ slug, title, utama }: { slug: string; title: string; utama?: boolean }) {
  return adaGambar(slug)
    ? <img src={`/pratinjau/${slug}.webp`} alt={title} width={480} height={1039} loading={utama ? 'eager' : 'lazy'} fetchPriority={utama ? 'high' : 'auto'} decoding="async" />
    : <iframe src={`/demo-${slug}`} title={title} loading="lazy" />;
}
function Phone({ slug, title }: { slug: string; title: string }) {
  return <a className="phone" href={`/demo-${slug}`}><Pratinjau slug={slug} title={title} utama /></a>;
}

function PriceTable() {
  const paid = PACKAGES.filter((p) => p.price > 0);
  return (
    <div className="prices">
      {paid.map((p) => (
        <article key={p.code} className={p.popular ? 'price pop' : 'price'}>
          <p className="pname">{p.name}{p.popular && <span>Paling laris</span>}</p>
          <p className="pval">{rupiah(p.price)}</p>
          <p className="ptag">{p.tagline}</p>
          <ul>{p.features.map((f) => <li key={f}>{f}</li>)}</ul>
          <a className={p.popular ? 'btn' : 'btn ghost'} href="/app/tema">Pilih {p.name}</a>
        </article>
      ))}
    </div>
  );
}

const FAQ: [string, string][] = [
  ['Berapa harga undangan digital di Lirasa?', 'Paket Hemat mulai Rp75.000, Essentials Rp129.000, dan Signature Rp249.000. Bayar sekali per acara; kuota link nama tamu mengikuti paket.'],
  ['Apakah undangan saya muncul di Google?', 'Tidak, secara bawaan. Halaman undangan diberi noindex dan data tamu tidak pernah ada di HTML publik. Anda bisa mengaktifkan "tampilkan di Google" bila mau.'],
  ['Metode pembayaran apa saja yang tersedia?', 'QRIS, Virtual Account, e-wallet, Alfamart/Indomaret, dan kartu lewat penyedia pembayaran resmi (Midtrans, Tripay, atau iPaymu). Undangan aktif otomatis setelah pembayaran terverifikasi.'],
  ['Bagaimana aturan refund?', 'Uang kembali penuh dalam 7 hari bila undangan belum dibuka oleh lebih dari 20 tamu unik.'],
];
const faqLd = { '@context': 'https://schema.org', '@type': 'FAQPage', mainEntity: FAQ.map(([q, a]) => ({ '@type': 'Question', name: q, acceptedAnswer: { '@type': 'Answer', text: a } })) };
const productLd = PACKAGES.filter((p) => p.price > 0).map((p) => ({ '@context': 'https://schema.org', '@type': 'Product', name: `Undangan digital Lirasa ${p.name}`, description: p.tagline, brand: { '@type': 'Brand', name: 'Lirasa' },
  offers: { '@type': 'Offer', price: p.price, priceCurrency: 'IDR', availability: 'https://schema.org/InStock', url: `${SITE}/harga` } }));

function Faq() {
  return <dl className="faq">{FAQ.map(([q, a]) => <div key={q}><dt>{q}</dt><dd>{a}</dd></div>)}</dl>;
}

function ThemeGrid({ themes }: { themes: ThemeEntry[] }) {
  return (
    <div className="tgrid">
      {themes.map((t) => (
        <a key={t.slug} href={`/tema/${t.slug}`} className="tcard">
          <div className="tprev"><Pratinjau slug={t.slug} title={`Pratinjau tema ${t.name}`} /></div>
          <p className="tcol">{t.collection}</p>
          <h3>{t.name}</h3><p className="tdesc">{t.description}</p>
        </a>
      ))}
    </div>
  );
}

// ---------- Kontak & halaman legal ----------
// Isi kontak asli sebelum online (iPaymu memeriksanya saat verifikasi merchant).
const CONTACT = { email: '', whatsapp: '', alamat: '' };
const kontakBaris = [CONTACT.email && `Email: ${CONTACT.email}`, CONTACT.whatsapp && `WhatsApp: ${CONTACT.whatsapp}`, CONTACT.alamat && `Alamat: ${CONTACT.alamat}`].filter(Boolean) as string[];
if (!kontakBaris.length) { console.warn('PERINGATAN: kontak di halaman /kontak belum diisi (apps/web/src/prerender.tsx, CONTACT)'); kontakBaris.push('Alamat kontak sedang disiapkan.'); }

const DOCS: { path: string; h1: string; description: string; body: [string, string[]][] }[] = [
  { path: '/kontak', h1: 'Kontak', description: 'Hubungi tim Lirasa by ARVEPoS untuk bantuan membuat undangan pernikahan digital, pertanyaan pembayaran, permintaan refund, atau penghapusan data Anda.',
    body: [['Hubungi kami', kontakBaris], ['Sertakan saat menghubungi', ['Email akun Anda, alamat undangan, dan nomor order (diawali TDG-) bila soal pembayaran.']]] },
  { path: '/kebijakan-privasi', h1: 'Kebijakan privasi', description: 'Kebijakan privasi Lirasa by ARVEPoS: data apa yang kami kumpulkan, untuk apa dipakai, pihak yang memprosesnya, berapa lama disimpan, dan apa saja hak Anda.',
    body: [
      ['Data yang kami kumpulkan', ['Akun: nama, email, dan kata sandi yang disimpan dalam bentuk hash.', 'Undangan: nama mempelai dan orang tua, jadwal, lokasi, foto, dan nomor rekening yang Anda isikan.', 'Tamu: nama, nomor WhatsApp (disimpan terenkripsi), konfirmasi kehadiran, dan ucapan.', 'Teknis: cookie sesi untuk menjaga Anda tetap masuk dan catatan akses untuk keamanan.']],
      ['Tujuan', ['Data dipakai untuk menampilkan undangan, memproses pembayaran, mengirim kode verifikasi, dan mencegah penyalahgunaan. Kami tidak menjual data Anda.']],
      ['Pihak yang memproses', ['Midtrans, Tripay, atau iPaymu (pembayaran), Cloudinary (foto), penyedia database, email, dan jaringan pengiriman halaman. Mereka hanya menerima data yang diperlukan untuk layanannya.']],
      ['Penyimpanan', ['Setelah masa aktif habis, data undangan dan tamu dihapus 90 hari kemudian. Halaman undangan tidak diindeks mesin pencari kecuali Anda mengaktifkannya.']],
      ['Hak Anda', ['Sesuai UU PDP No. 27/2022, Anda dapat meminta salinan, perbaikan, atau penghapusan data lewat halaman Kontak. Saat memasukkan data tamu, pastikan Anda sudah mendapat persetujuan mereka.']],
    ] },
  { path: '/syarat-ketentuan', h1: 'Syarat dan ketentuan', description: 'Syarat dan ketentuan layanan Lirasa by ARVEPoS: akun, paket sekali bayar, kuota nama tamu, masa aktif undangan, isi yang dilarang, dan tanggung jawab.',
    body: [
      ['Kredit gambar', ['Gunungan pada tema Kawung Emas diolah dari foto koleksi Tropenmuseum (TMnr 2267-176) di Wikimedia Commons, lisensi CC BY-SA 3.0; hasil olahannya tersedia dengan lisensi yang sama.']],
      ['Layanan', ['Lirasa by ARVEPoS menyediakan undangan pernikahan digital. Dengan memakai layanan ini, Anda menyetujui ketentuan berikut.']],
      ['Akun', ['Anda bertanggung jawab menjaga kerahasiaan kata sandi dan seluruh aktivitas di akun Anda.']],
      ['Paket dan pembayaran', ['Bayar sekali per undangan lewat Midtrans, Tripay, atau iPaymu. Batas foto, rekening, sesi acara, dan kuota link nama mengikuti paket yang dibeli. Undangan aktif setelah pembayaran terverifikasi.']],
      ['Masa aktif', ['Undangan aktif sampai 3 bulan setelah acara terakhir, paling cepat 3 bulan dan paling lama 12 bulan sejak pembayaran pertama.']],
      ['Isi undangan', ['Anda menjamin berhak memakai foto dan data yang diunggah. Dilarang memuat penipuan, pornografi, ujaran kebencian, atau melanggar hukum. Kami dapat menonaktifkan undangan yang melanggar.']],
      ['Batas tanggung jawab', ['Kami berusaha menjaga layanan selalu tersedia, tetapi gangguan jaringan atau pihak ketiga dapat terjadi. Tanggung jawab kami paling banyak sebesar biaya yang Anda bayarkan.']],
    ] },
  { path: '/kebijakan-refund', h1: 'Kebijakan refund', description: 'Kebijakan refund Lirasa by ARVEPoS: uang kembali penuh dalam 7 hari bila undangan belum dibuka lebih dari 20 tamu, beserta cara lengkap mengajukannya.',
    body: [
      ['Syarat uang kembali', ['Refund penuh diberikan bila diajukan paling lambat 7 hari setelah pembayaran dan undangan belum dibuka oleh lebih dari 20 tamu unik.']],
      ['Cara mengajukan', ['Hubungi kami lewat halaman Kontak dengan menyertakan nomor order. Setelah refund disetujui, undangan kembali menjadi draft.']],
      ['Di luar syarat', ['Pembayaran di luar syarat di atas tidak dapat dikembalikan, kecuali terjadi kesalahan dari pihak kami seperti tagihan ganda.']],
    ] },
];

// ---------- Halaman ----------
const LANDINGS = [
  { path: '/undangan-pernikahan-digital', h1: 'Undangan pernikahan digital yang terasa disusun, bukan dirakit.', kw: 'pernikahan', title: 'Undangan Pernikahan Digital, Harga Terbuka | Lirasa',
    description: 'Buat undangan pernikahan digital sendiri dalam 15 menit: tema editorial, RSVP, amplop digital, link personal per tamu. Mulai Rp75.000, cukup bayar sekali.', theme: 'botanikal' },
];

// OG image 1200x630 dari template SVG, dirender ke PNG dengan sharp (PRD 7.2).
async function ogImage(file: string, kicker: string, title: string) {
  const sharp = (await import('sharp')).default;
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="630"><rect width="1200" height="630" fill="#F4EFE6"/>
  <rect x="760" y="-20" width="220" height="420" fill="#A8462A"/><rect x="1000" y="120" width="220" height="300" fill="#1D1B18"/><rect x="760" y="430" width="160" height="80" fill="#B08D57"/>
  <line x1="0" y1="560" x2="1200" y2="560" stroke="#F4EFE6" stroke-width="3"/>
  <text x="72" y="120" font-family="Plus Jakarta Sans, DejaVu Sans, sans-serif" font-weight="600" letter-spacing="3" font-size="26" fill="#A8462A">${kicker}</text>
  <text x="72" y="330" font-family="Cormorant Garamond, DejaVu Serif, serif" font-weight="600" font-size="150" fill="#1D1B18">${title}</text>
  <text x="72" y="420" font-family="Plus Jakarta Sans, DejaVu Sans, sans-serif" font-size="32" fill="#5E574D">Undangan digital dengan rasa editorial.</text></svg>`;
  mkdirSync(dirname(file), { recursive: true });
  await sharp(Buffer.from(svg)).png().toFile(file);
}

async function main() {
  mkdirSync(OUT, { recursive: true });
  await ogImage(join(OUT, 'og/undangan.png'), '01 — UNDANGAN', 'Lirasa');
  if (existsSync(join(ROOT, 'apps/web/public/pratinjau'))) cpSync(join(ROOT, 'apps/web/public/pratinjau'), join(OUT, 'pratinjau'), { recursive: true });
  // Gambar pratinjau link undangan per tema (JPG 1200x630), dipakai server bila undangan belum punya foto cover.
  if (existsSync(join(ROOT, 'apps/web/public/og/tema'))) cpSync(join(ROOT, 'apps/web/public/og/tema'), join(OUT, 'og/tema'), { recursive: true });
  writeFileSync(join(OUT, 'web.css'), readFileSync(join(ROOT, 'apps/web/src/web.css'), 'utf8'));
  const themes = await loadThemes();
  const pages: string[] = [];

  pages.push(page({ path: '/', kelas: 'cinta', title: 'Lirasa — Undangan Digital dengan Rasa Editorial',
    description: 'Undangan digital pernikahan yang terlihat beda: tema editorial, RSVP, amplop digital, dan link personal per tamu. Selesai 15 menit, harga mulai Rp75.000.',
    jsonld: [faqLd] }, <>
    <Nav />
    <main>
      <section className="hero wrap">
        <Hati at="h1" /><Hati at="h2" /><Hati at="h3" />
        <div className="hero-copy">
          <Num n="01">Undangan digital</Num>
          <h1>Undangan yang terasa disusun, bukan dirakit.</h1>
          <p className="lead">Pilih tema, isi data, bayar, lalu kirim ke ratusan tamu lewat WhatsApp. Selesai dalam lima belas menit, tanpa chat admin.</p>
          <div className="row"><a className="btn" href="/app/tema">Pilih tema, gratis</a><a className="btn ghost" href="/harga">Lihat harga</a></div>
          <dl className="facts"><div><dt>15 menit</dt><dd>dari daftar sampai aktif</dd></div><div><dt>Rp75 rb</dt><dd>harga mulai, sekali bayar</dd></div><div><dt>3 bulan</dt><dd>tetap aktif setelah acara</dd></div></dl>
        </div>
        <div className="hero-phone"><Phone slug="botanikal" title="Contoh undangan tema Botanikal" /><p className="cap">Ketuk untuk membuka undangan asli. Tema Botanikal.</p></div>
      </section>

      <section className="band"><div className="wrap">
        <Pemisah />
        <Num n="02">Tema</Num>
        <div className="split"><h2>Satu ide kuat per tema. Tipografi dulu, ornamen menyusul.</h2><p>{themes.length} tema di {new Set(themes.map((t) => t.collection)).size} koleksi. Setiap tema punya palet terkurasi, dan ornamennya digambar tangan: melati, kenanga, mawar, padi.</p></div>
        <ThemeGrid themes={[...themes.filter((t, i) => themes.findIndex((x) => x.layout === t.layout) === i), ...themes.filter((t, i) => themes.findIndex((x) => x.layout === t.layout) !== i)].slice(0, 6)} />
        <p className="more"><a href="/tema">Lihat semua tema →</a></p>
      </div></section>

      <section className="wrap sect">
        <Pemisah />
        <Num n="03">Cara kerja</Num>
        <ol className="steps">
          <li><b>Pilih tema</b><span>Draft langsung dibuat, belum perlu daftar.</span></li>
          <li><b>Isi lima langkah</b><span>Mempelai, acara, foto, cerita, musik. Pratinjau berubah seketika.</span></li>
          <li><b>Bayar dengan QRIS</b><span>Aktif otomatis setelah pembayaran terverifikasi.</span></li>
          <li><b>Kirim ke tamu</b><span>Link personal "Kepada Yth." per tamu, langsung lewat WhatsApp.</span></li>
        </ol>
      </section>

      <section className="band"><div className="wrap">
        <Num n="04">Harga</Num>
        <div className="split"><h2>Harga ditulis jelas. Tidak perlu "hubungi kami".</h2><p>Bayar sekali per acara. Kuota link nama mengikuti paket. Semua tema di semua paket. Upgrade cukup bayar selisih.</p></div>
        <PriceTable />
      </div></section>

      <section className="wrap sect">
        <Pemisah />
        <Num n="05">Privasi</Num>
        <div className="split"><h2>Undangan Anda tidak untuk mesin pencari.</h2><p>Halaman undangan tidak diindeks Google secara bawaan, nomor tamu disimpan terenkripsi, dan data dihapus 90 hari setelah masa aktif habis.</p></div>
        <Faq />
      </section>
    </main>
    <Footer themes={themes} />
  </>));

  pages.push(page({ path: '/harga', title: 'Harga Undangan Digital: Mulai Rp75.000 | Lirasa',
    description: 'Harga undangan digital Lirasa: Hemat Rp75.000, Essentials Rp129.000, Signature Rp249.000. Bayar sekali, semua tema bebas dipakai, ada jaminan refund 7 hari.',
    jsonld: [...productLd, faqLd, crumbs([['Beranda', '/'], ['Harga', '/harga']])] }, <>
    <Nav />
    <main className="wrap sect">
      <Num n="—">Harga</Num>
      <h1>Harga undangan digital, ditulis apa adanya.</h1>
      <p className="lead" style={{ marginBottom: 32 }}>Bayar sekali, semua tema boleh dipakai. Kuota link nama tamu mengikuti paket.</p>
      <PriceTable />
      <h2 className="h2s">Pertanyaan umum</h2>
      <Faq />
    </main>
    <Footer themes={themes} />
  </>));

  pages.push(page({ path: '/tema', title: 'Tema Undangan Digital: Botanikal, Mewah, Kawung | Lirasa',
    description: 'Galeri tema undangan pernikahan digital Lirasa dengan demo langsung: Botanikal, Mewah, dan Kawung Emas. Palet warna terkurasi untuk setiap pilihan tema.',
    jsonld: [crumbs([['Beranda', '/'], ['Tema', '/tema']])] }, <>
    <Nav />
    <main className="wrap sect">
      <Num n="—">Tema</Num>
      <h1>Galeri tema undangan</h1>
      <p className="lead">Buka demo untuk mencoba langsung. Setiap tema bisa dipakai gratis sampai Anda siap membayar.</p>
      {[...new Set(themes.map((t) => t.collection))].map((col) => <section key={col}><h2 className="h2s">{col}</h2><ThemeGrid themes={themes.filter((t) => t.collection === col)} /></section>)}
    </main>
    <Footer themes={themes} />
  </>));

  for (const t of themes) {
    const title = `Tema ${t.name} — Undangan Digital ${t.collection} | Lirasa`.slice(0, 60);
    let desc = `Tema undangan digital ${t.name} dari koleksi ${t.collection}. ${t.description}`;
    desc = desc.length > 156 ? desc.slice(0, 155).replace(/\s+\S*$/, '') + '.' : (desc + ' Coba demo gratis, bayar sekali per acara.').slice(0, 160);
    while (desc.length < 150) desc += ' Coba gratis.'.slice(0, 160 - desc.length);
    pages.push(page({ path: `/tema/${t.slug}`, title, description: desc.slice(0, 160),
      jsonld: [crumbs([['Beranda', '/'], ['Tema', '/tema'], [t.name, `/tema/${t.slug}`]])] }, <>
      <Nav />
      <main className="wrap sect theme-page">
        <div><p className="crumbs"><a href="/">Beranda</a> / <a href="/tema">Tema</a> / {t.name}</p>
          <Num n="—">{t.collection}</Num><h1>Tema {t.name}</h1><p className="lead">{t.description}</p>
          <h2 className="h2s">Palet</h2>
          <ul className="pals">{t.palettes.map((p) => <li key={p.key}><span className="sw">{(Object.values(p.vars).length ? Object.values(p.vars).slice(0, 4) : ['#E9E4DA']).map((c, i) => <i key={i} style={{ background: c }} />)}</span>{p.label}</li>)}</ul>
          <p>Bisa dipakai di semua paket, mulai Rp75.000.</p>
          <div className="row"><a className="btn" href={`/app/tema?pakai=${t.slug}`}>Pakai tema ini</a><a className="btn ghost" href={`/demo-${t.slug}`}>Buka demo layar penuh</a></div></div>
        <div className="hero-phone"><Phone slug={t.slug} title={`Demo tema ${t.name}`} /></div>
      </main>
      <Footer themes={themes} />
    </>));
  }

  for (const l of LANDINGS) {
    pages.push(page({ path: l.path, title: l.title, description: l.description, jsonld: [faqLd, crumbs([['Beranda', '/'], [l.h1.split(' ').slice(0, 3).join(' '), l.path]])] }, <>
      <Nav />
      <main>
        <section className="hero wrap">
          <div className="hero-copy"><Num n="01">Undangan {l.kw}</Num><h1>{l.h1}</h1><p className="lead">{l.description}</p>
            <div className="row"><a className="btn" href="/app/tema">Mulai gratis</a><a className="btn ghost" href="/harga">Lihat harga</a></div></div>
          <div className="hero-phone"><Phone slug={l.theme} title={`Contoh undangan ${l.kw}`} /></div>
        </section>
        <section className="band"><div className="wrap"><Num n="02">Tema</Num><ThemeGrid themes={themes.slice(0, 3)} /></div></section>
        <section className="wrap sect"><Num n="03">Harga</Num><PriceTable /><Faq /></section>
      </main>
      <Footer themes={themes} />
    </>));
  }

  pages.push(page({ path: '/blog', title: 'Blog Lirasa: Kata-kata Undangan, Adat, dan Budget', description: 'Panduan menyiapkan pernikahan: contoh kata-kata undangan formal, islami, Jawa, dan Sunda, etika amplop digital, serta checklist dan budget nikah yang realistis.',
    jsonld: [crumbs([['Beranda', '/'], ['Blog', '/blog']])] }, <>
    <Nav />
    <main className="wrap sect"><Num n="—">Blog</Num><h1>Catatan menuju hari H</h1>
      <div className="posts">{POSTS.map((p) => <a key={p.slug} href={`/blog/${p.slug}`} className="post"><p className="tcol">{p.category} · {p.minutes} menit</p><h2>{p.title}</h2><p>{p.excerpt}</p></a>)}</div>
    </main>
    <Footer themes={themes} />
  </>));

  for (const p of POSTS) pages.push(postPage(p, themes));

  for (const d of DOCS) {
    pages.push(page({ path: d.path, title: `${d.h1} | Lirasa`, description: d.description, jsonld: [crumbs([['Beranda', '/'], [d.h1, d.path]])] }, <>
      <Nav />
      <main className="wrap sect doc">
        <h1>{d.h1}</h1>
        {d.body.map(([judul, isi]) => <section key={judul}><h2>{judul}</h2>{isi.map((t) => <p key={t}>{t}</p>)}</section>)}
      </main>
      <Footer themes={themes} />
    </>));
  }

  page({ path: '/404.html', title: 'Halaman tidak ditemukan | Lirasa', noindex: true, description: 'Halaman yang Anda cari tidak ada atau sudah dipindahkan. Kembali ke beranda Lirasa untuk melihat tema, harga, dan cara membuat undangan digital sendiri.' }, <>
    <Nav /><main className="wrap sect"><Num n="404">Tidak ditemukan</Num><h1>Halaman ini tidak ada.</h1><p className="lead">Mungkin link undangan salah ketik, atau undangannya sudah diarsipkan.</p><a className="btn" href="/">Kembali ke beranda</a></main><Footer themes={themes} />
  </>);

  writeFileSync(join(OUT, 'llms.txt'), `# Lirasa

> Lirasa adalah platform self-service untuk membuat undangan digital pernikahan di Indonesia. Pengguna memilih tema, mengisi data, membayar, lalu undangan aktif dalam kurang dari 15 menit.

## Harga (bayar sekali per acara, semua tema di semua paket)
- Coba: gratis, pratinjau dengan watermark, aktif 3 hari.
- Paket Hemat: Rp75.000, 100 link nama tamu, undangan hanya terbuka lewat link nama, 3 foto, 3 rekening, 2 sesi acara.
- Paket Essentials: mulai Rp129.000, aktif sampai 3 bulan setelah acara, 5 foto, 3 rekening amplop digital, 2 sesi acara, 300 link nama tamu, impor CSV.
- Paket Signature: mulai Rp249.000, aktif sampai 3 bulan setelah acara, link nama tanpa batas, impor CSV, export RSVP Excel, 10 foto, 3 rekening, 3 sesi.
- Refund penuh dalam 7 hari bila undangan belum dibuka lebih dari 20 tamu unik.

## Fakta
- Pembayaran: QRIS, Virtual Account, e-wallet, retail, kartu (Midtrans, Tripay, atau iPaymu).
- Privasi: halaman undangan noindex secara bawaan; data tamu tidak ada di HTML publik; data dihapus 90 hari setelah kedaluwarsa.
- Tema: ${themes.map((t) => t.name).join(', ')}.

## Halaman
- [Harga](${SITE}/harga)
- [Tema](${SITE}/tema)
- [Blog](${SITE}/blog)
`);
  console.log(`web: ${pages.length} halaman diprerender, tema dari ${themes.length > 0 ? 'registry' : '-'}`);
}

function postPage(p: Post, themes: ThemeEntry[]) {
  return page({ path: `/blog/${p.slug}`, title: p.seoTitle, description: p.description,
    jsonld: [{ '@context': 'https://schema.org', '@type': 'Article', headline: p.title, datePublished: p.date, dateModified: p.date, author: { '@type': 'Organization', name: 'Lirasa' }, publisher: org, mainEntityOfPage: `${SITE}/blog/${p.slug}`, inLanguage: 'id-ID' },
      crumbs([['Beranda', '/'], ['Blog', '/blog'], [p.title, `/blog/${p.slug}`]])] }, <>
    <Nav />
    <main className="wrap sect article">
      <p className="crumbs"><a href="/">Beranda</a> / <a href="/blog">Blog</a></p>
      <Num n="—">{p.category}</Num><h1>{p.title}</h1><p className="lead">{p.excerpt}</p>
      {p.body.map((b, i) => (b.startsWith('## ') ? <h2 key={i}>{b.slice(3)}</h2> : b.startsWith('> ') ? <blockquote key={i}>{b.slice(2)}</blockquote> : <p key={i}>{b}</p>))}
      <aside className="cta"><b>Siap membuat undangan?</b><span>Coba semua tema gratis. Bayar hanya saat siap dibagikan.</span><a className="btn" href="/app/tema">Pilih tema</a></aside>
    </main>
    <Footer themes={themes} />
  </>);
}

await main();

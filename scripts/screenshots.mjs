// Ambil screenshot semua halaman utama. Server harus jalan di BASE (default http://localhost:8080) dengan data contoh (APP_ENV=development).
// Pemakaian: node scripts/screenshots.mjs [outDir]
import { chromium } from 'playwright';
import { mkdirSync, writeFileSync } from 'node:fs';

const BASE = process.env.BASE ?? 'http://localhost:8080';
const OUT = process.argv[2] ?? 'screenshots';
const exe = process.env.CHROME ?? '/usr/bin/google-chrome';
mkdirSync(OUT, { recursive: true });
const shots = [];
const errors = [];

const browser = await chromium.launch({ executablePath: exe, args: ['--no-sandbox'] });
const wait = (p, ms = 2800) => p.waitForTimeout(ms);
async function shot(p, name, caption, opts = {}) {
  const file = `${OUT}/${name}.png`;
  await p.screenshot({ path: file, ...opts });
  shots.push({ file: `${name}.png`, caption });
  console.log('✓', name);
}
async function ctx(viewport, user) {
  const c = await browser.newContext({ viewport, deviceScaleFactor: viewport.width < 500 ? 2 : 1, locale: 'id-ID', timezoneId: 'Asia/Jakarta' });
  if (user) {
    const r = await c.request.post(`${BASE}/api/v1/auth/login`, { data: { email: user, password: '123456' } });
    if (!r.ok()) throw new Error('login gagal ' + user);
  }
  const p = await c.newPage();
  p.on('pageerror', (e) => errors.push(`${p.url()}: ${e.message}`));
  return { c, p };
}
const api = async (c, path) => (await c.request.get(`${BASE}/api/v1${path}`)).json();

// ---------- 1. Undangan publik (mobile 390x844) ----------
{
  const { c, p } = await ctx({ width: 390, height: 844 }, 'client@niskala.test');
  const invs = (await api(c, '/invitations')).invitations;
  const main = invs.find((i) => i.slug === 'raka-sekar');
  const guests = (await api(c, `/invitations/${main.id}/guests`)).guests;
  const tok = guests[0].token;

  const flows = [
    ['01-kawung-emas', `raka-sekar?to=${tok}`, 'Kawung Emas', 'Kawung Emas dengan link personal ?to= (nama tamu di-resolve server)'],
    ['02-mewah', 'demo-mewah', 'Mewah', 'Mewah: tirai marmer, hitam & emas'],
    ['03-botanikal', 'demo-botanikal', 'Botanikal', 'Botanikal: krem & sage, bunga cat air'],
    ['04-romansa', 'demo-romansa', 'Romansa', 'Romansa: amplop bersegel lilin, mawar & peony'],
  ];
  for (const [n, slug, label, cap] of flows) {
    await p.goto(`${BASE}/${slug}`, { waitUntil: 'networkidle' });
    await wait(p);
    await shot(p, `${n}-a-sampul`, `${cap} — sampul`);
    await p.getByRole('button', { name: /buka undangan/i }).click();
    if (n === '01-romansa') { await p.waitForTimeout(450); await shot(p, `${n}-b-amplop-terbuka`, `${label} — animasi amplop terbuka`); }
    await wait(p, 2400);
    await shot(p, `${n}-c-mempelai`, `${label} — bagian mempelai`);
    await p.evaluate(() => document.querySelectorAll('section')[1]?.scrollIntoView());
    await wait(p, 1500);
    await shot(p, `${n}-d-acara`, `${label} — waktu & tempat, hitung mundur`);
    await p.evaluate(() => document.querySelector('form')?.scrollIntoView());
    await wait(p, 1500);
    await shot(p, `${n}-e-rsvp`, `${label} — RSVP & ucapan`);
  }
  // RSVP sungguhan sebagai tamu personal
  await p.goto(`${BASE}/raka-sekar?to=${guests[6].token}`, { waitUntil: 'networkidle' });
  await p.getByRole('button', { name: /buka undangan/i }).click();
  await wait(p, 1200);
  await p.locator('textarea').fill('Selamat menempuh hidup baru. Semoga sakinah, mawaddah, warahmah.');
  await p.getByRole('button', { name: /kirim konfirmasi/i }).click();
  await wait(p, 1500);
  await p.evaluate(() => document.querySelector('form')?.scrollIntoView());
  await wait(p, 800);
  await shot(p, '05-rsvp-terkirim', 'RSVP terkirim ke API (tamu personal, kuota 5 orang)');

  // Tema lain dari registry (layout sama, palet berbeda)
  for (const slug of ['mawar', 'senja', 'surat', 'koran', 'parang', 'tenun', 'kartu-pos']) {
    await p.goto(`${BASE}/demo-${slug}`, { waitUntil: 'networkidle' });
    await wait(p);
    await shot(p, `06-registry-${slug}`, `Tema registry "${slug}" — dibuat dari panel admin, tanpa kode baru`);
  }
  await p.goto(`${BASE}/budi-ani`, { waitUntil: 'networkidle' });
  await shot(p, '07-expired', 'Undangan kedaluwarsa → kartu "Terima kasih"');
  await c.close();
}

// ---------- 2. /dev/themes & web marketing (desktop) ----------
{
  const { c, p } = await ctx({ width: 1760, height: 1000 });
  await p.goto(`${BASE}/dev/themes`, { waitUntil: 'networkidle' });
  await wait(p);
  await shot(p, '10-dev-themes', '/dev/themes — semua layout dengan data contoh');
  await p.setViewportSize({ width: 1440, height: 900 });
  for (const [n, path, cap, full] of [
    ['11-web-beranda', '/', 'Beranda (prerender) — hero berisi undangan asli dalam bingkai HP', true],
    ['12-web-harga', '/harga', 'Halaman harga (JSON-LD Product+Offer, FAQ)', true],
    ['13-web-tema', '/tema', 'Galeri tema dari registry, dikelompokkan per koleksi', false],
    ['14-web-tema-detail', '/tema/romansa', 'Halaman tema /tema/romansa', false],
    ['15-web-landing', '/undangan-pernikahan-digital', 'Landing keyword /undangan-pernikahan-digital', false],
    ['16-web-blog', '/blog/kata-kata-undangan-pernikahan', 'Artikel blog (JSON-LD Article)', true],
  ]) {
    await p.goto(BASE + path, { waitUntil: 'networkidle' });
    await wait(p, 3200);
    await shot(p, n, cap, { fullPage: full });
  }
  await c.close();
}

// ---------- 3. Dashboard pelanggan ----------
{
  const { c: c0, p: p0 } = await ctx({ width: 1440, height: 900 });
  await p0.goto(`${BASE}/app/#/masuk`, { waitUntil: 'networkidle' });
  await wait(p0, 800);
  await shot(p0, '20-login', 'Login: OTP WhatsApp atau Google (tanpa kata sandi)');
  await c0.close();

  const { c, p } = await ctx({ width: 1440, height: 900 }, 'client@niskala.test');
  const invs = (await api(c, '/invitations')).invitations;
  const main = invs.find((i) => i.slug === 'raka-sekar');
  const draft = invs.find((i) => i.slug === 'draft-a1b2c3');
  await p.goto(`${BASE}/app/#/`, { waitUntil: 'networkidle' }); await wait(p, 1200);
  await shot(p, '21-dashboard', 'Dashboard customer: daftar undangan');
  await p.goto(`${BASE}/app/#/tema`, { waitUntil: 'networkidle' }); await wait(p, 3500);
  await shot(p, '22-pilih-tema', 'Pilih tema dari registry (demo langsung)');
  await p.goto(`${BASE}/app/#/edit/${main.id}`, { waitUntil: 'networkidle' }); await wait(p, 3000);
  await shot(p, '23-editor-mempelai', 'Editor wizard langkah 1 + live preview');
  await p.getByLabel('Nama panggilan').first().fill('Rakai');
  await wait(p, 400);
  await shot(p, '24-editor-live', 'Perubahan tampil di pratinjau seketika (< 300 ms); autosave 2 detik');
  await p.getByLabel('Nama panggilan').first().fill('Raka');
  await p.getByRole('button', { name: /02\s*Acara/ }).click(); await wait(p, 1200);
  await shot(p, '25-editor-acara', 'Langkah 2: sesi acara, zona waktu, amplop digital');
  await p.getByRole('button', { name: /03\s*Foto/ }).click(); await wait(p, 1200);
  await shot(p, '26-editor-foto', 'Langkah 3: upload foto signed ke Cloudinary, titik fokus');
  await p.locator('#tema').selectOption('mawar'); await wait(p, 2800);
  await shot(p, '27-editor-ganti-tema', 'Ganti tema & palet langsung dari editor');
  await p.locator('#tema').selectOption('mewah'); await wait(p, 2500);
  await p.goto(`${BASE}/app/#/tamu/${main.id}`, { waitUntil: 'networkidle' }); await wait(p, 1500);
  await shot(p, '28-tamu', 'Tamu: link personal, impor CSV, kirim via wa.me, template pesan');
  await p.goto(`${BASE}/app/#/rsvp/${main.id}`, { waitUntil: 'networkidle' }); await wait(p, 1500);
  await shot(p, '29-rsvp', 'RSVP: badge Hadir/Tidak/Ragu, export Excel, moderasi ucapan');

  // Alur bayar lengkap dengan simulator iPaymu
  await p.goto(`${BASE}/app/#/paket/${draft.id}`, { waitUntil: 'networkidle' }); await wait(p, 1200);
  await p.getByPlaceholder('PAMERAN10').fill('PAMERAN10');
  await p.getByRole('button', { name: 'Pakai' }).click(); await wait(p, 800);
  await shot(p, '30-checkout', 'Checkout: pilih paket, kode promo, harga terkunci');
  await p.getByRole('button', { name: /bayar sekarang/i }).click();
  await p.waitForURL(/dev\/ipaymu/); await wait(p, 600);
  await shot(p, '31-ipaymu-sandbox', 'Simulator iPaymu (mode fake) — redirect payment');
  await p.getByRole('button', { name: /bayar berhasil/i }).click();
  await p.waitForURL(/bayar/); await wait(p, 2500);
  await shot(p, '32-bayar-sukses', 'Callback diverifikasi ulang ke API cek transaksi → undangan aktif');
  await c.close();
}

// ---------- 4. Admin & superadmin ----------
{
  const { c, p } = await ctx({ width: 1440, height: 900 }, 'super@niskala.test');
  for (const [tab, n, cap] of [['Order', '40-admin-order', 'Superadmin: order, callback, refund'], ['Tema', '41-admin-tema', 'Registry tema: tambah/edit/nonaktifkan/hapus'],
    ['Pengguna', '43-admin-role', 'Superadmin mengatur role: superadmin, admin, reseller, customer'], ['Moderasi', '44-admin-moderasi', 'Moderasi ucapan lintas undangan'], ['Audit', '45-admin-audit', 'Audit log (pembayaran, role, tema)']]) {
    await p.goto(`${BASE}/app/#/admin?tab=${tab}`, { waitUntil: 'networkidle' });
    await p.reload({ waitUntil: 'networkidle' });
    await wait(p, 1200);
    await shot(p, n, cap, { fullPage: tab === 'Tema' });
    if (tab === 'Tema') {
      await p.getByRole('button', { name: 'Edit' }).nth(0).click(); await wait(p, 600);
      await shot(p, '42-admin-tema-edit', 'Edit tema: layout, tier, palet warna (variabel CSS tervalidasi)', { fullPage: true });
    }
  }
  await c.close();
  const a = await ctx({ width: 1440, height: 900 }, 'admin@tandang.id');
  await a.p.goto(`${BASE}/app/#/admin`, { waitUntil: 'networkidle' }); await wait(a.p, 1200);
  await shot(a.p, '46-admin-biasa', 'Role admin: bisa kelola order & tema, refund hanya superadmin');
  await a.c.close();
}

await browser.close();
writeFileSync(`${OUT}/index.json`, JSON.stringify(shots, null, 2));
if (errors.length) { console.log('\nError halaman:\n' + errors.join('\n')); process.exitCode = 1; }
console.log(`\n${shots.length} screenshot → ${OUT}/`);

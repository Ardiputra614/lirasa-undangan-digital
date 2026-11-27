// Membuat gambar pratinjau tema untuk website (ringan, pengganti iframe demo).
// Jalankan server lokal dulu, lalu: node scripts/pratinjau-tema.mjs [http://localhost:8080]
// Jalankan ulang setiap tampilan sampul tema berubah, kemudian build frontend.
import { mkdirSync } from 'node:fs';
import { chromium } from 'playwright';
import sharp from 'sharp';

const base = process.argv[2] ?? 'http://localhost:8080';
const out = new URL('../apps/web/public/pratinjau/', import.meta.url).pathname;
mkdirSync(out, { recursive: true });
const { themes } = await (await fetch(base + '/api/v1/themes')).json();
const b = await chromium.launch({ channel: 'chrome' });
const p = await b.newPage({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 2, reducedMotion: 'reduce' });
for (const t of themes) {
  await p.goto(`${base}/demo-${t.slug}`, { waitUntil: 'networkidle' });
  await p.waitForTimeout(1500);
  const info = await sharp(await p.screenshot()).resize(480).webp({ quality: 68 }).toFile(out + t.slug + '.webp');
  console.log(t.slug, Math.round(info.size / 1024) + ' KB');
}
await b.close();

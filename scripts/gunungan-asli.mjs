// Mengolah foto gunungan asli menjadi gunungan berwarna asli (sunggingan) untuk tema Kawung Emas.
// Latar dan lubang tatah dibuat tembus, gagang di bawah dibuang. Ukiran tidak dicerminkan (cermin
// membuat ukiran tengah dobel), cukup diluruskan dan dipotong tepat di tengah siluetnya.
// Sumber & lisensi: ORNAMEN.md. Jalankan: node scripts/gunungan-asli.mjs
import sharp from 'sharp';
const src = 'assets/gunungan/asli-tropenmuseum-2267-176.jpg';
const out = 'apps/invite/public/gunungan-asli.webp';

const lum = (d, i) => 0.299 * d[i] + 0.587 * d[i + 1] + 0.114 * d[i + 2];
const sat = (d, i) => Math.max(d[i], d[i + 1], d[i + 2]) - Math.min(d[i], d[i + 1], d[i + 2]);
const alpha = (d, i) => (sat(d, i) > 40 ? 255 : Math.max(0, Math.min(255, (232 - lum(d, i)) * 9)));

// Siluet per baris: kolom paling kiri & kanan yang tidak tembus.
function siluet(d, W, H) {
  const rows = [];
  for (let y = 0; y < H; y++) {
    let a = -1, b = -1;
    for (let x = 0; x < W; x++) if (alpha(d, (y * W + x) * 3) > 128) { if (a < 0) a = x; b = x; }
    rows.push(a < 0 ? null : [a, b]);
  }
  const lebar = Math.max(...rows.map((r) => (r ? r[1] - r[0] : 0)));
  const top = rows.findIndex((r) => r && r[1] - r[0] > 2);
  let bottom = H - 1;
  while (!rows[bottom] || rows[bottom][1] - rows[bottom][0] < lebar * 0.5) bottom--; // gagang di bawah dibuang
  return { rows, lebar, top, bottom };
}

let img = sharp(src).removeAlpha().flatten({ background: '#ffffff' });
let { data, info } = await img.clone().raw().toBuffer({ resolveWithObject: true });
let s = siluet(data, info.width, info.height);
// Luruskan: pucuk harus tepat di atas titik tengah alas.
const pucuk = s.rows.slice(s.top, s.top + 12).filter(Boolean).map((r) => (r[0] + r[1]) / 2);
const pucukX = pucuk.reduce((a, b) => a + b, 0) / pucuk.length;
const alas = s.rows[s.bottom - 4];
const sudut = (Math.atan2(pucukX - (alas[0] + alas[1]) / 2, s.bottom - s.top) * 180) / Math.PI;
console.log('kemiringan', sudut.toFixed(2), 'derajat');
if (Math.abs(sudut) > 0.2) {
  const buf = await sharp(src).removeAlpha().rotate(sudut, { background: '#ffffff' }).toBuffer();
  img = sharp(buf);
  ({ data, info } = await img.clone().raw().toBuffer({ resolveWithObject: true }));
  s = siluet(data, info.width, info.height);
}
const { width: W } = info;
// Kotak potong simetris terhadap sumbu siluet (rata-rata tengah baris yang lebar).
const lebarBaris = s.rows.slice(s.top, s.bottom).filter((r) => r && r[1] - r[0] > s.lebar * 0.6);
const sumbu = lebarBaris.reduce((a, r) => a + (r[0] + r[1]) / 2, 0) / lebarBaris.length;
let kiri = Infinity, kanan = -Infinity;
for (let y = s.top; y <= s.bottom; y++) if (s.rows[y]) { kiri = Math.min(kiri, s.rows[y][0]); kanan = Math.max(kanan, s.rows[y][1]); }
const half = Math.ceil(Math.max(sumbu - kiri, kanan - sumbu)) + 3;
const x0 = Math.round(sumbu) - half, w = half * 2 + 1, y0 = s.top, h = s.bottom - s.top + 1;
const px = Buffer.alloc(w * h * 4);
for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) {
  const sx = x0 + x, sy = y0 + y;
  if (sx < 0 || sx >= W) continue;
  const i = (sy * W + sx) * 3;
  // warna asli sedikit dihangatkan dan dicerahkan agar terbaca di latar biru tua
  const c = [data[i], data[i + 1], data[i + 2]].map((v, j) => Math.min(255, Math.round(v * [1.12, 1.06, 0.96][j] + 10)));
  px.set([...c, alpha(data, i)], (y * w + x) * 4);
}
const res = await sharp(px, { raw: { width: w, height: h, channels: 4 } }).resize({ width: 280 }).sharpen().webp({ quality: 66, alphaQuality: 70 }).toFile(out);
console.log(out, res.width + 'x' + res.height, Math.round(res.size / 1024) + ' KB', 'sumbu', sumbu.toFixed(1), 'potong', x0, w);

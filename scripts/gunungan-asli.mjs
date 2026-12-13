// Mengolah foto gunungan asli menjadi gunungan berwarna asli (sunggingan) untuk tema Kawung Emas.
// Latar dan lubang tatah dibuat tembus, gagang dibuang, separuh kiri dicerminkan agar simetris.
// Sumber & lisensi: ORNAMEN.md. Jalankan: node scripts/gunungan-asli.mjs
import sharp from 'sharp';
const src = 'assets/gunungan/asli-tropenmuseum-2267-176.jpg';
const out = 'apps/invite/public/gunungan-asli.webp';
const { data, info } = await sharp(src).removeAlpha().raw().toBuffer({ resolveWithObject: true });
const { width: W, height: H } = info;
const at = (x, y) => (y * W + x) * 3;
const lum = (x, y) => { const i = at(x, y); return 0.299 * data[i] + 0.587 * data[i + 1] + 0.114 * data[i + 2]; };
const sat = (x, y) => { const i = at(x, y); return Math.max(data[i], data[i + 1], data[i + 2]) - Math.min(data[i], data[i + 1], data[i + 2]); };
const alpha = (x, y) => (sat(x, y) > 40 ? 255 : Math.max(0, Math.min(255, (232 - lum(x, y)) * 9)));
const span = (y) => { let a = -1, b = -1; for (let x = 0; x < W; x++) if (alpha(x, y) > 128) { if (a < 0) a = x; b = x; } return a < 0 ? null : [a, b]; };
const rows = Array.from({ length: H }, (_, y) => span(y));
const lebar = Math.max(...rows.map((r) => (r ? r[1] - r[0] : 0)));
const top = rows.findIndex(Boolean);
let bottom = H - 1;
while (!rows[bottom] || rows[bottom][1] - rows[bottom][0] < lebar * 0.5) bottom--;
const mids = rows.slice(top, bottom).filter((r) => r && r[1] - r[0] > lebar * 0.5).map((r) => (r[0] + r[1]) / 2).sort((a, b) => a - b);
const axis = Math.round(mids[mids.length >> 1]);
const gagang = 7; // setengah lebar gagang (cempurit) di sumbu: diambil dari kolom di sebelahnya
const half = Math.ceil(lebar / 2) + 2, w = half * 2, h = bottom - top + 1;
const px = Buffer.alloc(w * h * 4);
for (let y = 0; y < h; y++) for (let x = 0; x < half; x++) {
  let sx = axis - half + x;
  if (sx > axis - gagang) sx = axis - gagang - (sx - (axis - gagang)); // tutup gagang dengan cermin pendek
  const sy = top + y;
  if (sx < 0) continue;
  const i = at(sx, sy);
  // warna asli sedikit dihangatkan dan dicerahkan agar terbaca di latar biru tua
  const c = [data[i], data[i + 1], data[i + 2]].map((v, j) => Math.min(255, Math.round(v * [1.12, 1.06, 0.96][j] + 10)));
  const a = alpha(sx, sy);
  for (const dx of [x, w - 1 - x]) px.set([...c, a], (y * w + dx) * 4);
}
const res = await sharp(px, { raw: { width: w, height: h, channels: 4 } }).resize({ width: 280 }).sharpen().webp({ quality: 66, alphaQuality: 70 }).toFile(out);
console.log(out, res.width + 'x' + res.height, Math.round(res.size / 1024) + ' KB');

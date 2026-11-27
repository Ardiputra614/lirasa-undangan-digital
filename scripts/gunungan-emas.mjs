// Mengolah foto gunungan asli menjadi gunungan emas simetris untuk tema Kawung Emas.
// Sumber & lisensi: ORNAMEN.md. Jalankan: node scripts/gunungan-emas.mjs
import sharp from 'sharp';
const src = 'assets/gunungan/asli-tropenmuseum-2267-176.jpg';
const out = 'apps/invite/public/gunungan-emas.webp';
const { data, info } = await sharp(src).removeAlpha().raw().toBuffer({ resolveWithObject: true });
const { width: W, height: H } = info;
const lum = (x, y) => { const i = (y * W + x) * 3; return 0.299 * data[i] + 0.587 * data[i + 1] + 0.114 * data[i + 2]; };
const sat = (x, y) => { const i = (y * W + x) * 3; return Math.max(data[i], data[i + 1], data[i + 2]) - Math.min(data[i], data[i + 1], data[i + 2]); };
const alpha = (x, y) => (sat(x, y) > 40 ? 255 : Math.max(0, Math.min(255, (232 - lum(x, y)) * 9))); // latar & lubang tatah putih jadi tembus
const span = (y) => { let a = -1, b = -1; for (let x = 0; x < W; x++) if (alpha(x, y) > 128) { if (a < 0) a = x; b = x; } return a < 0 ? null : [a, b]; };
const rows = Array.from({ length: H }, (_, y) => span(y));
const lebar = Math.max(...rows.map((r) => (r ? r[1] - r[0] : 0)));
const top = rows.findIndex(Boolean);
let bottom = H - 1;
while (!rows[bottom] || rows[bottom][1] - rows[bottom][0] < lebar * 0.5) bottom--; // buang gagang di bawah
// sumbu = tengah badan (median titik tengah tiap baris lebar)
const mids = rows.slice(top, bottom).filter((r) => r && r[1] - r[0] > lebar * 0.5).map((r) => (r[0] + r[1]) / 2).sort((a, b) => a - b);
const axis = Math.round(mids[mids.length >> 1]);
const half = Math.ceil(lebar / 2) + 2, w = half * 2, h = bottom - top + 1;
// rentang terang foto dipetakan ke gradasi emas
const ramp = [[0, [70, 45, 8]], [0.35, [150, 108, 34]], [0.65, [214, 172, 82]], [1, [255, 240, 184]]];
const emas = (t) => { let i = 1; while (i < ramp.length - 1 && t > ramp[i][0]) i++; const [p0, c0] = ramp[i - 1], [p1, c1] = ramp[i]; const k = (t - p0) / (p1 - p0); return c0.map((c, j) => Math.round(c + (c1[j] - c) * k)); };
const px = Buffer.alloc(w * h * 4);
for (let y = 0; y < h; y++) for (let x = 0; x < half; x++) {
  const sx = axis - half + x, sy = top + y;
  if (sx < 0) continue;
  const c = emas(Math.min(1, Math.max(0, (lum(sx, sy) - 20) / 170)) ** 0.8), a = alpha(sx, sy);
  for (const dx of [x, w - 1 - x]) px.set([...c, a], (y * w + dx) * 4); // separuh kiri dicerminkan: simetris sempurna
}
const res = await sharp(px, { raw: { width: w, height: h, channels: 4 } }).resize({ width: 280 }).sharpen().webp({ quality: 68, alphaQuality: 70 }).toFile(out);
console.log(out, res.width + 'x' + res.height, Math.round(res.size / 1024) + ' KB');

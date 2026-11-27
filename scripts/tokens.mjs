// Mengubah design-system/tokens.json menjadi CSS variables (packages/ui/tokens.css).
import { readFileSync, writeFileSync } from 'node:fs';
const t = JSON.parse(readFileSync(new URL('../design-system/tokens.json', import.meta.url)));
// Fallback lokal ditambahkan setelah font Google agar tampilan tetap dekat bila font gagal dimuat.
const fallback = { display: ', "Crimson Text", Cardo', sans: ', "DM Sans"', mono: ', "DejaVu Sans Mono"' };
const vars = (theme) => t.color.tokens.map((c) => `  --${c.name}: ${c.value[theme]};`).join('\n');
let css = `/* Dibuat otomatis oleh scripts/tokens.mjs dari design-system/tokens.json. Jangan edit manual. */\n:root, [data-tone="kertas"] {\n${vars('kertas')}\n`;
for (const [k, v] of Object.entries(t.type.families)) css += `  --font-${k}: ${v.replace(/^("[^"]+")/, "$1" + fallback[k])};\n`;
for (const g of t.type.groups) for (const s of g.styles) css += `  --type-${s.name}: ${s.fontWeight} ${s.fontSize}/${s.lineHeight} var(--font-${g.family});\n`;
for (const s of t.spacing.tokens) css += `  --${s.name}: ${s.value};\n`;
for (const r of t.radius.tokens) css += `  --${r.name}: ${r.value};\n`;
css += `}\n[data-tone="malam"] {\n${vars('malam')}\n}\n@media (prefers-color-scheme: dark) { [data-tone="auto"] {\n${vars('malam')}\n} }\n`;
writeFileSync(new URL('../packages/ui/tokens.css', import.meta.url), css);
console.log('packages/ui/tokens.css ditulis:', t.color.tokens.length, 'warna');

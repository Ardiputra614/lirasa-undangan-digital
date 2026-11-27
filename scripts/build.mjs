// Build semua frontend dengan esbuild (pengganti Vite di sandbox tanpa akses npm).
// Pemakaian: node scripts/build.mjs [invite|app|web|all] [--watch]
import * as esbuild from 'esbuild';
import { mkdirSync, rmSync, writeFileSync, readFileSync, copyFileSync, existsSync, readdirSync, cpSync } from 'node:fs';
import { gzipSync } from 'node:zlib';
import { join, dirname, basename } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const target = process.argv[2] ?? 'all';
const prod = process.env.NODE_ENV !== 'development';
const alias = {
  '@niskala/schema': join(root, 'packages/schema/src/index.ts'),
  '@niskala/themes': join(root, 'packages/themes/src/index.ts'),
};
const common = {
  bundle: true, minify: prod, sourcemap: prod ? false : 'inline', target: ['es2020', 'safari15', 'chrome100'],
  jsx: 'automatic', loader: { '.module.css': 'local-css', '.css': 'css', '.json': 'json' }, alias,
  define: { 'process.env.NODE_ENV': JSON.stringify(prod ? 'production' : 'development') },
  external: ['/assets/*'], nodePaths: [join(root, 'node_modules')], logLevel: 'warning', legalComments: 'none',
};

const kb = (n) => (n / 1024).toFixed(1) + ' KB';

// Temukan layout di packages/themes/src/layouts/*.tsx -> { majalah: path, ... } dan tulis layouts.gen.ts.
function discoverLayouts() {
  const dir = join(root, 'packages/themes/src/layouts');
  const out = {};
  for (const f of readdirSync(dir)) if (/^[A-Z][A-Za-z0-9]*\.tsx$/.test(f)) out[f.replace('.tsx', '').toLowerCase()] = join(dir, f);
  const gen = `// DIBUAT OTOMATIS oleh scripts/build.mjs. Jangan edit; tambahkan file di layouts/ saja.\nimport type { ComponentType } from 'react';\nimport type { ThemeProps } from './shared';\n\n` +
    `export const LAYOUTS = ${JSON.stringify(Object.keys(out))} as const;\n\n` +
    `export const loadTheme: Record<string, () => Promise<{ default: ComponentType<ThemeProps> }>> = {\n` +
    Object.keys(out).map((k) => `  ${k}: () => import('./layouts/${basename(out[k])}'),`).join('\n') + `\n};\n`;
  const genPath = join(root, 'packages/themes/src/layouts.gen.ts');
  if (!existsSync(genPath) || readFileSync(genPath, 'utf8') !== gen) writeFileSync(genPath, gen);
  return out;
}

async function buildInvite() {
  const out = join(root, 'apps/invite/dist');
  rmSync(out, { recursive: true, force: true });
  mkdirSync(out, { recursive: true });
  cpSync(join(root, 'apps/invite/public'), out, { recursive: true }); // aset statis undangan
  const r = await esbuild.build({
    ...common, format: 'esm', splitting: true, outdir: out, metafile: true,
    entryNames: '[name]-[hash]', chunkNames: 'c-[hash]',
    entryPoints: {
      main: join(root, 'apps/invite/src/main.tsx'),
      ...discoverLayouts(),
    },
  });
  const dev = await esbuild.build({ ...common, format: 'esm', outdir: out, entryNames: '[name]', entryPoints: { 'dev-themes': join(root, 'apps/invite/src/dev-themes.tsx') } });
  copyFileSync(join(root, 'apps/invite/dev-themes.html'), join(out, 'dev-themes.html'));
  const mf = { main: '', themes: {} };
  const sizes = {};
  for (const [file, o] of Object.entries(r.metafile.outputs)) {
    const name = basename(file);
    if (!o.entryPoint) continue;
    const entry = basename(o.entryPoint).replace(/\.tsx$/, '').toLowerCase();
    if (entry === 'main') mf.main = name;
    else if (name.endsWith('.js')) { mf.themes[entry] = { ...(mf.themes[entry] || {}), js: name }; if (o.cssBundle) mf.themes[entry].css = basename(o.cssBundle); }
  }
  writeFileSync(join(out, 'manifest.json'), JSON.stringify(mf, null, 2));
  // Ukuran JS gzip per halaman undangan = main + tema + chunk bersama yang diimpor.
  const outputs = r.metafile.outputs;
  const gz = (f) => gzipSync(readFileSync(join(root, f))).length;
  const closure = (f, seen = new Set()) => { if (seen.has(f)) return seen; seen.add(f); for (const i of outputs[f].imports) if (i.kind === 'import-statement' && outputs[i.path]) closure(i.path, seen); return seen; };
  const rel = (n) => Object.keys(outputs).find((k) => k.endsWith('/' + n));
  for (const [t, v] of Object.entries(mf.themes)) {
    const files = new Set([...closure(rel(mf.main)), ...closure(rel(v.js))]);
    sizes[t] = [...files].reduce((s, f) => s + gz(f), 0);
  }
  console.log('invite: manifest', JSON.stringify(mf));
  for (const [t, n] of Object.entries(sizes)) console.log(`  JS gzip halaman tema ${t}: ${kb(n)} ${n < 250 * 1024 ? '(< 250 KB ✓)' : '(MELEBIHI 250 KB)'}`);
  writeFileSync(join(out, 'sizes.json'), JSON.stringify(sizes));
}

async function buildApp() {
  discoverLayouts();
  const out = join(root, 'apps/app/dist');
  rmSync(out, { recursive: true, force: true });
  mkdirSync(join(out, 'assets'), { recursive: true });
  const r = await esbuild.build({ ...common, format: 'esm', splitting: true, outdir: join(out, 'assets'), metafile: true,
    entryNames: '[name]-[hash]', chunkNames: 'c-[hash]', entryPoints: { app: join(root, 'apps/app/src/main.tsx') } });
  const entry = Object.entries(r.metafile.outputs).find(([, o]) => o.entryPoint)?.[0];
  const css = r.metafile.outputs[entry].cssBundle;
  const { compileTailwind } = await import('./tailwind.mjs');
  const tw = await compileTailwind(join(root, 'apps/app/src'), join(root, 'apps/app/src/app.css'));
  writeFileSync(join(out, 'assets/tw.css'), tw);
  const html = readFileSync(join(root, 'apps/app/index.html'), 'utf8')
    .replace('<!--CSS-->', `<link rel="stylesheet" href="/app/assets/tw.css">${css ? `<link rel="stylesheet" href="/app/assets/${basename(css)}">` : ''}`)
    .replace('<!--JS-->', `<script type="module" src="/app/assets/${basename(entry)}"></script>`);
  writeFileSync(join(out, 'index.html'), html);
  console.log('app:', basename(entry), 'tailwind', kb(tw.length));
}

async function buildWeb() {
  rmSync(join(root, 'apps/web/dist'), { recursive: true, force: true }); // halaman yang sudah dihapus tidak boleh ikut ter-embed
  const tmp = join(root, 'apps/web/.prerender.mjs');
  await esbuild.build({ ...common, minify: false, platform: 'node', format: 'esm', target: 'node20', outfile: tmp, external: ['sharp'], entryPoints: [join(root, 'apps/web/src/prerender.tsx')],
    banner: { js: "import { createRequire } from 'module'; const require = createRequire(import.meta.url);" } });
  await import(tmp + '?t=' + Date.now());
  rmSync(tmp);
  rmSync(tmp.replace(/mjs$/, 'css'), { force: true });
}

// Salin hasil build ke server/web/files/<nama> agar ikut di-embed (go:embed) ke binary Go.
function syncEmbed(name) {
  const src = join(root, `apps/${name}/dist`);
  const dst = join(root, `server/web/files/${name}`);
  rmSync(dst, { recursive: true, force: true });
  if (existsSync(src)) cpSync(src, dst, { recursive: true });
  console.log(`embed: apps/${name}/dist -> server/web/files/${name}`);
}

const jobs = { invite: buildInvite, app: buildApp, web: buildWeb };
for (const [k, fn] of Object.entries(jobs)) if (target === 'all' || target === k) { await fn(); syncEmbed(k); }

// Kompilasi Tailwind v4 lewat API `compile` (tanpa @tailwindcss/cli/oxide yang tidak tersedia offline).
// Kandidat kelas diekstrak dari file sumber dengan regex sederhana, mirip cara scanner oxide bekerja.
import { compile } from 'tailwindcss';
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { createRequire } from 'node:module';

const require = createRequire(import.meta.url);

function files(dir) {
  return readdirSync(dir).flatMap((f) => {
    const p = join(dir, f);
    return statSync(p).isDirectory() ? files(p) : /\.(tsx?|html)$/.test(f) ? [p] : [];
  });
}

export async function compileTailwind(srcDir, cssFile) {
  const css = readFileSync(cssFile, 'utf8');
  const compiler = await compile(css, {
    base: dirname(cssFile),
    async loadStylesheet(id, base) {
      const path = id === 'tailwindcss' ? require.resolve('tailwindcss/index.css') : id.startsWith('.') ? join(base, id) : require.resolve(id);
      return { path, base: dirname(path), content: readFileSync(path, 'utf8') };
    },
  });
  const cands = new Set();
  for (const f of files(srcDir)) for (const m of readFileSync(f, 'utf8').matchAll(/[A-Za-z0-9_\-:\/\.\[\]#%()!@>]+/g)) cands.add(m[0].replace(/^[\.!]+|[\.]+$/g, ''));
  return compiler.build([...cands]);
}

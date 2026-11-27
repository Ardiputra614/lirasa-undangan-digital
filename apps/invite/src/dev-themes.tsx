// /dev/themes: ketiga tema dengan data contoh, masing-masing di bingkai HP seperti mockup.
import { createRoot } from 'react-dom/client';
import { useRef, useState, type ComponentType } from 'react';
import { SAMPLE, type PageData, type ThemeName } from '@niskala/schema';
import Botanikal from '../../../packages/themes/src/layouts/Botanikal';
import Mewah from '../../../packages/themes/src/layouts/Mewah';
import Pawiwahan from '../../../packages/themes/src/layouts/Pawiwahan';
import type { ThemeProps } from '../../../packages/themes/src/shared';
import registry from '../../../packages/schema/themes.seed.json';

// Layout koleksi Klasik: palet langsung dari registry (slug tema).
const KLASIK: Record<string, string> = { botanikal: 'botanikal', mewah: 'mewah', pawiwahan: 'kawung-emas' };
const regPals = (slug: string) => Object.fromEntries(((registry as { slug: string; palettes: { key: string; label: string; vars: Record<string, string> | null }[] }[]).find((t) => t.slug === slug)?.palettes ?? [])
  .map((p, i) => [i === 0 ? 'default' : p.key, { label: p.label, vars: p.vars ?? {} }]));
const palsOf = (id: string): Record<string, { label: string; vars?: Record<string, string> }> => regPals(KLASIK[id]);

const THEMES: { id: ThemeName; name: string; C: ComponentType<ThemeProps>; note: string }[] = [
  { id: 'botanikal', name: 'Botanikal', C: Botanikal, note: 'Krem & sage, bunga cat air, kelopak berjatuhan. Dancing Script + Cormorant + Jost.' },
  { id: 'mewah', name: 'Mewah', C: Mewah, note: 'Marmer, hitam & emas, tirai marmer terbelah. Bodoni Moda + Inter.' },
  { id: 'pawiwahan', name: 'Kawung Emas', C: Pawiwahan, note: 'Navy & emas, motif kawung, gunungan membuka panggung. Cinzel + Dancing Script.' },
];

function Phone({ t, guest }: { t: (typeof THEMES)[number]; guest: string }) {
  const screen = useRef<HTMLDivElement>(null);
  const [palette, setPalette] = useState('default');
  const data: PageData = { slug: 'raka-sekar', theme: t.id, palette, vars: palsOf(t.id)[palette]?.vars ?? null, ornaments: null, preview: false, branding: true, content: SAMPLE, cloud: 'demo', api: '/api/v1/public/demo-' + t.id,
    guest: guest ? { name: guest, pax_quota: 2, token: 'demo' } : null };
  return (
    <figure className="col">
      <figcaption><b>{t.name}</b><span>{t.note}</span>
        <span className="pal" role="group" aria-label={`Palet ${t.name}`}>{Object.entries(palsOf(t.id)).map(([k, v]) =>
          <button key={k} type="button" aria-pressed={palette === k} onClick={() => setPalette(k)}>{v.label}</button>)}</span>
      </figcaption>
      <div className="phone"><div className="screen" ref={screen} data-screen={t.id}><t.C data={data} scrollRoot={screen} editor /></div></div>
    </figure>
  );
}

function Dev() {
  const params = new URLSearchParams(location.search);
  const only = params.get('tema');
  const guest = params.get('to') ?? 'Bapak Andi Pratama & Keluarga';
  return (
    <main className="shell">
      <h1>Niskala — layout tema undangan</h1>
      <p className="lead">Komponen React produksi (packages/themes) dengan data contoh. Tekan "Buka undangan" lalu scroll. Data fiktif.</p>
      <div className="row">{THEMES.filter((t) => !only || t.id === only).map((t) => <Phone key={t.id} t={t} guest={guest} />)}</div>
    </main>
  );
}

createRoot(document.getElementById('root')!).render(<Dev />);

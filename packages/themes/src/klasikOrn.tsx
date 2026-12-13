import { useId, useState } from 'react';
import './ornaments.css';

/**
 * Gunungan berwarna asli dari foto wayang kulit (diolah scripts/gunungan-asli.mjs, sumber di ORNAMEN.md).
 * Bila gambar gagal dimuat, pakai SVG cadangan.
 */
export function Gunungan({ width = 120, className, style }: { width?: number; className?: string; style?: React.CSSProperties }) {
  const [gagal, setGagal] = useState(false);
  if (gagal) return <GununganSVG width={width} className={className} style={style} />;
  return <img src="/assets/invite/gunungan-asli.webp" width={width} height={Math.round((width * 474) / 280)} alt="" aria-hidden="true"
    className={className} style={style} decoding="async" onError={() => setGagal(true)} />;
}

/** Cadangan: gunungan SVG simetris. */
function GununganSVG({ width = 120, className, style }: { width?: number; className?: string; style?: React.CSSProperties }) {
  const g = `url(#g${useId().replace(/:/g, '')})`;
  const gelap = '#3A2808';
  const separuh = (
    <g>
      {/* sulur pohon hayat, daun, dan bunga */}
      <g fill="none" stroke={gelap} strokeWidth="2">
        <path d="M100 176 C84 170 62 172 54 156 C47 141 64 130 73 141 C79 149 70 158 64 151" />
        <path d="M100 134 C86 128 68 128 62 112 C57 98 72 89 80 98 C85 105 78 112 73 107" />
        <path d="M100 94 C90 89 77 87 74 74 C72 63 84 59 88 68 C91 74 85 78 82 75" />
        <path d="M54 202 C40 196 32 182 34 164" />
      </g>
      <g fill={gelap}>
        <path d="M56 158 C42 154 32 162 28 174 C41 175 51 170 56 158 Z" />
        <path d="M63 114 C51 108 41 113 36 125 C48 128 57 123 63 114 Z" />
        <path d="M75 75 C66 68 57 70 51 79 C61 84 69 82 75 75 Z" />
        <path d="M100 156 C90 154 84 146 84 136 C94 139 99 146 100 156 Z" />
        <path d="M100 114 C92 112 87 105 87 97 C95 100 99 106 100 114 Z" />
        <circle cx="46" cy="196" r="3" /><circle cx="40" cy="148" r="2.4" /><circle cx="56" cy="96" r="2.2" /><circle cx="84" cy="48" r="2" /><circle cx="73" cy="190" r="2.4" />
      </g>
    </g>
  );
  return (
    <svg viewBox="0 0 200 262" width={width} className={className} style={{ height: 'auto', ...style }} aria-hidden="true" focusable="false">
      <defs>
        {/* gradasi simetris kiri-kanan */}
        <linearGradient id={g.slice(5, -1)} gradientUnits="userSpaceOnUse" x1="14" y1="0" x2="186" y2="0">
          <stop offset="0" stopColor="#8F6B2B" /><stop offset=".25" stopColor="#D2AC5F" /><stop offset=".5" stopColor="#FFF1C4" />
          <stop offset=".75" stopColor="#D2AC5F" /><stop offset="1" stopColor="#8F6B2B" />
        </linearGradient>
      </defs>
      <path d="M100 4 C122 42 176 92 182 148 C186 186 172 212 152 226 H48 C28 212 14 186 18 148 C24 92 78 42 100 4 Z" fill={g} />
      <path d="M100 18 C118 50 166 96 170 148 C173 180 162 202 146 214 H54 C38 202 27 180 30 148 C34 96 82 50 100 18 Z" fill="none" stroke={gelap} strokeWidth="1.4" />
      {separuh}<g transform="translate(200 0) scale(-1 1)">{separuh}</g>
      <path d="M100 214 V44" stroke={gelap} strokeWidth="3" />
      <path d="M100 48 C91 39 93 28 100 20 C107 28 109 39 100 48 Z" fill={gelap} />
      {/* gapura */}
      <path d="M62 198 L100 174 L138 198 Z M72 198 H128 V226 H72 Z" fill={gelap} />
      <path d="M88 226 V209 C88 201 112 201 112 209 V226 Z" fill={g} />
      <path d="M100 203 V226" stroke={gelap} strokeWidth="1.4" />
      <path d="M76 195 L100 181 L124 195" fill="none" stroke={g} strokeWidth="1.4" />
      {/* palemahan */}
      <path d="M40 226 H160 L152 240 H48 Z M56 243 H144 L137 256 H63 Z" fill={g} />
    </svg>
  );
}

/** Bunga kawung kecil (empat kelopak) untuk titik timeline. */
export function KawungDot() {
  return (
    <svg viewBox="0 0 32 32" width="32" height="32" fill="none" stroke="var(--gold)" strokeWidth="1.3">
      <ellipse cx="16" cy="8" rx="4.5" ry="7" /><ellipse cx="16" cy="24" rx="4.5" ry="7" /><ellipse cx="8" cy="16" rx="7" ry="4.5" /><ellipse cx="24" cy="16" rx="7" ry="4.5" />
      <circle cx="16" cy="16" r="2" fill="var(--gold)" />
    </svg>
  );
}

const HATI = 'M50 40 C34 29 28 22 28 14 C28 8 33 4 39 4 C44 4 48 7 50 12 C52 7 56 4 61 4 C67 4 72 8 72 14 C72 22 66 29 50 40 Z';

/**
 * Ornamen cinta sesuai tema, SVG gambar tangan: `daun` hati diapit ranting (Botanikal),
 * `cincin` sepasang cincin (Mewah), `ukir` hati emas berukir kawung (Kawung Emas).
 */
export function Cinta({ v, width = 110 }: { v: 'daun' | 'cincin' | 'ukir'; width?: number }) {
  const cermin = (isi: React.ReactNode) => <>{isi}<g transform="translate(100 0) scale(-1 1)">{isi}</g></>;
  return (
    <svg viewBox="0 0 100 44" width={width} className="tg-cinta" fill="none" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" focusable="false">
      {v === 'daun' && <>
        {cermin(<g stroke="var(--sage,#6F7F5C)" strokeWidth=".9">
          <path d="M42 34 C30 38 16 34 6 24" />
          <g fill="var(--leaf,#E3E7D8)"><path d="M32 35 C28 29 22 29 18 31 C22 36 28 37 32 35 Z" /><path d="M20 32 C18 25 13 23 8 23 C10 29 15 32 20 32 Z" /><path d="M12 28 C13 22 11 18 7 16 C5 21 7 26 12 28 Z" /></g>
        </g>)}
        <path className="denyut" d={HATI} fill="#E9A7AE" stroke="#B96A74" strokeWidth="1" />
      </>}
      {v === 'cincin' && <g stroke="var(--gold,#8A6A2F)">
        {cermin(<path d="M2 28 H24" strokeWidth=".7" />)}
        <circle cx="42" cy="28" r="13" strokeWidth="2" /><circle cx="58" cy="28" r="13" strokeWidth="2" />
        <path d="M42 15 L37 9 L40 5 H44 L47 9 Z" strokeWidth="1" />
        <path className="denyut" d="M58 12 C54 9 53 8 53 6 C53 3 57 3 58 5 C59 3 63 3 63 6 C63 8 62 9 58 12 Z" fill="var(--gold,#8A6A2F)" stroke="none" />
      </g>}
      {v === 'ukir' && <g stroke="var(--gold,#C9A45C)">
        {cermin(<g strokeWidth="1"><path d="M26 22 C18 22 12 28 6 24 C2 21 5 15 9 18 C11 20 9 22 8 21" /><circle cx="3" cy="30" r="1" fill="var(--gold,#C9A45C)" stroke="none" /></g>)}
        <g className="denyut">
          <path d={HATI} strokeWidth="1.6" />
          <g strokeWidth=".8"><ellipse cx="50" cy="15" rx="3" ry="5" /><ellipse cx="50" cy="27" rx="3" ry="5" /><ellipse cx="44" cy="21" rx="5" ry="3" /><ellipse cx="56" cy="21" rx="5" ry="3" /></g>
          <circle cx="50" cy="21" r="1.4" fill="var(--gold,#C9A45C)" stroke="none" />
        </g>
      </g>}
    </svg>
  );
}

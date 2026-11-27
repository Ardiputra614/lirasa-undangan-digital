// Ornamen botani gambar tangan (SVG). Bunga lokal: melati, kenanga, kantil, padi.
import { useId, type CSSProperties } from 'react';
import './ornaments.css';

type C = { ink: string; petal: string; leaf: string; accent?: string };
const d = (s: number) => ({ ['--d' as string]: `${s}s` }) as CSSProperties;

/** Daun dengan tulang daun. */
export function Leaf({ x, y, r, s = 1, c, delay = 0 }: { x: number; y: number; r: number; s?: number; c: C; delay?: number }) {
  return (
    <g transform={`translate(${x} ${y}) rotate(${r}) scale(${s})`}>
      <g className="tg-bloom" style={d(delay)}>
        <path d="M0 0 C 9 -9, 27 -10, 40 0 C 27 10, 9 9, 0 0 Z" fill={c.leaf} stroke={c.ink} strokeWidth={0.9 / s} />
        <path className="ln" d="M2 0 C 14 -1, 26 -1, 37 0" stroke={c.ink} strokeWidth={0.6 / s} opacity=".7" />
        <path className="ln" d="M12 0 l6 -4 M20 0 l6 -4 M12 0 l6 4 M20 0 l6 4" stroke={c.ink} strokeWidth={0.45 / s} opacity=".45" />
      </g>
    </g>
  );
}

/** Melati: 5–8 kelopak lonjong, pusat kecil. */
export function Melati({ x, y, s = 1, r = 0, c, delay = 0, petals = 6 }: { x: number; y: number; s?: number; r?: number; c: C; delay?: number; petals?: number }) {
  return (
    <g transform={`translate(${x} ${y}) rotate(${r}) scale(${s})`}>
      <g className="tg-bloom" style={d(delay)}>
        {Array.from({ length: petals }, (_, i) => (
          <path key={i} transform={`rotate(${(360 / petals) * i})`} d="M0 0 C -6 -6, -6.5 -17, 0 -22 C 6.5 -17, 6 -6, 0 0 Z" fill={c.petal} stroke={c.ink} strokeWidth={0.8} />
        ))}
        {Array.from({ length: petals }, (_, i) => (
          <path key={'v' + i} transform={`rotate(${(360 / petals) * i})`} d="M0 -4 L0 -15" stroke={c.ink} strokeWidth={0.35} opacity=".4" />
        ))}
        <circle r="3.2" fill={c.accent ?? '#E2C27A'} stroke={c.ink} strokeWidth={0.6} />
      </g>
    </g>
  );
}

/** Kuncup melati. */
function Bud({ x, y, r, s = 1, c, delay = 0 }: { x: number; y: number; r: number; s?: number; c: C; delay?: number }) {
  return (
    <g transform={`translate(${x} ${y}) rotate(${r}) scale(${s})`}>
      <g className="tg-bloom" style={d(delay)}>
        <path d="M0 0 C -4 -5, -4 -13, 0 -17 C 4 -13, 4 -5, 0 0 Z" fill={c.petal} stroke={c.ink} strokeWidth={0.8} />
        <path d="M-2.5 1 C -1 -2, 1 -2, 2.5 1 L0 4 Z" fill={c.leaf} stroke={c.ink} strokeWidth={0.6} />
      </g>
    </g>
  );
}

/** Kenanga: 6 kelopak panjang terkulai dan bergelombang. */
export function Kenanga({ x, y, s = 1, r = 0, c, delay = 0 }: { x: number; y: number; s?: number; r?: number; c: C; delay?: number }) {
  const ang = [-150, -110, -70, -30, 10, 200];
  return (
    <g transform={`translate(${x} ${y}) rotate(${r}) scale(${s})`}>
      <g className="tg-bloom" style={d(delay)}>
        {ang.map((a, i) => (
          <path key={i} transform={`rotate(${a})`} d="M0 0 C 8 -3, 16 3, 24 0 C 32 -3, 38 4, 46 2 C 38 7, 30 5, 24 6 C 15 7, 7 4, 0 3 Z" fill={c.petal} stroke={c.ink} strokeWidth={0.8} />
        ))}
        <circle r="4.5" fill={c.leaf} stroke={c.ink} strokeWidth={0.7} />
      </g>
    </g>
  );
}

/** Ranting melati: batang melengkung, daun, bunga, kuncup. Dipakai di sampul Majalah. */
export function SprigMelati({ c, width = 220, className, style, flip }: { c: C; width?: number; className?: string; style?: CSSProperties; flip?: boolean }) {
  return (
    <svg viewBox="0 0 220 260" width={width} className={`tg-orn tg-draw ${className ?? ''}`} style={{ ...style, transform: flip ? 'scaleX(-1)' : undefined }} aria-hidden="true">
      <g className="tg-sway" style={{ transformOrigin: '20px 250px' }}>
        <path className="ln" pathLength={1} d="M20 250 C 40 190, 60 150, 110 110 C 150 78, 170 50, 190 20" stroke={c.ink} strokeWidth="1.6" />
        <path className="ln" pathLength={1} style={d(.3)} d="M74 160 C 92 150, 110 152, 128 166" stroke={c.ink} strokeWidth="1.2" />
        <path className="ln" pathLength={1} style={d(.5)} d="M140 88 C 120 70, 112 52, 116 30" stroke={c.ink} strokeWidth="1.1" />
        <Leaf x={40} y={205} r={-60} c={c} delay={.5} />
        <Leaf x={58} y={172} r={-140} s={.9} c={c} delay={.6} />
        <Leaf x={96} y={124} r={-20} s={.95} c={c} delay={.7} />
        <Leaf x={150} y={80} r={-150} s={.8} c={c} delay={.8} />
        <Leaf x={168} y={52} r={-40} s={.75} c={c} delay={.9} />
        <Melati x={130} y={168} s={1.05} r={10} c={c} delay={1.0} />
        <Melati x={116} y={28} s={.85} r={-20} c={c} delay={1.15} />
        <Melati x={192} y={18} s={.75} r={30} c={c} delay={1.3} />
        <Bud x={82} y={150} r={-30} c={c} delay={1.2} />
        <Bud x={104} y={112} r={20} s={.9} c={c} delay={1.35} />
        <Bud x={176} y={40} r={50} s={.8} c={c} delay={1.45} />
      </g>
    </svg>
  );
}

/** Buket kecil untuk pembatas bagian. */
export function Divider({ c, width = 120 }: { c: C; width?: number }) {
  return (
    <svg viewBox="0 0 120 40" width={width} className="tg-orn tg-draw" aria-hidden="true">
      <path className="ln" pathLength={1} d="M4 20 H46 M74 20 H116" stroke={c.ink} strokeWidth="1" />
      <Leaf x={52} y={22} r={-160} s={.45} c={c} />
      <Leaf x={68} y={22} r={-20} s={.45} c={c} />
      <Melati x={60} y={18} s={.55} c={c} delay={.4} />
    </svg>
  );
}

/** Cap lingkaran berputar pelan dengan teks melingkar. */
export function Seal({ text, c, size = 96 }: { text: string; c: C; size?: number }) {
  const id = 'tg-seal' + useId().replace(/:/g, '');
  return (
    <svg viewBox="0 0 100 100" width={size} className="tg-orn" aria-hidden="true">
      <defs><path id={id} d="M50 50 m-36 0 a36 36 0 1 1 72 0 a36 36 0 1 1 -72 0" /></defs>
      <g className="tg-spin">
        <text fontSize="8.4" letterSpacing="2.2" fill={c.ink} fontFamily="'Geist Mono','DejaVu Sans Mono',monospace"><textPath href={`#${id}`}>{text}</textPath></text>
      </g>
      <circle cx="50" cy="50" r="27" fill="none" stroke={c.ink} strokeWidth=".8" />
      <Melati x={50} y={50} s={.85} c={c} delay={.6} />
    </svg>
  );
}

/** Roncean melati yang menjuntai dari atas (Nusantara). */
export function Garland({ c, width = 390, strands = 7 }: { c: C; width?: number; strands?: number }) {
  const W = 390;
  const xs = Array.from({ length: strands }, (_, i) => 22 + (i * (W - 44)) / (strands - 1));
  const len = (i: number) => 44 + 30 * Math.sin((i / (strands - 1)) * Math.PI);
  return (
    <svg viewBox={`0 0 ${W} 150`} width={width} className="tg-orn" aria-hidden="true" style={{ width: '100%', height: 'auto' }}>
      <path d={`M0 6 Q ${W / 2} 40 ${W} 6`} fill="none" stroke={c.accent} strokeWidth="1.2" />
      {xs.map((x, i) => {
        const top = 6 + 34 * Math.sin((x / W) * Math.PI) * 0.98;
        const L = len(i);
        const n = Math.floor(L / 13);
        return (
          <g key={i} className="tg-swing" style={{ ...d(i * .35), transformOrigin: `${x}px ${top}px` }}>
            <line x1={x} y1={top} x2={x} y2={top + L} stroke={c.accent} strokeWidth=".6" opacity=".7" />
            {Array.from({ length: n }, (_, k) => (
              <ellipse key={k} cx={x} cy={top + 8 + k * 13} rx="3.6" ry="5.6" fill={c.petal} stroke={c.ink} strokeWidth=".5" />
            ))}
            <g transform={`translate(${x} ${top + L + 10})`}><Melati x={0} y={0} s={.42} c={c} delay={.2 + i * .1} /></g>
          </g>
        );
      })}
    </svg>
  );
}

/** Sudut ornamen emas: setengah gunungan + kawung (Nusantara). */
export function Corner({ c, size = 88, rotate = 0, style }: { c: C; size?: number; rotate?: number; style?: CSSProperties }) {
  return (
    <svg viewBox="0 0 100 100" width={size} className="tg-orn tg-draw" style={{ ...style, transform: `rotate(${rotate}deg)` }} aria-hidden="true">
      <g stroke={c.accent} strokeWidth="1.1">
        <path className="ln" pathLength={1} d="M2 98 V30 Q2 2 30 2 H98" />
        <path className="ln" pathLength={1} style={d(.2)} d="M10 98 V36 Q10 10 36 10 H98" />
        <path className="ln" pathLength={1} style={d(.4)} d="M2 60 C 22 58, 40 40, 42 20 C 44 40, 60 56, 80 60" />
        <ellipse className="ln" pathLength={1} style={d(.5)} cx="26" cy="26" rx="6" ry="11" transform="rotate(-45 26 26)" />
        <ellipse className="ln" pathLength={1} style={d(.6)} cx="26" cy="26" rx="11" ry="6" transform="rotate(-45 26 26)" />
      </g>
      <circle className="tg-shimmer" cx="26" cy="26" r="2" fill={c.accent} />
      <Kenanga x={56} y={70} s={.38} r={-30} c={c} delay={1.0} />
      <Melati x={74} y={36} s={.42} c={c} delay={1.2} />
    </svg>
  );
}

/** Prangko bergerigi dengan buket bunga (Arsip). */
export function Stamp({ c, label, value, width = 112 }: { c: C; label: string; value: string; width?: number }) {
  const W = 100, H = 124, r = 3.2, step = 10;
  let edge = '';
  for (let x = step / 2; x < W; x += step) edge += `M${x} 0 m-${r} 0 a${r} ${r} 0 1 0 ${2 * r} 0 M${x} ${H} m-${r} 0 a${r} ${r} 0 1 0 ${2 * r} 0 `;
  const mid = 'tg-perf' + useId().replace(/:/g, '');
  for (let y = step / 2; y < H; y += step) edge += `M0 ${y} m-${r} 0 a${r} ${r} 0 1 0 ${2 * r} 0 M${W} ${y} m-${r} 0 a${r} ${r} 0 1 0 ${2 * r} 0 `;
  return (
    <svg viewBox={`-4 -4 ${W + 8} ${H + 8}`} width={width} className="tg-orn" aria-hidden="true">
      <defs><mask id={mid}><rect x="-4" y="-4" width={W + 8} height={H + 8} fill="#fff" /><path d={edge} fill="#000" /></mask></defs>
      <rect width={W} height={H} fill="#FBFAF6" mask={`url(#${mid})`} stroke="#11111122" />
      <rect x="9" y="9" width={W - 18} height={H - 30} fill={c.accent} opacity=".12" />
      <rect x="9" y="9" width={W - 18} height={H - 30} fill="none" stroke={c.ink} strokeWidth=".8" />
      <g transform="translate(50 62)">
        <g className="tg-sway" style={{ transformOrigin: '0px 34px' }}>
          <path d="M0 34 C -2 14, -12 2, -20 -14 M0 34 C 0 10, 2 -6, 4 -24 M0 34 C 4 16, 14 4, 22 -10" fill="none" stroke={c.ink} strokeWidth="1" />
          <Leaf x={-4} y={18} r={-130} s={.5} c={c} />
          <Leaf x={3} y={12} r={-40} s={.5} c={c} />
          <Kenanga x={-20} y={-16} s={.42} r={20} c={c} delay={.5} />
          <Melati x={4} y={-26} s={.62} c={c} delay={.7} />
          <Melati x={22} y={-12} s={.5} r={20} c={c} delay={.9} />
        </g>
      </g>
      <text x="12" y={H - 9} fontSize="7.5" fontWeight="700" fill={c.ink} fontFamily="'Schibsted Grotesk','Fira Sans',sans-serif" letterSpacing=".6">{label}</text>
      <text x={W - 12} y={H - 9} fontSize="9" fontWeight="800" fill={c.accent} textAnchor="end" fontFamily="'Schibsted Grotesk','Fira Sans',sans-serif">{value}</text>
    </svg>
  );
}

/** Cap pos melingkar bergelombang yang "menghentak" setelah sampul tampil. */
export function Postmark({ c, top, bottom, size = 120 }: { c: C; top: string; bottom: string; size?: number }) {
  return (
    <svg viewBox="0 0 140 100" width={size} className="tg-orn" aria-hidden="true">
      <g className="tg-stamp" style={d(1.1)} stroke={c.ink} fill="none">
        <circle cx="45" cy="50" r="38" strokeWidth="1.6" />
        <circle cx="45" cy="50" r="30" strokeWidth=".8" />
        {[0, 1, 2, 3, 4].map((i) => <path key={i} d={`M88 ${30 + i * 10} q 6 -5 12 0 t 12 0 t 12 0 t 12 0`} strokeWidth="1.4" />)}
        <text x="45" y="47" textAnchor="middle" fontSize="11" fontWeight="800" fill={c.ink} stroke="none" fontFamily="'Schibsted Grotesk','Fira Sans',sans-serif">{top}</text>
        <text x="45" y="62" textAnchor="middle" fontSize="8" fill={c.ink} stroke="none" fontFamily="'IBM Plex Mono','DejaVu Sans Mono',monospace">{bottom}</text>
      </g>
    </svg>
  );
}

/** Tangkai padi (kemakmuran) untuk penutup. */
export function Padi({ c, width = 60, flip }: { c: C; width?: number; flip?: boolean }) {
  return (
    <svg viewBox="0 0 60 120" width={width} className="tg-orn tg-draw" style={{ transform: flip ? 'scaleX(-1)' : undefined }} aria-hidden="true">
      <g className="tg-sway" style={{ transformOrigin: '30px 118px' }}>
        <path className="ln" pathLength={1} d="M30 118 C 30 80, 34 50, 46 14" stroke={c.accent} strokeWidth="1.2" />
        {Array.from({ length: 9 }, (_, i) => {
          const t = i / 9, x = 30 + 16 * t * t, y = 100 - 86 * t;
          return <g key={i}>
            <ellipse className="tg-bloom" style={d(.4 + i * .08)} cx={x - 6} cy={y} rx="2.6" ry="5" transform={`rotate(-35 ${x - 6} ${y})`} fill={c.accent} opacity=".85" />
            <ellipse className="tg-bloom" style={d(.45 + i * .08)} cx={x + 6} cy={y - 3} rx="2.6" ry="5" transform={`rotate(35 ${x + 6} ${y - 3})`} fill={c.accent} opacity=".85" />
          </g>;
        })}
      </g>
    </svg>
  );
}

/** Mawar tampak atas: tiga lapis kelopak + pusat spiral. */
export function Rose({ x, y, s = 1, r = 0, c, delay = 0 }: { x: number; y: number; s?: number; r?: number; c: C; delay?: number }) {
  const petal = 'M0 -1 C -13 -5, -15 -20, 0 -23 C 15 -20, 13 -5, 0 -1 Z';
  return (
    <g transform={`translate(${x} ${y}) rotate(${r}) scale(${s})`}>
      <g className="tg-bloom" style={d(delay)}>
        {[0, 1, 2, 3, 4].map((i) => <path key={'a' + i} transform={`rotate(${i * 72})`} d={petal} fill={c.petal} stroke={c.ink} strokeWidth=".8" />)}
        {[0, 1, 2, 3, 4].map((i) => <path key={'b' + i} transform={`rotate(${i * 72 + 36}) scale(.72)`} d={petal} fill={c.petal} stroke={c.ink} strokeWidth="1" opacity=".95" />)}
        {[0, 1, 2, 3].map((i) => <path key={'c' + i} transform={`rotate(${i * 90 + 15}) scale(.46)`} d={petal} fill={c.petal} stroke={c.ink} strokeWidth="1.4" />)}
        <path d="M0 0 m-3 1 a3.5 3.5 0 1 1 5 2.5 a6 6 0 1 1 -8.5 -6.5 a8 8 0 0 1 10 1" fill="none" stroke={c.ink} strokeWidth=".9" strokeLinecap="round" />
      </g>
    </g>
  );
}

/** Peony: kelopak bergerigi lebih banyak, lebih lembut. */
export function Peony({ x, y, s = 1, r = 0, c, delay = 0 }: { x: number; y: number; s?: number; r?: number; c: C; delay?: number }) {
  const petal = 'M0 0 C -10 -4, -14 -16, -8 -22 C -5 -25, -2 -21, 0 -24 C 2 -21, 5 -25, 8 -22 C 14 -16, 10 -4, 0 0 Z';
  return (
    <g transform={`translate(${x} ${y}) rotate(${r}) scale(${s})`}>
      <g className="tg-bloom" style={d(delay)}>
        {Array.from({ length: 8 }, (_, i) => <path key={'a' + i} transform={`rotate(${i * 45})`} d={petal} fill={c.petal} stroke={c.ink} strokeWidth=".7" opacity=".9" />)}
        {Array.from({ length: 6 }, (_, i) => <path key={'b' + i} transform={`rotate(${i * 60 + 20}) scale(.62)`} d={petal} fill={c.petal} stroke={c.ink} strokeWidth=".9" />)}
        {Array.from({ length: 7 }, (_, i) => <circle key={'s' + i} cx={Math.cos(i) * 3.2} cy={Math.sin(i) * 3.2} r="1.3" fill={c.accent ?? '#E2C27A'} />)}
      </g>
    </g>
  );
}

/** Lengkung bunga di atas bingkai foto berbentuk kubah (Romansa). */
export function RoseArch({ c, width = 300, linesOnly }: { c: C; width?: number; linesOnly?: boolean }) {
  return (
    <svg viewBox="0 0 300 360" width={width} className="tg-orn tg-draw" aria-hidden="true" style={{ width: '100%', height: 'auto' }}>
      <path className="ln" pathLength={1} d="M18 356 V150 A132 132 0 0 1 282 150 V356" stroke={c.ink} strokeWidth="1" opacity=".55" />
      <path className="ln" pathLength={1} style={d(.2)} d="M8 300 C 2 210, 14 120, 64 62 C 100 22, 150 14, 196 30" stroke={c.ink} strokeWidth="1.3" />
      <path className="ln" pathLength={1} style={d(.35)} d="M292 210 C 300 270, 290 320, 262 356" stroke={c.ink} strokeWidth="1.3" />
      <g className="tg-sway" style={{ transformOrigin: '40px 120px' }}>
        <Leaf x={30} y={210} r={-100} s={.8} c={c} delay={.5} />
        <Leaf x={22} y={150} r={-60} s={.7} c={c} delay={.6} />
        <Leaf x={70} y={70} r={-160} s={.75} c={c} delay={.7} />
        <Leaf x={120} y={34} r={-10} s={.7} c={c} delay={.75} />
        <Leaf x={170} y={26} r={10} s={.6} c={c} delay={.8} />
        {!linesOnly && <><Peony x={54} y={96} s={1.05} r={10} c={c} delay={.9} />
        <Rose x={28} y={176} s={1.15} r={-20} c={c} delay={1.0} />
        <Rose x={100} y={44} s={.8} r={30} c={c} delay={1.1} /></>}
        <Melati x={150} y={24} s={.55} c={{ ...c, petal: '#FFFFFF' }} delay={1.2} />
        <Melati x={12} y={240} s={.5} c={{ ...c, petal: '#FFFFFF' }} delay={1.25} />
      </g>
      <g className="tg-sway" style={{ transformOrigin: '280px 300px', ['--d' as string]: '-2s' }}>
        <Leaf x={290} y={250} r={110} s={.7} c={c} delay={.8} />
        <Leaf x={276} y={320} r={150} s={.7} c={c} delay={.85} />
        {!linesOnly && <><Rose x={282} y={290} s={1.0} r={40} c={c} delay={1.15} />
        <Peony x={262} y={340} s={.7} c={c} delay={1.3} /></>}
      </g>
    </svg>
  );
}

/** Rangkaian kecil mawar untuk pembatas & penutup. */
export function RoseSpray({ c, width = 140 }: { c: C; width?: number }) {
  return (
    <svg viewBox="0 0 140 56" width={width} className="tg-orn tg-draw" aria-hidden="true">
      <path className="ln" pathLength={1} d="M6 40 C 40 30, 100 30, 134 40" stroke={c.ink} strokeWidth=".9" />
      <Leaf x={40} y={34} r={-160} s={.5} c={c} delay={.3} />
      <Leaf x={100} y={34} r={-20} s={.5} c={c} delay={.35} />
      <Leaf x={58} y={30} r={-120} s={.42} c={c} delay={.4} />
      <Leaf x={82} y={30} r={-60} s={.42} c={c} delay={.45} />
      <Rose x={70} y={28} s={.78} c={c} delay={.6} />
      <Peony x={46} y={38} s={.45} c={c} delay={.75} />
      <Peony x={94} y={38} s={.45} c={c} delay={.8} />
    </svg>
  );
}

/** Segel lilin dengan inisial. */
export function WaxSeal({ text, c, size = 84 }: { text: string; c: C; size?: number }) {
  const pts = Array.from({ length: 18 }, (_, i) => { const a = (i / 18) * Math.PI * 2, rr = i % 2 ? 40 : 44; return `${50 + Math.cos(a) * rr},${50 + Math.sin(a) * rr}`; }).join(' ');
  return (
    <svg viewBox="0 0 100 100" width={size} className="tg-orn" aria-hidden="true">
      <polygon points={pts} fill={c.ink} />
      <circle cx="50" cy="50" r="33" fill="none" stroke="#ffffff55" strokeWidth="1.2" />
      <circle cx="50" cy="50" r="28" fill="none" stroke="#00000033" strokeWidth="1" />
      <text x="50" y="58" textAnchor="middle" fontSize="24" fill="#FFF3EE" fontStyle="italic" fontFamily="'Cormorant Garamond','Crimson Text',serif">{text}</text>
      <ellipse cx="38" cy="30" rx="10" ry="4" fill="#ffffff2a" transform="rotate(-30 38 30)" />
    </svg>
  );
}

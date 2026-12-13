import { useRef, useState } from 'react';
import { tanggal } from '@lirasa/schema';
import { MusicButton, Photo, PreviewBar, guestName, reducedMotion, useMusic, useOpen, useReveal, type ThemeProps } from '../shared';
import { KlasikBody, ORN, cx, hasPhoto, useAssets, type Deco } from '../klasik';
import { Cinta } from '../klasikOrn';
import s from './Botanikal.module.css';

// Layout "Botanikal": krem & hijau sage, bunga cat air di sudut, kelopak berjatuhan.
const Bunga = ({ k, w }: { k: string; w?: number }) => <img className={cx(s.orn, s[k])} src={`${ORN}bunga-sudut`} alt="" aria-hidden="true" style={w ? { width: w } : undefined} />;
const Untaian = ({ className }: { className?: string }) => <img className={cx(s.garland, className)} src={`${ORN}untaian-bunga`} alt="" aria-hidden="true" />;
const PETALS = Array.from({ length: 9 }, (_, i) => ({ left: `${(i * 37 + 7) % 100}%`, delay: `${(i * 0.9) % 6}s`, dur: `${7 + (i % 4)}s`, scale: 0.7 + (i % 3) * 0.25 }));

export default function Botanikal({ data, scrollRoot, editor }: ThemeProps) {
  const img = useAssets(data.assets);
  const c = data.content;
  const { groom, bride } = c.couple;
  const ev0 = c.events[0];
  const music = useMusic(c.music?.URL);
  const { opened, open, bodyRef } = useOpen(scrollRoot, music.start);
  const [opening, setOpening] = useState(false);
  const root = useRef<HTMLElement>(null);
  useReveal(root, scrollRoot, [opened]);
  const go = () => { if (opening) return; setOpening(true); setTimeout(open, reducedMotion() || editor ? 0 : 1100); };

  // Foto sampul: bingkai lengkung dengan bunga di sudut, tepat sebelum salam.
  const hero = (editor || hasPhoto(c.cover)) ? (
    <div className={cx(s.coverPhoto, 'tg-reveal')}>
      <Photo p={c.cover} cloud={data.cloud} label="Foto sampul" sizes="(min-width: 600px) 520px, 90vw" className={s.coverPhotoPh} eager />
      <Bunga k="cp1" /><Bunga k="cp2" />
    </div>
  ) : null;

  const deco: Deco = {
    hero,
    title: ({ eyebrow, title, id }) => <div className={cx(s.title, 'tg-reveal')}>{eyebrow && <p className={s.eyebrow}>{eyebrow}</p>}<h2 id={id}>{title}</h2></div>,
    panel: <><Bunga k="po1" /><Bunga k="po2" /></>,
    salamTop: null,
    divider: <Untaian className={s.salamGarland} />,
    storyDot: <i />,
    closingTop: <><Untaian /><Cinta v="daun" width={140} /></>,
    swatches: ['var(--sage)', 'var(--line)', '#fff'],
  };

  return (
    <article ref={root} className={cx(s.root, opened && s.opened)} style={{ '--img-bunga': img('bunga-sudut'), ...(data.vars ?? {}) } as React.CSSProperties} lang="id">
      <PreviewBar data={data} />
      <header className={cx(s.cover, opening && s.opening)} aria-label="Sampul undangan">
        <Bunga k="c1" /><Bunga k="c2" /><Bunga k="c3" /><Bunga k="c4" />
        {!editor && PETALS.map((p, i) => <span key={i} className={s.petal} style={{ left: p.left, animationDelay: p.delay, animationDuration: p.dur, scale: String(p.scale) }} aria-hidden="true" />)}
        <div className={s.inner}>
          <Untaian className={cx(s.coverGarland, 'tg-fadein')} />
          <p className={s.eyebrow}>The Wedding of</p>
          <h1 className={s.coverNames}>{groom.short} <span>&amp;</span> {bride.short}</h1>
          <p className={s.coverDate}>{ev0 ? tanggal(ev0.start, ev0.tz) : ''}</p>
          <Cinta v="daun" />
          <div className={s.guest}><small>Kepada Yth.</small><b>{guestName(data)}</b><em>Mohon maaf bila ada kesalahan penulisan nama/gelar</em></div>
          <button type="button" className={s.btn} onClick={go}>
            <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true"><rect x="3" y="5" width="18" height="14" rx="2" /><path d="m3 7 9 6 9-6" /></svg>
            Buka Undangan
          </button>
        </div>
      </header>
      <KlasikBody data={data} s={s} d={deco} editor={editor} bodyRef={bodyRef} />
      <MusicButton m={music} />
    </article>
  );
}

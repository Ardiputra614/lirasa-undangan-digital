import { useRef, useState } from 'react';
import { partsIn } from '@lirasa/schema';
import { MusicButton, Photo, PreviewBar, guestName, reducedMotion, useMusic, useOpen, useReveal, type ThemeProps } from '../shared';
import { KlasikBody, ORN, cx, hasPhoto, useAssets, type Deco } from '../klasik';
import { Cinta, Gunungan, KawungDot } from '../klasikOrn';
import s from './Pawiwahan.module.css';

// Layout "Pawiwahan": biru tua & emas, motif kawung, gunungan membuka panggung.
const Corners = () => <>{(['tl', 'tr', 'bl', 'br'] as const).map((k) => <img key={k} className={cx(s.gc, s[k])} src={`${ORN}sudut-emas`} alt="" aria-hidden="true" loading="lazy" />)}</>;
const Divider = () => <div className={s.divider} aria-hidden="true"><span /><img src={`${ORN}teratai-emas`} alt="" loading="lazy" /><span /></div>;

export default function Pawiwahan({ data, scrollRoot, editor }: ThemeProps) {
  useAssets(data.assets);
  const c = data.content;
  const { groom, bride } = c.couple;
  const ev0 = c.events[0];
  const music = useMusic(c.music?.URL);
  const { opened, open, bodyRef } = useOpen(scrollRoot, music.start);
  const [opening, setOpening] = useState(false);
  const root = useRef<HTMLElement>(null);
  useReveal(root, scrollRoot, [opened]);

  const go = () => {
    if (opening) return;
    setOpening(true);
    setTimeout(open, reducedMotion() || editor ? 0 : 1250);
  };
  const p = ev0 ? partsIn(ev0.start, ev0.tz) : null;
  const dd = p ? `${String(p.d).padStart(2, '0')} · ${String(p.m + 1).padStart(2, '0')} · ${p.y}` : '';

  // Foto sampul: bingkai gapura emas dengan sudut ukir, tepat sebelum salam.
  const hero = (editor || hasPhoto(c.cover)) ? (
    <div className={cx(s.coverPhoto, 'tg-reveal')}>
      <div className={s.coverFrame}>
        <Photo p={c.cover} cloud={data.cloud} label="Foto sampul" sizes="(min-width: 600px) 480px, 86vw" className={s.coverPhotoPh} eager />
      </div>
      <Divider />
    </div>
  ) : null;

  const deco: Deco = {
    hero,
    title: ({ title, id }) => <div className={cx(s.title, 'tg-reveal')}><h2 id={id}>{title}</h2><Divider /></div>,
    panel: <Corners />,
    salamTop: <img className={s.damask} src={`${ORN}damask-emas`} alt="" aria-hidden="true" loading="lazy" />,
    divider: <Divider />,
    storyDot: <KawungDot />,
    closingTop: <><Gunungan width={128} className={s.closeGun} /><Cinta v="ukir" width={140} /></>,
    closingNames: (n) => <div className={s.nameplate}><img src={`${ORN}bingkai-nama-emas`} alt="" aria-hidden="true" loading="lazy" /><p>{n}</p></div>,
    swatches: ['var(--navy)', 'var(--gold)', 'var(--cream)'],
    labels: { couple: ['', 'Mempelai'], gallery: ['', 'Galeri'], rsvp: ['', 'Konfirmasi Kehadiran'], info: ['', 'Info Tamu'] },
  };

  return (
    <article ref={root} className={cx(s.root, opened && s.opened)} style={(data.vars ?? {}) as React.CSSProperties} lang="id">
      <PreviewBar data={data} />
      <header className={cx(s.cover, opening && s.opening)} aria-label="Sampul undangan">
        <div className={cx(s.half, s.l)} aria-hidden="true" />
        <div className={cx(s.half, s.r)} aria-hidden="true" />
        <Gunungan width={140} className={cx(s.side, s.sideL)} />
        <Gunungan width={140} className={cx(s.side, s.sideR)} />
        <div className={s.card}>
          <img className={cx(s.gc, s.bl)} src={`${ORN}sudut-emas`} alt="" aria-hidden="true" />
          <img className={cx(s.gc, s.br)} src={`${ORN}sudut-emas`} alt="" aria-hidden="true" />
          <Gunungan width={86} className={cx(s.gun, 'tg-fadein')} />
          <p className={s.kicker}>Pawiwahan</p>
          <h1 className={s.coverNames}>{groom.short}<span>&amp;</span>{bride.short}</h1>
          <p className={s.coverDate}>{dd}</p>
          <Cinta v="ukir" width={80} />
          <div className={s.guest}><small>Kepada Yth.</small><b>{guestName(data)}</b></div>
          <button type="button" className={s.btn} onClick={go}>Buka Undangan</button>
        </div>
      </header>
      <KlasikBody data={data} s={s} d={deco} editor={editor} bodyRef={bodyRef} />
      <MusicButton m={music} />
    </article>
  );
}

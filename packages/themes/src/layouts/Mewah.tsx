import { useRef, useState } from 'react';
import { partsIn } from '@lirasa/schema';
import { MusicButton, Photo, PreviewBar, guestName, reducedMotion, useMusic, useOpen, useReveal, type ThemeProps } from '../shared';
import { KlasikBody, ORN, cx, hasPhoto, useAssets, type Deco } from '../klasik';
import { Cinta } from '../klasikOrn';
import s from './Mewah.module.css';

// Layout "Mewah": marmer, hitam & emas, tipografi Bodoni, tirai marmer terbelah.
const BULAN = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'];
const HARI = ['Minggu', 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu'];
const Emas = ({ f, className }: { f: 'mawar' | 'dogwood' | 'kembang-sepatu'; className?: string }) => <img className={className} src={`${ORN}emas-${f}`} alt="" aria-hidden="true" loading="lazy" />;

export default function Mewah({ data, scrollRoot, editor }: ThemeProps) {
  const img = useAssets(data.assets);
  const c = data.content;
  const { groom, bride } = c.couple;
  const ev0 = c.events[0];
  const music = useMusic(c.music?.URL);
  const { opened, open, bodyRef } = useOpen(scrollRoot, music.start);
  const [opening, setOpening] = useState(false);
  const root = useRef<HTMLElement>(null);
  useReveal(root, scrollRoot, [opened]);
  const go = () => { if (opening) return; setOpening(true); setTimeout(open, reducedMotion() || editor ? 0 : 1250); };
  const p = ev0 ? partsIn(ev0.start, ev0.tz) : null;
  const p2 = (n: number) => String(n).padStart(2, '0');
  const ini = `${groom.short[0] ?? ''}&${bride.short[0] ?? ''}`;
  const toEvents = () => {
    const el = root.current?.querySelector<HTMLElement>('#kl-events');
    el?.scrollIntoView({ behavior: reducedMotion() ? 'auto' : 'smooth', block: 'start' });
  };

  const hero = (
    <>
      <section className={s.hero}>
        <div className={cx(s.box, s.frame)}>
          <Emas f="dogwood" className={s.flor} />
          <p className={s.kicker}>The Wedding of{c.city ? <><br />{c.city}</> : null}</p>
          <h1 className={s.heroNames}>{groom.short}<br /><span>&amp;</span> {bride.short}</h1>
          {p && <div className={s.bigdate}><b>{p.d}</b><div><span>{BULAN[p.m]}</span><span>{p.y} · {HARI[p.wd]}</span></div></div>}
          <p className={s.heroText}>Dengan penuh rasa syukur, kami mengundang Anda untuk merayakan hari bahagia kami.</p>
          <button type="button" className={cx(s.btn, s.block)} onClick={toEvents}>Lihat Acara ↓</button>
        </div>
      </section>
      {(editor || hasPhoto(c.cover)) && <div className={s.wrap}><div className={cx(s.photoMain, 'tg-reveal')}><Photo p={c.cover} cloud={data.cloud} label="Foto prewedding" sizes="100vw" className={s.photoMainPh} /></div></div>}
    </>
  );

  const deco: Deco = {
    title: ({ n, eyebrow, title, id }) => <div className={cx(s.label, 'tg-reveal')}><p id={id}>{p2(n)} — {eyebrow || title}</p><span /></div>,
    salam: '', salamEnd: '',
    galleryArt: <Emas f="mawar" />,
    closingTop: <><Emas f="mawar" className={s.closeFlor} /><Cinta v="cincin" width={140} /></>,
    closingNames: (n) => <><p className={s.closingNames}>{n}</p>{p && <p className={s.closingDate}>{p2(p.d)} · {p2(p.m + 1)} · {p.y}</p>}</>,
    swatches: ['#0E0E0E', 'var(--ivory)', 'var(--gold-m)'],
    labels: { couple: ['Mempelai', ''], story: ['Kisah Kami', ''], events: ['Acara', ''], gallery: ['Galeri', ''], info: ['Info Tamu', ''], rsvp: ['RSVP', ''], gift: ['Tanda Kasih', ''] },
    hero,
  };

  return (
    <article ref={root} className={cx(s.root, opened && s.opened)} style={{ '--marble': img('marmer'), '--img-sepatu': img('emas-kembang-sepatu'), '--img-mawar': img('emas-mawar'), ...(data.vars ?? {}) } as React.CSSProperties} lang="id">
      <PreviewBar data={data} />
      <header className={cx(s.cover, opening && s.opening)} aria-label="Sampul undangan">
        <div className={cx(s.half, s.l)} aria-hidden="true" />
        <div className={cx(s.half, s.r)} aria-hidden="true" />
        <div className={cx(s.inner, s.frame)}>
          <div className={s.mono} aria-hidden="true">{ini}</div>
          <p className={s.kicker}>The Wedding of</p>
          <h1 className={s.coverNames}>{groom.short} <span>&amp;</span> {bride.short}</h1>
          <p className={s.coverDate}>{p ? `${p2(p.d)} · ${p2(p.m + 1)} · ${p.y}` : ''}</p>
          <Cinta v="cincin" />
          <div className={s.guestbox}><small>Kepada Yth.</small><b>{guestName(data)}</b></div>
          <button type="button" className={s.btn} onClick={go}>Buka Undangan →</button>
        </div>
      </header>
      <KlasikBody data={data} s={s} d={deco} editor={editor} bodyRef={bodyRef} />
      <MusicButton m={music} />
    </article>
  );
}

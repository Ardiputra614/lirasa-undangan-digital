import { useEffect, useState } from 'react';
// Kerangka isi bersama untuk koleksi "Klasik" (Botanikal, Mewah, Pawiwahan).
// Tiap layout memberi CSS module sendiri + dekorasi (judul, sudut panel, divider);
// urutan & logika bagian sama: salam → mempelai → kisah → acara → galeri → info → RSVP → tanda kasih → penutup.
import type { ReactNode } from 'react';
import { httpsLink, jam, tanggal, tanggalPanjang, groupDigits, waktuLalu, type PageData } from '@lirasa/schema';
import { Photo, openMap, saveCalendar, useCopy, useCountdown, useRSVP, type RSVPStatus } from './shared';

/** Ornamen Klasik di Cloudinary (f_auto: AVIF/WebP sesuai browser, q_auto: kompresi otomatis). Server bisa menggantinya lewat ORNAMENT_BASE. */
export const DEFAULT_ASSETS = 'https://res.cloudinary.com/mom5p8lb/image/upload/c_limit,w_1000/f_auto/q_auto/tandang/klasik/';
export let ORN = DEFAULT_ASSETS;
/** Panggil di awal render layout: base URL dari server (PageData.assets). */
export function useAssets(base?: string | null) {
  ORN = base || DEFAULT_ASSETS;
  return (name: string) => `url("${ORN}${name}")`;
}
export const cx = (...c: (string | false | undefined | null)[]) => c.filter(Boolean).join(' ');
type S = Record<string, string>;

export type Deco = {
  /** Judul bagian. n = nomor urut bagian (dipakai Mewah: "01 — MEMPELAI"). */
  title: (p: { n: number; eyebrow: string; title: string; id: string }) => ReactNode;
  /** Hiasan di dalam panel (sudut emas / bunga). */
  panel?: ReactNode;
  /** Hiasan di atas salam (damask, untaian bunga). */
  salamTop?: ReactNode;
  /** Divider di bawah ayat. */
  divider?: ReactNode;
  /** Titik timeline kisah. */
  storyDot?: ReactNode;
  /** Ubin ornamen di galeri (Mewah). */
  galleryArt?: ReactNode;
  /** Hiasan & bingkai nama penutup. */
  closingTop?: ReactNode;
  closingNames?: (names: string) => ReactNode;
  /** Warna contoh dress code (nilai CSS). */
  swatches?: string[];
  salam?: string;
  salamEnd?: string;
  labels?: Partial<Record<'couple' | 'story' | 'events' | 'gallery' | 'info' | 'rsvp' | 'gift', [string, string]>>;
  /** Bagian sebelum salam (hero Mewah). */
  hero?: ReactNode;
};

const L: Required<Deco>['labels'] = {
  couple: ['The Bride & Groom', 'Mempelai'],
  story: ['Our Story', 'Kisah Kami'],
  events: ['Save the Date', 'Rangkaian Acara'],
  gallery: ['Moments', 'Galeri Kami'],
  info: ['Info Tamu', 'Informasi Tamu'],
  rsvp: ['RSVP', 'Konfirmasi & Doa'],
  gift: ['Wedding Gift', 'Tanda Kasih'],
};

export function KlasikBody({ data, s, d, editor, bodyRef }: { data: PageData; s: S; d: Deco; editor?: boolean; bodyRef: React.RefObject<HTMLDivElement | null> }) {
  const c = data.content;
  const { groom, bride } = c.couple;
  const ev0 = c.events[0];
  const cd = useCountdown(ev0?.start);
  const r = useRSVP(data, editor);
  // Ucapan 5 per halaman; kembali ke halaman pertama saat ada ucapan baru.
  const [hal, setHal] = useState(0);
  useEffect(() => setHal(0), [r.wishes.length]);
  const jumlahHal = Math.ceil(r.wishes.length / 5);
  const { copied, copy } = useCopy();
  const lab = { ...L, ...d.labels };
  const title = `Pernikahan ${groom.short} & ${bride.short}`;
  let n = 0;
  const T = (k: keyof typeof L, id: string) => { n++; return d.title({ n, eyebrow: lab[k][0], title: lab[k][1], id }); };
  const story = c.story ?? [];
  const finished = ev0 && new Date(ev0.start).getTime() < Date.now();
  // Salam: isian pengguna menang; tidak diisi = bawaan template.
  const salam = (c.salam ?? d.salam ?? "Assalamu'alaikum Warahmatullahi Wabarakatuh").trim();
  const salamEnd = (c.salam_penutup ?? d.salamEnd ?? "Wassalamu'alaikum Warahmatullahi Wabarakatuh").trim();
  // Kotak penanda foto hanya tampil di editor; di undangan, foto yang belum diunggah disembunyikan.
  const gallery = editor ? c.gallery : c.gallery.filter(hasPhoto);

  return (
    <div className={s.body} ref={bodyRef}>
      {d.hero}

      <section className={cx(s.sec, s.secSalam)}>
        <div className={cx(s.wrap, s.salam, 'tg-reveal')}>
          {d.salamTop}
          {salam && <p className={s.salamHi}>{salam}</p>}
          {c.quote?.Text?.trim() && <><blockquote className={s.ayat}>“{c.quote.Text}”</blockquote><cite className={s.cite}>{c.quote.Source}</cite></>}
          {d.divider}
          <p className={s.intro}>{c.intro}</p>
        </div>
      </section>

      <section className={cx(s.sec, s.secCouple)} aria-labelledby="kl-couple">
        <div className={s.wrap}>
          {T('couple', 'kl-couple')}
          <div className={s.couple}>
            {[groom, bride].map((p, i) => (
              <div key={i} style={{ display: 'contents' }}>
                {i === 1 && <div className={s.amp} aria-hidden="true">&amp;</div>}
                <article className={cx(s.panel, s.person, 'tg-reveal')}>
                  {d.panel}
                  {(editor || hasPhoto(p.photo)) && <Photo p={p.photo} cloud={data.cloud} label={i ? 'Foto mempelai wanita' : 'Foto mempelai pria'} className={s.photo} sizes="200px" />}
                  <h3 className={s.short}>{p.short}</h3>
                  <p className={s.full}>{p.name}</p>
                  <p className={s.par}>{p.parents}</p>
                </article>
              </div>
            ))}
          </div>
        </div>
      </section>

      {story.length > 0 && (
        <section className={cx(s.sec, s.secStory)} aria-labelledby="kl-story">
          <div className={s.wrap}>
            {T('story', 'kl-story')}
            <ol className={s.story}>
              {story.map((st, i) => (
                <li key={i} className="tg-reveal">
                  {d.storyDot && <span className={s.dot} aria-hidden="true">{d.storyDot}</span>}
                  <p className={s.when}>{st.Year}</p><h3>{st.Title}</h3><p>{st.Text}</p>
                </li>
              ))}
            </ol>
          </div>
        </section>
      )}

      <section className={cx(s.sec, s.secEvents)} aria-labelledby="kl-events">
        <div className={s.wrap}>
          {T('events', 'kl-events')}
          <div className={s.evGrid}>
            {c.events.map((e) => (
              <article className={cx(s.ev, 'tg-reveal')} key={e.id}>
                {d.panel}
                <h3>{e.name}</h3>
                <p className={s.day}>{tanggal(e.start, e.tz)}</p>
                <p className={s.time}>Pukul {jam(e.start, e.tz)}{e.end ? ` – ${jam(e.end, e.tz)}` : ' – selesai'} {e.tz}</p>
                <p className={s.place}>{e.venue}</p>
                <p className={s.addr}>{e.address}</p>
                <div className={s.acts}>
                  {httpsLink(e.maps_url) && <button type="button" className={s.btn} onClick={() => openMap(e)}>Lihat Lokasi</button>}
                  <button type="button" className={cx(s.btn, s.ghost)} onClick={() => saveCalendar(`${e.name} · ${title}`, e)}>Simpan Tanggal</button>
                </div>
              </article>
            ))}
          </div>
          {ev0 && (finished
            ? <p className={s.cdDone}>Alhamdulillah, acara telah berlangsung. Terima kasih atas doa restunya.</p>
            : <div className={s.cdRow}>
                <div className={s.cd} role="timer" aria-label="Hitung mundur ke hari bahagia">
                  {([['Hari', cd.d], ['Jam', cd.h], ['Menit', cd.m], ['Detik', cd.s]] as const).map(([l, v]) => <div key={l}><b>{v}</b><span>{l}</span></div>)}
                </div>
                <button type="button" className={s.ics} onClick={() => saveCalendar(title, ev0)}>Tambahkan ke kalender (.ics)</button>
              </div>)}
        </div>
      </section>

      {gallery.length > 0 && (
        <section className={cx(s.sec, s.secGallery)} aria-labelledby="kl-gal">
          <div className={s.wrap}>
            {T('gallery', 'kl-gal')}
            {c.gallery_note && <p className={s.note}>{c.gallery_note}</p>}
            <div className={s.gallery}>
              {gallery.map((p, i) => <Photo key={i} p={p} cloud={data.cloud} label={`Galeri ${i + 1}`} className={s.gph} sizes="50vw" />)}
              {d.galleryArt && gallery.length % 2 === 1 && <div className={s.art} aria-hidden="true">{d.galleryArt}</div>}
            </div>
            {c.gallery_credit && <p className={s.credit}>{c.gallery_credit}</p>}
          </div>
        </section>
      )}

      {c.dress_code && (
        <section className={cx(s.sec, s.secInfo)} aria-labelledby="kl-info">
          <div className={s.wrap}>
            {T('info', 'kl-info')}
            <div className={s.info}>
              <details className={cx(s.panel, s.acc)} open>
                <summary>Dress Code</summary>
                <div className={s.accBody}>
                  <p>{c.dress_code}</p>
                  {d.swatches && <div className={s.swatches} aria-hidden="true">{d.swatches.map((v) => <span key={v} style={{ background: v }} />)}</div>}
                </div>
              </details>
              {c.events.some((e) => httpsLink(e.maps_url)) && (
                <details className={cx(s.panel, s.acc)}>
                  <summary>Lokasi &amp; Arah</summary>
                  <div className={s.accBody}><ul>{c.events.map((e) => <li key={e.id}><b>{e.name}:</b> {e.venue}, {e.address}</li>)}</ul></div>
                </details>
              )}
            </div>
          </div>
        </section>
      )}

      <section className={cx(s.sec, s.secRsvp)} aria-labelledby="kl-rsvp">
        <div className={s.wrap}>
          {T('rsvp', 'kl-rsvp')}
          <div className={s.rsvp}>
            <form className={cx(s.panel, s.form, 'tg-reveal')} onSubmit={r.submit} noValidate>
              {r.needsName
                ? <label className={s.lbl}>Nama<input autoComplete="name" value={r.name} onChange={(e) => r.setName(e.target.value)} placeholder="Nama Anda" /></label>
                : <div className={s.lbl}>Nama<input value={data.guest!.name} readOnly aria-readonly="true" /></div>}
              <fieldset className={s.fs}>
                <legend className={s.lbl}>Kehadiran</legend>
                <div className={s.choices}>
                  {([['hadir', 'Insya Allah hadir'], ['tidak', 'Berhalangan'], ['ragu', 'Masih ragu']] as [RSVPStatus, string][]).map(([k, l]) => (
                    <label key={k} className={cx(s.choice, r.status === k && s.on)}>
                      <input type="radio" name="hadir" checked={r.status === k} onChange={() => r.setStatus(k)} />{l}
                    </label>
                  ))}
                </div>
              </fieldset>
              {r.status !== 'tidak' && (
                <label className={s.lbl}>Jumlah tamu
                  <select value={r.pax} onChange={(e) => r.setPax(Number(e.target.value))}>
                    {Array.from({ length: r.quota }, (_, i) => i + 1).map((v) => <option key={v} value={v}>{v} orang</option>)}
                  </select>
                </label>
              )}
              <label className={s.lbl}>Ucapan &amp; doa<textarea rows={4} maxLength={500} placeholder="Tulis ucapan untuk kedua mempelai" value={r.message} onChange={(e) => r.setMessage(e.target.value)} /></label>
              {c.rsvp_deadline && <p className={s.deadline}>Mohon konfirmasi paling lambat {tanggalPanjang(c.rsvp_deadline)}.</p>}
              <button type="submit" className={cx(s.btn, s.block)} disabled={r.busy}>{r.busy ? 'Mengirim…' : 'Kirim Konfirmasi'}</button>
              {r.error && <p className="tg-err" role="alert">{r.error}</p>}
              {r.done && <p className={s.done} role="status">Terima kasih, konfirmasi dan doa Anda sudah kami terima.</p>}
            </form>
            <div className={cx(s.panel, s.wishbox, 'tg-reveal')}>
              <h3 className={s.wishTitle}>Ucapan &amp; Doa</h3>
              {r.wishes.length === 0
                ? <p className={s.par}>Belum ada ucapan. Jadilah yang pertama mendoakan kedua mempelai.</p>
                : <ul className={s.wishes}>{r.wishes.slice(hal * 5, hal * 5 + 5).map((w, i) => <li key={hal * 5 + i}><p className={s.wishName}>{w.name} <small>· {waktuLalu(w.at)}</small></p><p className={s.wishText}>{w.message}</p></li>)}</ul>}
              {jumlahHal > 1 && <nav className="tg-hal" aria-label="Halaman ucapan">
                <button type="button" disabled={hal === 0} onClick={() => setHal(hal - 1)}>‹ Sebelumnya</button>
                <span aria-live="polite">{hal + 1} / {jumlahHal}</span>
                <button type="button" disabled={hal >= jumlahHal - 1} onClick={() => setHal(hal + 1)}>Berikutnya ›</button>
              </nav>}
            </div>
          </div>
        </div>
      </section>

      {c.gifts.length > 0 && (
        <section className={cx(s.sec, s.secGift)} aria-labelledby="kl-gift">
          <div className={s.wrap}>
            {T('gift', 'kl-gift')}
            <p className={s.giftIntro}>Doa restu dan kehadiran Bapak/Ibu/Saudara/i sudah menjadi hadiah yang sangat berarti bagi kami. Jika berkenan memberi tanda kasih, kami menyediakan amplop digital berikut.</p>
            <div className={s.accts}>
              {c.gifts.map((g) => (
                <div className={cx(s.panel, s.acct, 'tg-reveal')} key={g.provider + g.number}>
                  <div>
                    <p className={s.bank}>{g.provider} · a.n. {g.holder}</p>
                    <p className={s.num}>{groupDigits(g.number) || g.number}</p>
                  </div>
                  <button type="button" className={cx(s.btn, s.ghost, s.small)} onClick={() => copy(g.number)} aria-live="polite">{copied === g.number ? 'Tersalin ✓' : 'Salin'}</button>
                </div>
              ))}
            </div>
            <p className={s.safe}>Demi keamanan, kami tidak pernah meminta transfer atau mengganti nomor rekening lewat chat.</p>
          </div>
        </section>
      )}

      <section className={s.closing}>
        <div className={cx(s.closingBox, 'tg-reveal')}>
          {d.closingTop}
          <p className={s.par}>Merupakan suatu kehormatan dan kebahagiaan bagi kami apabila Bapak/Ibu/Saudara/i berkenan hadir dan memberikan doa restu. Mohon maaf bila ada kekurangan dalam undangan ini.</p>
          {salamEnd && <p className={s.salamHi}>{salamEnd}</p>}
          {d.closingNames ? d.closingNames(`${groom.short} & ${bride.short}`) : <p className={s.closingNames}>{groom.short} &amp; {bride.short}</p>}
        </div>
        {data.branding && <p className={s.foot}><a href="/?ref=footer">Dibuat dengan Lirasa</a></p>}
      </section>
    </div>
  );
}

/** Foto sudah diunggah (punya public_id atau url). */
export const hasPhoto = (p?: { public_id?: string; url?: string }) => !!(p?.public_id || p?.url);

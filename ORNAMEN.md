# Ornamen foto bunga (3D asli)

Selain ornamen SVG gambar tangan, setiap tema bisa memakai **foto bunga asli** yang latarnya sudah dihapus. Foto itu tampil dengan efek kedalaman 3D: bayangan berlapis, melayang pelan, dan parallax yang mengikuti jari atau kemiringan HP. Bila gambar gagal dimuat, layout otomatis kembali memakai ornamen SVG.

## Sumber & lisensi
Semua foto berlisensi **CC0** dari WordPress Photo Directory: boleh dipakai komersial dan diedit tanpa atribusi. Kredit tetap dicantumkan di bawah.

| Nama | Foto asli | Fotografer |
| --- | --- | --- |
| mawar-pink | https://wordpress.org/photos/photo/1526af2781/ | Winstina |
| mawar-putih | https://wordpress.org/photos/photo/4406af3b5d/ | lelizondo30 |
| mawar-magenta | https://wordpress.org/photos/photo/6676ae079e/ | Anushila Basnet |
| kamboja | https://wordpress.org/photos/photo/7576ad49fc/ | Mohammed Kateregga |
| peony | https://wordpress.org/photos/photo/130629175a/ | david111780 |
| melati | https://wordpress.org/photos/photo/5376a26604/ | Jackson Monichan |

## Pengeditan (Cloudinary)
- Diunggah ke folder `tandang/ornamen/src`, dikecilkan saat upload (`c_limit,w_1600`). Sumber & lisensi disimpan di *context* aset.
- Transformasi pengiriman:
  `e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good`
  Artinya: latar dihapus AI → dipotong rapat ke bunga → lebar 640 px → WebP transparan. Ukuran akhir 16–59 KB per gambar.
- Versi ini sudah dibuat lebih dulu (eager), jadi tamu pertama tidak perlu menunggu proses hapus latar.

Lihat langsung hasilnya:
- https://res.cloudinary.com/mom5p8lb/image/upload/e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good/tandang/ornamen/src/mawar-pink
- https://res.cloudinary.com/mom5p8lb/image/upload/e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good/tandang/ornamen/src/mawar-putih
- https://res.cloudinary.com/mom5p8lb/image/upload/e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good/tandang/ornamen/src/mawar-magenta
- https://res.cloudinary.com/mom5p8lb/image/upload/e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good/tandang/ornamen/src/kamboja
- https://res.cloudinary.com/mom5p8lb/image/upload/e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good/tandang/ornamen/src/peony
- https://res.cloudinary.com/mom5p8lb/image/upload/e_background_removal/e_trim/c_scale,w_640/f_webp/q_auto:good/tandang/ornamen/src/melati

## Slot ornamen per tema
| Slot | Posisi |
| --- | --- |
| `cover_main` | Bunga utama di sampul (menempel di foto/lengkung/prangko) |
| `cover_accent` | Bunga aksen di sisi berlawanan |
| `divider` | Bunga kecil pembatas bagian |
| `closing` | Bunga pengapit nama di penutup |

Diatur di **Admin → Tema → Edit → Ornamen foto 3D**. Pilih dari koleksi, tempel URL Cloudinary lain, atau kosongkan untuk memakai SVG. Server hanya menerima URL `https://res.cloudinary.com/...`.

## Menambah bunga baru
1. Cari foto CC0 (WordPress Photo Directory, Pexels, Unsplash). Pilih yang latarnya polos agar potongannya bersih.
2. Unggah ke Cloudinary di folder `tandang/ornamen/src`.
3. Buka URL dengan transformasi di atas sekali agar diproses, lalu tempel URL-nya di Admin → Tema.

> Catatan biaya: hapus latar memakai kredit Cloudinary per gambar turunan unik. Dengan satu transformasi tetap seperti di atas, setiap bunga hanya diproses sekali.

## Daftar lisensi SEMUA gambar tema (audit)

Semua gambar ada di Cloudinary `mom5p8lb`. Lisensi juga tersimpan di *context* tiap aset.

| Gambar | Dipakai di | Sumber | Lisensi |
|---|---|---|---|
| `sudut-emas`, `damask-emas`, `teratai-emas`, `bingkai-nama-emas` | Kawung Emas | OpenClipart, diwarnai ulang | **CC0 / domain publik** |
| `bunga-sudut`, `untaian-bunga` | Botanikal | OpenClipart | **CC0 / domain publik** |
| `emas-mawar`, `emas-dogwood`, `emas-kembang-sepatu` | Mewah | OpenClipart | **CC0 / domain publik** |
| `marmer` | Mewah | Dibuat khusus untuk paket template (bebas dipakai) | bebas pakai |
| `tandang/ornamen/src/*` (mawar, peony, melati, kamboja) | Romansa | WordPress Photo Directory, lihat tabel di atas | **CC0** |
| `gunungan-asli.webp` | Kawung Emas: sampul, samping, penutup | Wayang kulit **Gunungan**, koleksi Tropenmuseum TMnr 2267-176, [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:COLLECTIE_TROPENMUSEUM_Wajangfiguur_met_twee_slangen_dat_als_pauzefiguur_fungeert_TMnr_2267-176.jpg). Diubah: latar dan gagang bawah dibuang, warna asli dipertahankan, tidak dicerminkan, diluruskan 0,65° (`scripts/gunungan-asli.mjs`). | **CC BY-SA 3.0** (wajib atribusi; gambar olahan berlisensi sama) |
| Gunungan SVG (`klasikOrn.tsx`) | cadangan bila gambar gagal dimuat | digambar sendiri | milik sendiri |

File asli ornamen OpenClipart ada di `assets/ornamen-klasik/`.
CC0 tidak mewajibkan atribusi, tapi kredit di atas tetap dicatat agar jelas asal-usulnya.

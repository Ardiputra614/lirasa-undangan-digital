package app

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"undangan-lirasa/server/internal/media"
	"undangan-lirasa/server/internal/store"
)

// renamer: bagian Cloudinary yang dipakai pemindahan nama foto (diganti tiruan di tes).
type renamer interface {
	Rename(ctx context.Context, from, to string) error
	Exists(ctx context.Context, publicID string) (bool, error)
}

type slugPurger interface{ PurgeSlug(ctx context.Context, slug string) }

// PindahNamaFoto mengganti nama foto lama "tandang/inv/..." menjadi "lirasa/inv/..." di Cloudinary
// sekaligus di database. Dijalankan sekali saat server mulai bila PINDAH_NAMA_FOTO=1.
// Aman diulang: foto yang sudah berganti nama tidak tersentuh lagi.
func PindahNamaFoto(ctx context.Context, st store.Store, cloud renamer, purge slugPurger, log *slog.Logger) (berhasil, gagal int) {
	ms, err := st.ListMediaByPrefix(ctx, media.OldPrefix)
	if err != nil {
		log.Error("pindah nama foto: gagal membaca daftar foto", "err", err)
		return 0, 0
	}
	log.Info("pindah nama foto: mulai", "jumlah", len(ms))
	invs := map[string]bool{}
	for _, m := range ms {
		to := media.Prefix + strings.TrimPrefix(m.PublicID, media.OldPrefix)
		if err := cloud.Rename(ctx, m.PublicID, to); err != nil {
			// Bisa jadi sudah berganti nama di Cloudinary tapi database belum (percobaan sebelumnya terputus).
			ada, _ := cloud.Exists(ctx, to)
			if !errors.Is(err, media.ErrNotFound) || !ada {
				log.Error("pindah nama foto: gagal di Cloudinary", "public_id", m.PublicID, "err", err)
				gagal++
				continue
			}
		}
		if err := st.RenameMedia(ctx, m.InvitationID, m.PublicID, to); err != nil {
			log.Error("pindah nama foto: gagal di database, nama di Cloudinary dikembalikan", "public_id", m.PublicID, "err", err)
			_ = cloud.Rename(ctx, to, m.PublicID)
			gagal++
			continue
		}
		berhasil++
		invs[m.InvitationID] = true
	}
	for id := range invs {
		if inv, err := st.GetInvitation(ctx, id); err == nil && purge != nil {
			purge.PurgeSlug(ctx, inv.Slug)
		}
	}
	log.Info("pindah nama foto: selesai", "berhasil", berhasil, "gagal", gagal)
	return berhasil, gagal
}

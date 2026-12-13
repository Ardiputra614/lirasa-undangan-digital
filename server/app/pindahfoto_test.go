package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"

	"undangan-lirasa/server/internal/domain"
	"undangan-lirasa/server/internal/media"
	"undangan-lirasa/server/internal/store"
)

type tiruanCloud struct {
	ada   map[string]bool
	gagal string
}

func (c *tiruanCloud) Rename(_ context.Context, from, to string) error {
	if from == c.gagal {
		return errors.New("HTTP 500")
	}
	if !c.ada[from] {
		return media.ErrNotFound
	}
	delete(c.ada, from)
	c.ada[to] = true
	return nil
}

func (c *tiruanCloud) Exists(_ context.Context, id string) (bool, error) { return c.ada[id], nil }

type catatPurge []string

func (p *catatPurge) PurgeSlug(_ context.Context, s string) { *p = append(*p, s) }

func TestPindahNamaFoto(t *testing.T) {
	ctx := context.Background()
	st := store.NewMemory()
	inv := &domain.Invitation{Slug: "raka-sekar", Content: []byte(`{"cover":{"public_id":"tandang/inv/i1/a","alt":""},"gallery":[{"public_id":"tandang/inv/i1/b","alt":""},{"public_id":"tandang/inv/i1/c","alt":""}]}`)}
	if err := st.CreateInvitation(ctx, inv); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"tandang/inv/i1/a", "tandang/inv/i1/b", "tandang/inv/i1/c"} {
		_ = st.AddMedia(ctx, &domain.Media{InvitationID: inv.ID, PublicID: id})
	}
	// "b" sudah berganti nama di Cloudinary pada percobaan sebelumnya; "c" gagal di Cloudinary.
	cl := &tiruanCloud{ada: map[string]bool{"tandang/inv/i1/a": true, "lirasa/inv/i1/b": true, "tandang/inv/i1/c": true}, gagal: "tandang/inv/i1/c"}
	var pg catatPurge
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	ok, gagal := PindahNamaFoto(ctx, st, cl, &pg, log)
	if ok != 2 || gagal != 1 {
		t.Fatalf("berhasil %d gagal %d", ok, gagal)
	}
	got, _ := st.GetInvitation(ctx, inv.ID)
	c := string(got.Content)
	if !strings.Contains(c, `"lirasa/inv/i1/a"`) || !strings.Contains(c, `"lirasa/inv/i1/b"`) || !strings.Contains(c, `"tandang/inv/i1/c"`) {
		t.Fatal(c)
	}
	sisa, _ := st.ListMediaByPrefix(ctx, media.OldPrefix)
	if len(sisa) != 1 || len(pg) != 1 || pg[0] != "raka-sekar" {
		t.Fatal(sisa, pg)
	}
	// Diulang: hanya yang tersisa yang dicoba lagi.
	cl.gagal = ""
	if ok, gagal = PindahNamaFoto(ctx, st, cl, &pg, log); ok != 1 || gagal != 0 {
		t.Fatalf("ulang: berhasil %d gagal %d", ok, gagal)
	}
}

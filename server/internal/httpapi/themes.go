package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"sort"

	"undangan-niskala/server/internal/domain"
	"undangan-niskala/server/internal/store"
	"undangan-niskala/server/internal/themes"
)

// layouts: layout yang benar-benar ada di build frontend (apps/invite/dist/manifest.json).
// Menambah file di packages/themes/src/layouts/ lalu build = layout baru muncul di sini.
func (a *App) layouts() []string {
	mf := a.manifest()
	out := []string{}
	for k := range mf.Themes {
		out = append(out, k)
	}
	if len(out) == 0 {
		out = append(out, themes.KnownLayouts...)
	}
	sort.Strings(out)
	return out
}

func (a *App) adminLayouts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"layouts": a.layouts()})
}

func (a *App) adminThemes(w http.ResponseWriter, r *http.Request) {
	list, err := a.Store.ListThemes(r.Context(), true)
	if err != nil {
		a.fail(w, err)
		return
	}
	for i := range list {
		list[i].InUse, _ = a.Store.CountInvitationsByTheme(r.Context(), list[i].Slug)
	}
	writeJSON(w, 200, map[string]any{"themes": list, "layouts": a.layouts()})
}

// adminSaveTheme: POST = tambah tema baru, PUT /{slug} = edit. Slug tidak bisa diganti
// setelah dibuat karena dipakai undangan.
func (a *App) adminSaveTheme(w http.ResponseWriter, r *http.Request) {
	var t domain.Theme
	if err := readJSON(r, &t); err != nil {
		writeErr(w, 400, "format tidak valid")
		return
	}
	creating := r.Method == http.MethodPost
	if !creating {
		t.Slug = r.PathValue("slug")
		if _, err := a.Store.GetTheme(r.Context(), t.Slug); err != nil {
			a.fail(w, err)
			return
		}
	} else if _, err := a.Store.GetTheme(r.Context(), t.Slug); err == nil {
		writeErr(w, 409, "slug tema sudah dipakai")
		return
	}
	if err := t.Validate(a.layouts()); err != nil {
		writeErr(w, 422, err.Error())
		return
	}
	if err := a.Store.UpsertTheme(r.Context(), &t); err != nil {
		a.fail(w, err)
		return
	}
	act := "theme.update"
	if creating {
		act = "theme.create"
	}
	_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: firstNonEmpty(currentUser(r).Email, currentUser(r).Phone), Action: act, Target: t.Slug,
		Diff: fmt.Sprintf(`{"layout":%q,"active":%v,"palettes":%d}`, t.Layout, t.Active, len(t.Palettes))})
	// Undangan yang memakai tema ini perlu cache baru (palet mungkin berubah).
	if invs, err := a.Store.ListInvitations(r.Context(), ""); err == nil {
		for _, i := range invs {
			if i.Theme == t.Slug {
				a.Purger.PurgeSlug(r.Context(), i.Slug)
			}
		}
	}
	code := 200
	if creating {
		code = 201
	}
	writeJSON(w, code, map[string]any{"theme": t})
}

// adminDeleteTheme: hapus permanen hanya bila tidak ada undangan yang memakainya.
func (a *App) adminDeleteTheme(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	n, err := a.Store.CountInvitationsByTheme(r.Context(), slug)
	if err != nil {
		a.fail(w, err)
		return
	}
	if n > 0 {
		writeErr(w, 409, fmt.Sprintf("%s (%d undangan)", domain.ErrInUse.Error(), n))
		return
	}
	if err := a.Store.DeleteTheme(r.Context(), slug); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeErr(w, 404, "tema tidak ditemukan")
			return
		}
		a.fail(w, err)
		return
	}
	_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: firstNonEmpty(currentUser(r).Email, currentUser(r).Phone), Action: "theme.delete", Target: slug})
	writeJSON(w, 200, map[string]bool{"deleted": true})
}

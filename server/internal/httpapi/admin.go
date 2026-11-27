package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"undangan-lirasa/server/internal/domain"
)

// adminGetSiteSettings mengembalikan pengaturan situs global (superadmin only).
func (a *App) adminGetSiteSettings(w http.ResponseWriter, r *http.Request) {
	st, err := a.Store.GetSiteSettings(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}
	writeJSON(w, 200, st)
}

// adminUpdateSiteSettings memperbarui pengaturan situs global (superadmin only).
func (a *App) adminUpdateSiteSettings(w http.ResponseWriter, r *http.Request) {
	var in domain.SiteSettings
	if err := readJSON(r, &in); err != nil {
		writeErr(w, 400, "body tidak valid")
		return
	}
	u := currentUser(r)
	if in.ID == "" {
		existing, err := a.Store.GetSiteSettings(r.Context())
		if err != nil {
			a.fail(w, err)
			return
		}
		in.ID = existing.ID
	}
	in.UpdatedBy = u.Email
	if err := a.Store.UpdateSiteSettings(r.Context(), &in); err != nil {
		a.fail(w, err)
		return
	}
	out, _ := a.Store.GetSiteSettings(r.Context())
	_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: u.Email, Action: "site.settings.update", Target: out.ID, Diff: strings.TrimSpace(string(mustJSON(in)))})
	writeJSON(w, 200, out)
}

// adminManualPay menandai order sebagai lunas secara manual (superadmin only).
func (a *App) adminManualPay(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	if ref == "" {
		writeErr(w, 400, "ref wajib diisi")
		return
	}
	o, err := a.Store.UpdateOrder(r.Context(), ref, func(cur *domain.Order) error {
		cur.Status = domain.OrderPaid
		return nil
	})
	if err != nil {
		a.fail(w, err)
		return
	}
	u := currentUser(r)
	_ = a.Store.AddAudit(r.Context(), domain.AuditLog{Actor: u.Email, Action: "order.manual_pay", Target: ref, Diff: `{"status":"paid"}`})
	writeJSON(w, 200, o)
}

// mustJSON helper: marshal ke JSON, panic bila gagal (hanya untuk audit diff).
func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

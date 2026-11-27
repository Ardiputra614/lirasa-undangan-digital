package httpapi

import (
	"io/fs"
	"os"
	"testing/fstest"

	"undangan-niskala/server/internal/config"
	"undangan-niskala/server/web"
)

// Files = frontend hasil build: situs marketing, dashboard (/app), runtime undangan (/assets/invite).
type Files struct {
	Web, App, Invite fs.FS
	// Source per bagian: "embed" atau path folder disk (untuk log saat start).
	Source map[string]string
}

// ResolveFiles menentukan sumber frontend:
//  1. WEB_DIST/APP_DIST/INVITE_DIST diisi → folder itu;
//  2. dijalankan dari folder source (ada server/web/files/<x>) → folder itu, jadi hasil build terbaru langsung dipakai;
//  3. selain itu (binary di server produksi) → yang di-embed di dalam binary.
func ResolveFiles(cfg config.Config) Files {
	f := Files{Source: map[string]string{}}
	pick := func(name, env, local string) fs.FS {
		if env != "" {
			f.Source[name] = env
			return os.DirFS(env)
		}
		if entries, err := os.ReadDir(local); err == nil && len(entries) > 0 {
			f.Source[name] = local
			return os.DirFS(local)
		}
		if sub, ok := web.Sub(name); ok {
			f.Source[name] = "embed"
			return sub
		}
		f.Source[name] = "kosong (frontend belum di-build)"
		return fstest.MapFS{}
	}
	f.Web = pick("web", cfg.WebDist, "server/web/files/web")
	f.App = pick("app", cfg.AppDist, "server/web/files/app")
	f.Invite = pick("invite", cfg.InviteDist, "server/web/files/invite")
	return f
}

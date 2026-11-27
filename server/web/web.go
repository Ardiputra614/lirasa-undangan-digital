// Package web menyimpan hasil build frontend (React) yang di-embed ke binary Go.
//
// scripts/build.mjs menyalin apps/{web,app,invite}/dist ke server/web/files/{web,app,invite}
// sehingga `go build` menghasilkan SATU binary berisi API + semua halaman.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:files
var files embed.FS

// Sub mengembalikan sub-FS (web | app | invite) dan apakah isinya ada (frontend sudah di-build sebelum go build).
func Sub(name string) (fs.FS, bool) {
	sub, err := fs.Sub(files, "files/"+name)
	if err != nil {
		return nil, false
	}
	entries, err := fs.ReadDir(sub, ".")
	return sub, err == nil && len(entries) > 0
}

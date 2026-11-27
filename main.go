// Tandang — satu program Go: API + website + dashboard + undangan (React di-compile & di-embed).
//
//	go run main.go               # mode dev: build React otomatis bila ada perubahan, lalu jalan di :8080
//	go run main.go -skip-build   # langsung jalan, tanpa build React
//	go build -o undangan-niskala main.go  # satu binary siap deploy (React hasil build terakhir ikut di dalamnya)
package main

//go:generate node scripts/build.mjs all

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"undangan-niskala/server/app"
)

func main() {
	skip := flag.Bool("skip-build", false, "jangan build frontend React")
	only := flag.Bool("build-only", false, "hanya build frontend React lalu keluar")
	flag.Parse()

	// Build React hanya bila dijalankan dari folder source (ada package.json), bukan dari binary hasil deploy.
	if !*skip && fileExists("package.json") && fileExists("scripts/build.mjs") {
		if err := buildFrontend(*only); err != nil {
			fmt.Fprintln(os.Stderr, "✗ build frontend gagal:", err)
			os.Exit(1)
		}
	}
	if *only {
		return
	}
	app.Run()
}

const stamp = "server/web/files/.built"

// buildFrontend menjalankan `node scripts/build.mjs all` bila source React lebih baru dari build terakhir.
func buildFrontend(force bool) error {
	if !force && !changedSince(stamp, "apps", "packages", "scripts") {
		return nil
	}
	if _, err := exec.LookPath("node"); err != nil {
		return fmt.Errorf("Node.js belum terpasang (butuh Node 20+): %w", err)
	}
	if !fileExists("node_modules") {
		fmt.Println("→ npm install (pertama kali)…")
		if err := run("npm", "install"); err != nil {
			return err
		}
	}
	fmt.Println("→ build React (scripts/build.mjs)…")
	t := time.Now()
	if err := run("node", "scripts/tokens.mjs"); err != nil {
		return err
	}
	if err := run("node", "scripts/build.mjs", "all"); err != nil {
		return err
	}
	fmt.Printf("✓ frontend siap (%s) → server/web/files\n", time.Since(t).Round(100*time.Millisecond))
	return os.WriteFile(stamp, []byte(time.Now().Format(time.RFC3339)), 0o644)
}

func run(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	return c.Run()
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// changedSince: true bila stamp belum ada atau ada file source (selain dist/node_modules) yang lebih baru.
func changedSince(stampPath string, dirs ...string) bool {
	st, err := os.Stat(stampPath)
	if err != nil {
		return true
	}
	newer := false
	for _, d := range dirs {
		_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || newer {
				return filepath.SkipDir
			}
			if e.IsDir() && (e.Name() == "dist" || e.Name() == "node_modules" || strings.HasPrefix(e.Name(), ".")) {
				return filepath.SkipDir
			}
			if !e.IsDir() && !strings.HasSuffix(p, ".gen.ts") && !strings.HasSuffix(p, "tokens.css") {
				if i, err := e.Info(); err == nil && i.ModTime().After(st.ModTime()) {
					newer = true
				}
			}
			return nil
		})
	}
	return newer
}

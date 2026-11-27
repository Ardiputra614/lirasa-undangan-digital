// Package db menyimpan file migrasi SQL (goose) di dalam binary untuk AUTO_MIGRATE.
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS

// Package migrations contains the versioned SQLite schema.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS

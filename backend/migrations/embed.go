// Package migrations embeds the SQL migration files for the F-Pay database.
package migrations

import "embed"

// Files contains every SQL migration, ordered by file name.
//
//go:embed *.sql
var Files embed.FS

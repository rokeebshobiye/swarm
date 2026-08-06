package migrations

import "embed"

// Files contains every versioned database migration shipped with the platform.
//
//go:embed *.sql
var Files embed.FS

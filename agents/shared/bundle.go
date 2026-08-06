package shared

import "embed"

// Files contains platform-wide agent instructions.
//
//go:embed *.md
var Files embed.FS

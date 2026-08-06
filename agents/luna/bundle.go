package luna

import "embed"

// Files contains the Luna agent bundle.
//
//go:embed manifest.yaml system.md skills schemas evaluations
var Files embed.FS

package atlas

import "embed"

// Files contains the Atlas agent bundle.
//
//go:embed manifest.yaml system.md skills schemas evaluations
var Files embed.FS

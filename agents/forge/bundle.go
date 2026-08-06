package forge

import "embed"

// Files contains the Forge agent bundle.
//
//go:embed manifest.yaml system.md skills schemas evaluations
var Files embed.FS

package hermes

import "embed"

// Files contains the Hermes agent bundle.
//
//go:embed manifest.yaml system.md skills schemas evaluations
var Files embed.FS

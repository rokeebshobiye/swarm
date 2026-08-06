package sentinel

import "embed"

// Files contains the Sentinel agent bundle.
//
//go:embed manifest.yaml system.md skills schemas evaluations
var Files embed.FS

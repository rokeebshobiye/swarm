package nova

import "embed"

// Files contains the Nova agent bundle.
//
//go:embed manifest.yaml system.md skills schemas evaluations
var Files embed.FS

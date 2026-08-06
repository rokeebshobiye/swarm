package orion

import "embed"

// Files contains the Orion orchestration bundle. Orion's executable
// coordinator remains in internal/orion.
//
//go:embed manifest.yaml system.md skills schemas evaluations
var Files embed.FS

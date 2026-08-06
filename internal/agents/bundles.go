package agents

import (
	"io/fs"

	"swarm/agents/atlas"
	"swarm/agents/forge"
	"swarm/agents/hermes"
	"swarm/agents/luna"
	"swarm/agents/nova"
	"swarm/agents/orion"
	"swarm/agents/sentinel"
	"swarm/agents/shared"
	"swarm/packages/agent-sdk/bundle"
)

// NewBundleCatalog loads the embedded instruction bundles for every platform
// agent. The executable agent implementations remain registered separately.
func NewBundleCatalog() (*bundle.Catalog, error) {
	return bundle.NewCatalog(shared.Files, map[string]fs.FS{
		"atlas":    atlas.Files,
		"forge":    forge.Files,
		"hermes":   hermes.Files,
		"luna":     luna.Files,
		"nova":     nova.Files,
		"orion":    orion.Files,
		"sentinel": sentinel.Files,
	})
}

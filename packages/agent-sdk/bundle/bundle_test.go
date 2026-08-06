package bundle

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestCatalogComposesOnlyMatchingSkill(t *testing.T) {
	shared := fstest.MapFS{"rules.md": {Data: []byte("shared rules")}}
	agentFiles := fstest.MapFS{
		"manifest.yaml":                {Data: []byte("name: atlas\nversion: 1.0.0\nrole: architect\ncapabilities: [architecture.analysis]\nskills:\n  - name: architecture\n    task_types: [architecture.analysis]\n  - name: unrelated\n    task_types: [other.task]\nschemas:\n  input: schemas/input.json\n  output: schemas/output.json\nevaluation:\n  criteria: evaluations/criteria.yaml\n")},
		"system.md":                    {Data: []byte("atlas system")},
		"skills/architecture/SKILL.md": {Data: []byte("architecture skill")},
		"skills/unrelated/SKILL.md":    {Data: []byte("unrelated skill")},
		"schemas/input.json":           {Data: []byte(`{"type":"object"}`)},
		"schemas/output.json":          {Data: []byte(`{"type":"object"}`)},
		"evaluations/criteria.yaml":    {Data: []byte("criteria: []")},
	}

	catalog, err := NewCatalog(shared, map[string]fs.FS{"atlas": agentFiles})
	if err != nil {
		t.Fatalf("NewCatalog() error = %v", err)
	}
	prompt, err := catalog.Compose(ComposeRequest{Agent: "atlas", TaskType: "architecture.analysis"})
	if err != nil {
		t.Fatalf("Compose() error = %v", err)
	}
	if len(prompt.Skills) != 1 || prompt.Skills[0] != "architecture" {
		t.Fatalf("selected skills = %#v", prompt.Skills)
	}
	if prompt.Hash == "" {
		t.Fatal("Compose() returned an empty prompt hash")
	}
	if strings.Contains(prompt.Instructions, "unrelated skill") {
		t.Fatal("Compose() included an unrelated skill")
	}
}

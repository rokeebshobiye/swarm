package bundle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

type Manifest struct {
	Name         string         `yaml:"name"`
	Version      string         `yaml:"version"`
	Role         string         `yaml:"role"`
	Capabilities []string       `yaml:"capabilities"`
	Skills       []SkillRef     `yaml:"skills"`
	Permissions  Permissions    `yaml:"permissions"`
	Memory       MemoryPolicy   `yaml:"memory"`
	Schemas      SchemaManifest `yaml:"schemas"`
	Evaluation   EvalManifest   `yaml:"evaluation"`
}

type SkillRef struct {
	Name      string   `yaml:"name"`
	Path      string   `yaml:"path"`
	TaskTypes []string `yaml:"task_types"`
}

type Permissions struct {
	Tools  []string `yaml:"tools"`
	Memory []string `yaml:"memory"`
}

type MemoryPolicy struct {
	Read      []string `yaml:"read"`
	Write     []string `yaml:"write"`
	Retention string   `yaml:"retention"`
}

type SchemaManifest struct {
	Input  string `yaml:"input"`
	Output string `yaml:"output"`
}

type EvalManifest struct {
	Criteria string `yaml:"criteria"`
}

type Skill struct {
	Manifest SkillRef
	Content  string
}

type Agent struct {
	Manifest Manifest
	System   string
	Skills   []Skill
	Files    fs.FS
	Hash     string
}

func Load(files fs.FS) (Agent, error) {
	manifestData, err := fs.ReadFile(files, "manifest.yaml")
	if err != nil {
		return Agent{}, fmt.Errorf("read manifest: %w", err)
	}
	var manifest Manifest
	if err := yaml.Unmarshal(manifestData, &manifest); err != nil {
		return Agent{}, fmt.Errorf("parse manifest: %w", err)
	}
	if err := validateManifest(manifest); err != nil {
		return Agent{}, err
	}

	systemData, err := fs.ReadFile(files, "system.md")
	if err != nil {
		return Agent{}, fmt.Errorf("read system prompt: %w", err)
	}

	skills := make([]Skill, 0, len(manifest.Skills))
	for _, ref := range manifest.Skills {
		if ref.Path == "" {
			ref.Path = path.Join("skills", ref.Name, "SKILL.md")
		}
		content, err := fs.ReadFile(files, ref.Path)
		if err != nil {
			return Agent{}, fmt.Errorf("read skill %q: %w", ref.Name, err)
		}
		skills = append(skills, Skill{Manifest: ref, Content: string(content)})
	}
	if err := validateReferencedFiles(files, manifest); err != nil {
		return Agent{}, err
	}

	hashInput := append([]byte{}, manifestData...)
	hashInput = append(hashInput, systemData...)
	for _, skill := range skills {
		hashInput = append(hashInput, skill.Manifest.Name...)
		hashInput = append(hashInput, skill.Content...)
	}
	digest := sha256.Sum256(hashInput)

	return Agent{Manifest: manifest, System: string(systemData), Skills: skills, Files: files, Hash: hex.EncodeToString(digest[:])}, nil
}

func (a Agent) SkillsForTask(taskType string) []Skill {
	selected := make([]Skill, 0)
	for _, skill := range a.Skills {
		for _, supportedType := range skill.Manifest.TaskTypes {
			if supportedType == taskType || supportedType == "*" {
				selected = append(selected, skill)
				break
			}
		}
	}
	return selected
}

type Catalog struct {
	Shared []string
	Agents map[string]Agent
}

func NewCatalog(shared fs.FS, agentFiles map[string]fs.FS) (*Catalog, error) {
	sharedFiles, err := readShared(shared)
	if err != nil {
		return nil, err
	}
	catalog := &Catalog{Shared: sharedFiles, Agents: make(map[string]Agent, len(agentFiles))}
	for name, files := range agentFiles {
		agent, err := Load(files)
		if err != nil {
			return nil, fmt.Errorf("load agent %q: %w", name, err)
		}
		if agent.Manifest.Name != name {
			return nil, fmt.Errorf("agent bundle key %q does not match manifest name %q", name, agent.Manifest.Name)
		}
		catalog.Agents[name] = agent
	}
	return catalog, nil
}

type ComposeRequest struct {
	Agent     string
	TaskType  string
	TaskInput string
}

type CompiledPrompt struct {
	Agent        string
	Version      string
	Skills       []string
	Instructions string
	Hash         string
}

func (c *Catalog) Compose(request ComposeRequest) (CompiledPrompt, error) {
	agent, ok := c.Agents[request.Agent]
	if !ok {
		return CompiledPrompt{}, fmt.Errorf("agent %q not found", request.Agent)
	}

	var sections []string
	for _, shared := range c.Shared {
		sections = append(sections, shared)
	}
	sections = append(sections, agent.System)
	selected := agent.SkillsForTask(request.TaskType)
	skillNames := make([]string, 0, len(selected))
	for _, skill := range selected {
		skillNames = append(skillNames, skill.Manifest.Name)
		sections = append(sections, skill.Content)
	}
	if request.TaskType != "" {
		sections = append(sections, "## Current task type\n\n"+request.TaskType)
	}
	if request.TaskInput != "" {
		sections = append(sections, "## Task input\n\n"+request.TaskInput)
	}

	instructions := strings.Join(sections, "\n\n---\n\n")
	digest := sha256.Sum256([]byte(instructions))
	return CompiledPrompt{
		Agent:        agent.Manifest.Name,
		Version:      agent.Manifest.Version,
		Skills:       skillNames,
		Instructions: instructions,
		Hash:         hex.EncodeToString(digest[:]),
	}, nil
}

func validateManifest(manifest Manifest) error {
	if strings.TrimSpace(manifest.Name) == "" {
		return errors.New("manifest name is required")
	}
	if strings.TrimSpace(manifest.Version) == "" {
		return fmt.Errorf("manifest %q version is required", manifest.Name)
	}
	if len(manifest.Capabilities) == 0 {
		return fmt.Errorf("manifest %q must declare capabilities", manifest.Name)
	}
	seen := make(map[string]struct{}, len(manifest.Skills))
	for _, skill := range manifest.Skills {
		if strings.TrimSpace(skill.Name) == "" {
			return fmt.Errorf("manifest %q contains a skill without a name", manifest.Name)
		}
		if _, exists := seen[skill.Name]; exists {
			return fmt.Errorf("manifest %q declares skill %q more than once", manifest.Name, skill.Name)
		}
		seen[skill.Name] = struct{}{}
	}
	return nil
}

func validateReferencedFiles(files fs.FS, manifest Manifest) error {
	for _, reference := range []string{manifest.Schemas.Input, manifest.Schemas.Output, manifest.Evaluation.Criteria} {
		if strings.TrimSpace(reference) == "" {
			return fmt.Errorf("manifest %q contains an empty referenced file", manifest.Name)
		}
		contents, err := fs.ReadFile(files, reference)
		if err != nil {
			return fmt.Errorf("read referenced file %q: %w", reference, err)
		}
		if strings.HasSuffix(reference, ".json") {
			var document any
			if err := json.Unmarshal(contents, &document); err != nil {
				return fmt.Errorf("parse referenced schema %q: %w", reference, err)
			}
		}
	}
	return nil
}

func readShared(files fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, fmt.Errorf("read shared instructions: %w", err)
	}
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".md") {
			paths = append(paths, entry.Name())
		}
	}
	sort.Strings(paths)
	contents := make([]string, 0, len(paths))
	for _, name := range paths {
		content, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, fmt.Errorf("read shared instruction %q: %w", name, err)
		}
		contents = append(contents, string(content))
	}
	if len(contents) == 0 {
		return nil, errors.New("no shared instructions found")
	}
	return contents, nil
}

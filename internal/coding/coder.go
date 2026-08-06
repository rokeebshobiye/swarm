package coding

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"swarm/internal/workspace"
	"swarm/packages/agent-sdk/bundle"
	"swarm/packages/llm"
)

type Coder struct {
	Router  *llm.Router
	Bundles *bundle.Catalog
}

type Change struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type Result struct {
	Summary    string   `json:"summary"`
	Files      []Change `json:"files"`
	Skills     []string `json:"skills,omitempty"`
	BundleHash string   `json:"bundle_hash,omitempty"`
}

func New(router *llm.Router, catalogs ...*bundle.Catalog) *Coder {
	coder := &Coder{Router: router}
	if len(catalogs) > 0 {
		coder.Bundles = catalogs[0]
	}
	return coder
}

func (c *Coder) Implement(ctx context.Context, ws *workspace.Workspace, requirement string, agentName string, taskType string) (Result, error) {
	if c == nil || c.Router == nil {
		return Result{}, errors.New("coding LLM router is required")
	}
	snapshot, err := ws.Snapshot()
	if err != nil {
		return Result{}, fmt.Errorf("snapshot workspace: %w", err)
	}
	instructions := "You are the implementation engineer in an autonomous coding agent."
	var skills []string
	var bundleHash string
	if c.Bundles != nil {
		compiled, composeErr := c.Bundles.Compose(bundle.ComposeRequest{
			Agent:     agentName,
			TaskType:  taskType,
			TaskInput: requirement,
		})
		if composeErr != nil {
			return Result{}, fmt.Errorf("compose agent instructions: %w", composeErr)
		}
		instructions = compiled.Instructions
		skills = compiled.Skills
		bundleHash = compiled.Hash
	}
	prompt := fmt.Sprintf(`%s

You are the implementation engineer in an autonomous coding agent.

Implement the requirement below in the repository. Inspect the repository snapshot,
preserve its existing conventions, and make the smallest complete working change.
If the repository has no application scaffold, bootstrap the simplest appropriate
implementation. For a landing page, create real HTML/CSS/JavaScript or the
repository's existing frontend files; do not write implementation notes instead.

Requirement:
%s

Repository snapshot:
%s

Return ONLY valid JSON in this shape, with no Markdown fences:
{"summary":"what changed","files":[{"path":"relative/path","content":"complete file content"}]}

Rules:
- Paths must be relative to the repository root.
- Return complete contents for every file you create or modify.
- Do not include .git files, secrets, dependencies, generated bundles, or lockfiles unless required.
- Do not return documentation-only files for a coding request.
- Make the result runnable and accessible.`, instructions, requirement, snapshot)

	response, err := c.Router.Generate(ctx, llm.GenerateRequest{
		Capability: llm.CapabilityCodeGeneration,
		Messages: []llm.Message{
			{Role: "system", Content: instructions + "\n\nYou modify repository files. Follow the output schema exactly."},
			{Role: "user", Content: prompt},
		},
		Metadata: map[string]any{"task": "repository_implementation"},
	})
	if err != nil {
		return Result{}, err
	}
	if stopReason, _ := response.Metadata["stop_reason"].(string); stopReason == "max_tokens" {
		return Result{}, errors.New("coding response was truncated at the token limit")
	}
	result, err := parseResult(response.Content)
	if err != nil {
		repaired, repairErr := c.repair(ctx, response.Content)
		if repairErr != nil {
			return Result{}, fmt.Errorf("parse coding response: %w; repair failed: %v", err, repairErr)
		}
		result = repaired
	}
	if len(result.Files) == 0 {
		return Result{}, errors.New("coding response contained no files")
	}
	for _, file := range result.Files {
		if strings.TrimSpace(file.Path) == "" {
			return Result{}, errors.New("coding response contained an empty file path")
		}
		if err := ws.WriteFile(file.Path, []byte(file.Content)); err != nil {
			return Result{}, fmt.Errorf("write %s: %w", file.Path, err)
		}
	}
	result.Skills = skills
	result.BundleHash = bundleHash
	return result, nil
}

func (c *Coder) repair(ctx context.Context, malformed string) (Result, error) {
	response, err := c.Router.Generate(ctx, llm.GenerateRequest{
		Capability: llm.CapabilityCodeGeneration,
		Messages: []llm.Message{
			{Role: "system", Content: "Repair malformed JSON. Return only valid JSON and preserve the file contents exactly."},
			{Role: "user", Content: "Normalize this coding response into {\"summary\":\"...\",\"files\":[{\"path\":\"...\",\"content\":\"...\"}]} . Escape every newline, quote, and backslash correctly. Do not add Markdown fences.\n\n" + malformed},
		},
	})
	if err != nil {
		return Result{}, err
	}
	return parseResult(response.Content)
}

func parseResult(content string) (Result, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)
	var result Result
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return Result{}, err
	}
	return result, nil
}

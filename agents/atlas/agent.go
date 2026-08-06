package atlas

import (
	"context"
	"fmt"
	"strings"

	"swarm/internal/workspace"
	agentsdk "swarm/packages/agent-sdk"
)

// Agent represents the Atlas architecture and planning agent.
type Agent struct {
	WorkspaceManager *workspace.Manager
	Analyzer         workspace.Analyzer
}

func (Agent) Name() string {
	return "atlas"
}

func (Agent) Capabilities() []string {
	return []string{"architecture.analysis", "implementation.planning"}
}

func (a Agent) Execute(ctx context.Context, task agentsdk.Task) (agentsdk.Result, error) {
	requirement, _ := task.Input["requirement"].(string)
	if requirement == "" {
		requirement = "No requirement text provided."
	}
	repository, _ := task.Input["repository"].(string)
	branch, _ := task.Input["branch"].(string)

	if repository != "" && a.WorkspaceManager != nil {
		var result agentsdk.Result
		err := a.WorkspaceManager.WithLock(workspaceID(task), func() error {
			var executeErr error
			result, executeErr = a.executeWithRepositoryContext(ctx, task, requirement, repository, branch)
			return executeErr
		})
		return result, err
	}

	summary := fmt.Sprintf("Atlas analysed the requirement and produced an MVP implementation plan: %q", requirement)

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "atlas",
		Status:  "succeeded",
		Summary: summary,
		Outputs: map[string]any{
			"affected_modules": []string{"workflow-engine", "task-service", "agent-runtime"},
			"recommended_tasks": []map[string]any{
				{
					"agent":     "nova",
					"task_type": "backend.implementation",
					"title":     "Implement the backend changes described by the architecture plan",
				},
				{
					"agent":     "sentinel",
					"task_type": "code.review",
					"title":     "Review implementation against architecture plan",
				},
			},
		},
		Artifacts: []agentsdk.Artifact{
			{
				Type: "architecture_plan",
				Name: "atlas-plan.md",
				URI:  "memory://atlas-plan/" + task.ID,
				Data: map[string]any{
					"plan": "Create a narrow vertical slice first, then add provider-backed LLM, GitHub writes, durable storage, and deployment automation.",
				},
			},
		},
	}, nil
}

func (a Agent) executeWithRepositoryContext(ctx context.Context, task agentsdk.Task, requirement string, repository string, branch string) (agentsdk.Result, error) {
	analyzer := a.Analyzer
	if analyzer.MaxSampleBytes == 0 {
		analyzer = workspace.NewAnalyzer()
	}

	ws, err := a.WorkspaceManager.Checkout(ctx, workspace.CheckoutRequest{
		WorkflowID:    workspaceID(task),
		Repository:    repository,
		Branch:        branch,
		ReuseExisting: true,
	})
	if err != nil {
		return agentsdk.Result{}, err
	}

	analysis, err := analyzer.Analyze(ctx, ws)
	if err != nil {
		return agentsdk.Result{}, err
	}

	affectedModules := inferAffectedModules(requirement, analysis)
	plan := fmt.Sprintf(
		"Requirement:\n%s\n\nRepository summary:\n- Files: %d\n- Bytes: %d\n- Languages: %s\n- Likely affected modules: %s\n\nPlan:\n1. Confirm the impacted package boundaries.\n2. Implement changes in the affected modules.\n3. Add or update tests near changed code.\n4. Run repository test commands from the workspace.\n5. Send implementation through Sentinel review.",
		requirement,
		analysis.FileCount,
		analysis.TotalBytes,
		formatLanguageCounts(analysis.Languages),
		strings.Join(affectedModules, ", "),
	)

	return agentsdk.Result{
		TaskID:  task.ID,
		Agent:   "atlas",
		Status:  "succeeded",
		Summary: fmt.Sprintf("Atlas analysed repository context for %q and identified %d likely affected module(s).", requirement, len(affectedModules)),
		Outputs: map[string]any{
			"workspace": map[string]any{
				"path":   ws.Path,
				"branch": ws.Branch,
			},
			"repository_analysis": analysis,
			"affected_modules":    affectedModules,
			"recommended_tasks": []map[string]any{
				{
					"agent":     "nova",
					"task_type": "backend.implementation",
					"title":     "Implement backend changes using Atlas repository context",
				},
				{
					"agent":     "sentinel",
					"task_type": "code.review",
					"title":     "Review implementation against Atlas repository context",
				},
			},
		},
		Artifacts: []agentsdk.Artifact{
			{
				Type: "architecture_plan",
				Name: "atlas-plan.md",
				URI:  "memory://atlas-plan/" + task.ID,
				Data: map[string]any{
					"plan":                plan,
					"repository":          repository,
					"repository_analysis": analysis,
				},
			},
		},
	}, nil
}

func workspaceID(task agentsdk.Task) string {
	workspaceID, _ := task.Input["workspace_id"].(string)
	if workspaceID != "" {
		return workspaceID
	}
	return task.WorkflowID
}

func inferAffectedModules(requirement string, analysis workspace.Analysis) []string {
	requirement = strings.ToLower(requirement)
	modules := make([]string, 0)
	for _, directory := range analysis.Directories {
		lower := strings.ToLower(directory)
		switch {
		case strings.Contains(requirement, "api") && strings.Contains(lower, "api"):
			modules = append(modules, directory)
		case strings.Contains(requirement, "database") && (strings.Contains(lower, "database") || strings.Contains(lower, "migration")):
			modules = append(modules, directory)
		case strings.Contains(requirement, "doc") && strings.Contains(lower, "doc"):
			modules = append(modules, directory)
		case strings.Contains(requirement, "workflow") && strings.Contains(lower, "workflow"):
			modules = append(modules, directory)
		}
		if len(modules) >= 5 {
			return modules
		}
	}
	if len(modules) == 0 {
		for _, file := range analysis.ImportantFiles {
			modules = append(modules, file.Path)
			if len(modules) >= 3 {
				break
			}
		}
	}
	if len(modules) == 0 {
		return []string{"repository-root"}
	}
	return modules
}

func formatLanguageCounts(languages map[string]int) string {
	if len(languages) == 0 {
		return "unknown"
	}
	parts := make([]string, 0, len(languages))
	for language, count := range languages {
		parts = append(parts, fmt.Sprintf("%s=%d", language, count))
	}
	return strings.Join(parts, ", ")
}

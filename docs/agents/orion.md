# Orion

Orion is the engineering manager and sole workflow coordinator. It is embedded in
the API and worker binaries rather than deployed as a separate service.

## Responsibilities

- Normalize intake events and create workflows.
- Create structured tasks with explicit agents, permissions, and dependencies.
- Advance workflow state as task results arrive.
- Preserve events, artifacts, failures, retry state, and handoff context.

Orion does not perform specialist implementation work. Agents return structured
results; Orion controls when the next task becomes eligible.

## Bundle

- Capabilities: intake, assignment, workflow control, and failure recovery
- Skills: issue-intake, workflow-control, failure-recovery
- Access: workflow/task/event/artifact control and scoped workflow memory

See agents/orion/manifest.yaml and its evaluation criteria.

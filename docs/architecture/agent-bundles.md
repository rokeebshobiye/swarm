# Agent bundles

Each agent has a versioned instruction bundle under `agents/<name>/`.

```text
agents/<name>/
├── bundle.go          # embeds the bundle into the service binary
├── manifest.yaml      # capabilities, skills, permissions, memory, contracts
├── system.md          # concise identity and behavioural instructions
├── skills/             # task-specific procedures loaded on demand
├── schemas/            # task input and output JSON Schemas
└── evaluations/        # quality criteria and evaluation scenarios
```

Platform-wide rules live in `agents/shared/` and are included in every compiled
prompt. The runtime loader is in `packages/agent-sdk/bundle`; the application
catalog is assembled by `internal/agents.NewBundleCatalog`.

Repository-specific conventions are discovered during task intake and implementation;
upstream skill decisions are recorded in [`skill-adoption.md`](skill-adoption.md).

## Adding a skill

1. Create `agents/<agent>/skills/<skill-name>/SKILL.md`.
2. Add the skill and its supported `task_types` to `manifest.yaml`.
3. Declare any required tool or memory access in the manifest.
4. Add or update the output schema and evaluation criteria.
5. Run `go test ./...`.

Skills are prompt procedures, not authority. Tool and memory permissions remain
runtime controls and must be enforced by Go code. The loader selects skills by task
type, validates referenced files at startup, and records content hashes for prompt
provenance.

The current deterministic MVP agents do not call the LLM router yet. The bundle
catalog is loaded during application startup so malformed bundles fail fast. The
future provider-backed execution path should use `Catalog.Compose` before invoking
an LLM and persist the returned agent version, skill names, and prompt hash with the
agent run.

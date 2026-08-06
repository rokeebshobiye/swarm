# Agent bundles

Each specialist agent has a versioned instruction bundle under agents/<name/>.
Bundles are embedded into service binaries and loaded into a catalog at startup.
Malformed manifests or missing referenced files fail startup early.

~~~
agents/<name>/
├── bundle.go          # embeds the bundle
├── manifest.yaml      # identity, capabilities, permissions, schemas, evaluation
├── system.md          # role and behavioral boundaries
├── skills/            # task-specific procedures
├── schemas/           # task input and output JSON Schemas
└── evaluations/        # quality criteria and scenarios
~~~

Platform-wide rules live in agents/shared/. The loader is in
packages/agent-sdk/bundle; the application catalog is assembled by
internal/agents.NewBundleCatalog.

## Agent catalog

| Agent | Capabilities | Responsibility |
|---|---|---|
| Orion | intake, assignment, control, recovery | Own workflow state and dependencies |
| Atlas | architecture, planning | Produce evidence-based plans |
| Nova | backend implementation | Implement APIs, persistence, integrations |
| Luna | frontend implementation, UI review | Implement and assess interfaces |
| Sentinel | code, security, architecture review | Return evidence-based review decisions |
| Forge | deployment, infrastructure, CI review | Assess operational readiness |
| Hermes | documentation, changelog, ADR update | Keep project documentation accurate |

## Add or change a skill

1. Create agents/<agent>/skills/<skill-name>/SKILL.md.
2. Register it and its task_types in manifest.yaml.
3. Declare required tool and memory access.
4. Update schemas and evaluation criteria when the contract changes.
5. Run go test ./....

Skills are procedures, not authority. Runtime Go code remains authoritative for
permissions, tool access, memory access, task state, and persistence. The current
deterministic agents do not invoke the LLM router; a future provider-backed path
should compose the bundle and persist agent/version/skill provenance.

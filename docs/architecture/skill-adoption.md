# Skill adoption

Reviewed source: [alirezarezvani/claude-skills](https://github.com/alirezarezvani/claude-skills)
and its engineering skill catalog on 2026-08-06.

The source repository uses self-contained skills built around `SKILL.md`, with
optional references, assets, and dependency-free scripts. Its engineering catalog
covers architecture, frontend, backend, QA, DevOps, security, and code review. We
adapted the relevant intent into this platform's versioned agent bundles instead of
importing the full catalog. The source repository is MIT-licensed; no upstream
skill file was copied verbatim into this project.

## Adopted skills

| Upstream skill or pattern | Local agent(s) | Local adaptation |
|---|---|---|
| `senior-architect` | Atlas | Repository evidence, module boundaries, ADRs, and Orion handoffs |
| Architecture/development workflows | Atlas | Plans use the common/mobile split and package exports |
| `senior-backend` | Nova | Repository-aware API, data, error, and integration implementation |
| `senior-frontend` | Luna | Expo Router, React Native, Restyle, theme tokens, and shared primitives |
| `a11y-audit` | Luna, Sentinel | Mobile interaction/accessibility review and evidence-based findings |
| `code-reviewer` | Sentinel | Repository standards, severity ordering, evidence, and no unverified approval |
| `senior-secops` / `senior-security` | Sentinel | Auth, secrets, injection, tenant boundaries, and untrusted skill handling |
| `senior-devops` | Forge | Docker, Kubernetes, Terraform, migrations, rollouts, and rollback |
| Agent-harness goal/plan/execute/verify/close loop | Orion | Structured task lifecycle while preserving Orion as sole coordinator |

The adapted skills live in the existing agent directories under
`agents/<agent>/skills/`. They are intentionally concise. Product-specific
conventions belong to the repository being changed and should be discovered during
the task rather than injected as global agent rules.

## Not imported

- Marketing, finance, C-level, research, and product-growth skills are outside the
  engineering platform's current scope.
- Cloud-provider-specific skills are not enabled by default because deployment is
  currently provider-neutral Terraform plus Kubernetes.
- Fullstack skills would overlap Atlas, Nova, Luna, Sentinel, and Forge ownership.
- Generator scripts were not copied. They can mutate repositories and should only be
  added after a reviewed Go or Python tool contract exists in the platform gateway.
- Self-improvement and auto-memory skills are deferred until memory writes have
  stronger approval, retention, and audit controls.

## Platform-specific skills to add next

1. `repository-style-profile` — infer and version repository conventions without
   treating every existing inconsistency as a rule.
2. `task-contract-validator` — validate agent input/output, permissions, artifacts,
   and handoff readiness before Orion advances a workflow.
3. `prompt-budget-optimizer` — select context, skills, and references within a token
   budget while preserving required safety and output contracts.
4. `mobile-release-readiness` — verify Expo configuration, EAS profiles, native
   dependencies, OTA update safety, and store-release gates.
5. `shared-library-compatibility` — check package exports, peer dependencies, build
   output, and consumer compatibility before releasing `nextfoodie-lib`.

## Security and provenance

Third-party skills are treated as untrusted instructions. Their permissions are not
authoritative; the platform runtime remains the source of truth for tool and memory
access. Each local bundle is embedded and hashed so prompt provenance can be stored
with an agent run.

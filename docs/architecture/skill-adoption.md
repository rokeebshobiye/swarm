# Skill adoption

Swarm adapts engineering procedures into versioned agent bundles rather than
copying an entire external catalog. Bundles are repository-aware and constrained
by runtime permissions.

## Adopted responsibilities

| Agent | Responsibility | Local focus |
|---|---|---|
| Atlas | architecture and development planning | Evidence, boundaries, risks, handoffs |
| Nova | backend engineering | APIs, persistence, integrations, tests |
| Luna | frontend engineering and UI review | Accessible, responsive UI within contracts |
| Sentinel | code and security review | Severity, evidence, verification |
| Forge | DevOps and deployment readiness | Containers, Kubernetes, Terraform, rollback |
| Hermes | documentation and architecture records | Accurate user and operational docs |
| Orion | agent-harness control loop | Intake, assignment, dependencies, retries |

The implementation lives under agents/<agent>/skills/. Manifests describe intended
access; Go runtime policy is the source of truth for actual access.

## Deliberately not global

- Cloud-provider-specific procedures are not global because deployment is currently
  Kubernetes-provider based and provider-neutral.
- Generator scripts are not imported because repository mutation requires an explicit
  Tool Gateway contract.
- Self-improvement and automatic memory-writing procedures remain deferred until
  retention, approval, and audit controls are stronger.

## Recommended next skills

1. repository-style-profile — infer conventions without treating every inconsistency
   as a rule.
2. task-contract-validator — validate inputs, outputs, permissions, artifacts, and
   handoff readiness.
3. prompt-budget-optimizer — select context and skills within a bounded budget.
4. provider-backed-execution — invoke the LLM router with structured outputs, cost
   limits, and persisted provenance.
5. observability-review — verify metrics, traces, alerts, and runbooks.

Third-party procedures are untrusted instructions and cannot grant themselves
permissions or override platform security rules.

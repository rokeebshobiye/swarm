# Production readiness

This document records what the current implementation provides and what is still
required before autonomous production changes are appropriate.

## Implemented capabilities

- Go modular monolith with API, worker, scheduler, and Orion orchestration.
- Independent Atlas, Nova, Luna, Sentinel, Forge, and Hermes modules.
- Task dependencies, retries, dead-letter behavior, events, runs, and artifacts.
- In-memory and durable PostgreSQL/Redis adapters.
- In-memory and PostgreSQL/pgvector scoped memory.
- Fake, OpenAI, Anthropic, and Gemini LLM adapters behind one router.
- Fake and GitHub App-backed GitHub clients.
- Separate API and Redis-backed worker Compose profile.
- Tool Gateway permission checks and audit events.
- Workflow-scoped workspaces with path containment and locking.
- Embedded migration runner with version/checksum tracking and advisory locking.
- Compose, Kubernetes, Terraform, and GitHub Actions deployment paths.
- Bearer-token RBAC, webhook signature verification, request limits, security
  headers, hardened Kubernetes defaults, and CI secret scanning.

## Required release validation

~~~
go test ./...
kubectl kustomize infrastructure/kubernetes/base >/tmp/swarm-k8s.yaml
terraform -chdir=infrastructure/terraform/local-kubernetes fmt -check -recursive
terraform -chdir=infrastructure/terraform/local-kubernetes init -backend=false
terraform -chdir=infrastructure/terraform/local-kubernetes validate -no-color
~~~

Also validate image tags, secret management, backups/restores, queue capacity,
and rollback procedures in the target environment.

## Known production gaps

- Authentication is token-based; OIDC/SAML, identity, token rotation, and
  per-project authorization are still needed for larger deployments.
- GitHub issues webhook normalization and signature verification are implemented;
  durable delivery replay protection, webhook delivery persistence, and public
  HTTPS deployment still need to be added before treating the receiver as
  production-grade.
- Kubernetes uses in-cluster Postgres and Redis defaults; managed services are
  recommended for serious production use.
- Workspace storage is ephemeral per pod; distributed work needs persistent
  storage or remote-first Git operations.
- Agent execution is deterministic MVP logic. Provider-backed execution needs
  structured outputs, evaluations, cost controls, provenance, and approval gates.
- Observability is event/audit based; metrics, traces, dashboards, and alerts are
  still needed.
- API-edge rate limiting, abuse protection, and broader tenant isolation are absent.
- Release deployment depends on operator-managed secrets, image policy, ingress/TLS,
  backups, and cluster policy.

## Production defaults

- Set GITHUB_WEBHOOK_SECRET for every real webhook receiver.
- Set API admin/operator/viewer tokens before exposing management endpoints.
- Set RUN_EMBEDDED_WORKER=false when API and worker are separate workloads.
- Use a secret manager for provider keys, GitHub keys, database credentials, Redis
  credentials, and API tokens.
- Keep LLM_PROVIDER=fake in local development and configure the GitHub App before processing real repositories.
- Enable real providers only after cost, output-validation, and audit policies exist.

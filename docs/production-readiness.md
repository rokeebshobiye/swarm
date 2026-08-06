# Production Readiness

This document records the current readiness state for Swarm.

## Completed platform capabilities

- Go modular monolith with API, worker, scheduler, and Orion orchestration.
- Independent agent modules for Atlas, Nova, Luna, Sentinel, Forge, and Hermes.
- Structured task lifecycle with dependencies, retries, dead-letter behavior, events, runs, and artifacts.
- Durable Postgres store and Redis queue adapters.
- Scoped memory service with in-memory and Postgres/pgvector stores.
- LLM abstraction with fake, OpenAI, Anthropic, and Gemini providers.
- Tool Gateway with permission checks and audit events.
- Fake and GitHub App-backed GitHub clients.
- Repository workspace engine with path containment, shared workflow workspace reuse, and per-workflow locking.
- Docker, Kubernetes, Terraform, and GitHub Actions deployment scaffolds.
- Bearer-token API RBAC, webhook signature verification, API request limits, security headers, Kubernetes pod hardening, and CI secret scanning.

## Required validation before release

```sh
go test ./...
kubectl kustomize infrastructure/kubernetes/base
terraform -chdir=infrastructure/terraform/local-kubernetes fmt -check -recursive
terraform -chdir=infrastructure/terraform/local-kubernetes init -backend=false
terraform -chdir=infrastructure/terraform/local-kubernetes validate -no-color
```

Terraform validation requires Terraform to be installed locally or in CI.

## Known production gaps

- Management API authentication is token-based; OIDC/SAML, user identity, token rotation workflows, and per-project authorization are still needed for larger organizations.
- Database migrations are embedded from `database/migrations/` into a dedicated runner. It records versions and checksums, serializes concurrent execution with a PostgreSQL advisory lock, and runs as a deployment Job before application rollout.
- Kubernetes manifests use in-cluster Postgres and Redis defaults; managed cloud services are recommended for serious production usage.
- Workspace storage is ephemeral per pod; distributed repository work requires a persistent workspace strategy or remote-first Git operations.
- Agent behavior is still deterministic MVP logic; prompt contracts, structured LLM outputs, and evaluation suites are needed before autonomous production changes.
- CI/CD deployment requires repository secrets and image promotion policy to be configured by the operator.
- Observability is event/audit-log based; metrics, traces, dashboards, and alerting are still needed.
- Rate limiting and abuse protection are not yet implemented at the API edge.

## Production defaults

- Set `GITHUB_WEBHOOK_SECRET` for all GitHub webhook receivers.
- Set at least one of `API_ADMIN_TOKENS`, `API_OPERATOR_TOKENS`, or `API_VIEWER_TOKENS` before exposing management endpoints.
- Use `RUN_EMBEDDED_WORKER=false` when API and worker are deployed separately.
- Use real secret management instead of committing filled `.env`, Kubernetes Secret examples, or Terraform variable files.
- Keep `LLM_PROVIDER=fake` and `GITHUB_CLIENT=fake` for local development.
- Use real providers only after credentials, cost controls, and output validation are configured.

# Swarm

A Go monorepo for orchestrating and operating specialized AI agents.

Swarm currently provides a deterministic MVP workflow: a GitHub issue webhook
becomes a dependency-aware workflow, agents run through a queue, and tasks,
events, runs, artifacts, memory, and tool calls are persisted or audited.

## Documentation

- [Setup and local development](docs/setup.md)
- [API reference](docs/api.md)
- [Architecture overview](docs/architecture/overview.md)
- [Issue-to-PR workflow](docs/workflows/issue-to-pr.md)
- [Deployment guide](docs/workflows/deployment.md)
- [Agent guides](docs/agents/)
- [Production readiness](docs/production-readiness.md)

## Services

- `api`: Management API for workflows, tasks, memory, workspaces, and audit data
- `worker`: Background job processing and queue consumption
- `dashboard`: Lightweight Alpine.js operations UI
- `internal/orion`: Embedded orchestration, workflows, scheduling, and dispatch

## MVP workflow

The current vertical slice turns a mock GitHub issue event into a full MVP agent workflow:

```text
Atlas
→ Nova + Luna
→ Sentinel
→ Forge + Hermes
```

Orion is the only coordinator. Agents execute assigned structured tasks and return structured results.

Agent instruction bundles, task-specific skills, permissions, schemas, and evaluation
criteria are documented in [docs/architecture/agent-bundles.md](docs/architecture/agent-bundles.md).

## Local development

Copy the example environment file:

```sh
cp .env.example .env
```

Run tests:

```sh
go test ./...
```

Run the API with in-memory storage and queueing:

```sh
STORE_DRIVER=memory \
QUEUE_DRIVER=memory \
MEMORY_DRIVER=memory \
LLM_PROVIDER=fake \
PORT=:8080 go run ./apps/api/cmd
```

Create a local mock issue workflow:

```sh
curl -X POST http://localhost:8080/mock/github/issues/opened \
  -H 'Content-Type: application/json' \
  -d '{"project_id":"proj_local","issue_number":1,"title":"Add billing webhook handler","body":"Validate signatures and process events idempotently."}'
```

Check health:

```sh
curl http://localhost:8080/healthz
```

Open the operations dashboard:

```text
http://localhost:8080/dashboard/
```

The dashboard app lives in `apps/dashboard` and is served by the Go API. It uses Alpine.js with static HTML/CSS/JS and no frontend build pipeline. It shows system health, recent workflows, agent task status, workflow events, artifacts, and audit logs. If API auth is enabled, paste a bearer token into the dashboard token field.

## Durable local backend

Docker Compose runs Postgres with pgvector, Redis, the migration runner, and the
API. The API runs its embedded worker in this mode:

```sh
cp .env.example .env
docker compose up -d --build
docker compose ps
curl http://localhost:8080/healthz
```

Compose reads local values from `.env`. Keep secrets in `.env`; commit only `.env.example`.

The host ports intentionally avoid common local conflicts:

```text
Postgres: localhost:15432
Redis:    localhost:16379
```

For a host-launched API with containerized dependencies, run migrations explicitly
and use the published host ports:

```sh
docker compose up -d postgres redis
docker compose run --rm migrate

STORE_DRIVER=postgres \
QUEUE_DRIVER=redis \
MEMORY_DRIVER=postgres \
DATABASE_URL='postgres://agent_platform:agent_platform@localhost:15432/agent_platform?sslmode=disable' \
REDIS_URL='redis://localhost:16379/0' \
PORT=:8080 \
go run ./apps/api/cmd
```

The service URLs in `.env.example` use Docker Compose names (`postgres` and
`redis`) and are intended for containers. A process running on the host must use
`localhost` and the published ports.

## Kubernetes deployment

Base Kubernetes manifests live in:

```text
infrastructure/kubernetes/base
```

Render them with:

```sh
kubectl kustomize infrastructure/kubernetes/base
```

Apply them with:

```sh
kubectl apply -k infrastructure/kubernetes/base
kubectl wait --for=condition=complete job/agent-platform-migrate \
  --namespace agent-platform --timeout=5m
```

For subsequent releases, delete the completed migration Job before applying the
updated image and manifests. The migration ledger makes rerunning applied versions
safe:

```sh
kubectl delete job agent-platform-migrate --namespace agent-platform --ignore-not-found
kubectl apply -k infrastructure/kubernetes/base
kubectl wait --for=condition=complete job/agent-platform-migrate \
  --namespace agent-platform --timeout=5m
```

The base deployment includes:

```text
agent-platform-api Deployment and Service
agent-platform-worker Deployment
Postgres pgvector StatefulSet and headless Service
Redis Deployment and Service
ConfigMap for non-secret runtime config
Secret example for database, Redis, GitHub, and LLM credentials
Database migration Job
```

Kubernetes sets `RUN_EMBEDDED_WORKER=false` for API pods, so API and worker workloads scale independently. The local API default remains `RUN_EMBEDDED_WORKER=true` for the MVP vertical slice. Database migrations have one source of truth in `database/migrations/` and are applied by the `migrate` binary. Docker Compose waits for its migration service before starting the API. Kubernetes provides a migration Job, while API and worker init containers prevent application startup until migrations succeed.

## Terraform deployment

A provider-neutral Terraform scaffold is available for deploying the Kubernetes resources into an existing cluster:

```text
infrastructure/terraform/local-kubernetes
```

It uses the Kubernetes provider and does not create cloud infrastructure. This keeps the deployment path repeatable without choosing AWS, GCP, Azure, or another platform too early.

```sh
cd infrastructure/terraform/local-kubernetes
cp terraform.tfvars.example terraform.tfvars
terraform init
terraform plan
terraform apply
```

Filled `terraform.tfvars` files are ignored by git because they may contain credentials.

## CI/CD

GitHub Actions workflows live in:

```text
.github/workflows
```

`ci.yml` runs on pull requests and pushes to `main`:

```text
gofmt check
go test ./...
Docker builds for API and worker; Orion is embedded in those binaries
Kubernetes manifest render with kubectl kustomize
Terraform fmt/init/validate for the local Kubernetes stack
```

`release.yml` publishes API and worker images to GitHub Container Registry on version tags or manual dispatch. Manual dispatch can also deploy to Kubernetes when `deploy=true` and `KUBE_CONFIG` is configured as a repository secret.

## Security hardening

Production-facing controls currently include:

```text
Bearer-token API authentication with viewer/operator/admin roles
GitHub webhook HMAC verification with X-Hub-Signature-256 when GITHUB_WEBHOOK_SECRET is set
1 MiB request body limits on JSON mutation endpoints
HTTP security headers on API responses
server read/write/idle timeout limits
non-root Kubernetes pods for API and worker
read-only root filesystems for API and worker containers
dropped Linux capabilities and RuntimeDefault seccomp profiles
disabled service account token mounting for workloads that do not need Kubernetes API access
CI secret scan for obvious committed provider tokens
```

Local development can leave `GITHUB_WEBHOOK_SECRET` empty. Production webhook receivers should always set it.

API auth is enabled when any of these comma-separated token lists are configured:

```text
API_VIEWER_TOKENS=...
API_OPERATOR_TOKENS=...
API_ADMIN_TOKENS=...
```

Role hierarchy:

```text
viewer: read workflows, tasks, artifacts, events, and memory search
operator: viewer permissions plus memory writes and workspace analysis
admin: operator permissions plus audit log access
```

If no API tokens are configured, protected management endpoints remain open for local development only. Set tokens before exposing the API outside a trusted local network.

See [docs/production-readiness.md](docs/production-readiness.md) for the current
release-readiness checklist and known production gaps.

## LLM routing

The LLM gateway is provider-neutral. Agents request capabilities such as:

```text
architecture_reasoning
code_generation
code_review
documentation
embedding
```

The default provider is deterministic `fake`, so the MVP runs without external API keys:

```sh
LLM_PROVIDER=fake
```

Each agent uses a provider-specific default model. Set `LLM_MODEL_<AGENT>` to
override a model for one agent, for example `LLM_MODEL_ATLAS` or
`LLM_MODEL_NOVA`. `LLM_MODEL` is an optional shared fallback for agents without a
per-agent override. Embedding routes keep their provider-specific embedding model.

Provider adapters exist for:

- OpenAI
- Anthropic Claude
- Google Gemini

Real provider calls are enabled by selecting the provider and setting its API key:

```text
LLM_PROVIDER=openai
OPENAI_API_KEY=...
LLM_MODEL_ATLAS=gpt-5-mini
LLM_MODEL_NOVA=gpt-5-mini

LLM_PROVIDER=anthropic
ANTHROPIC_API_KEY=...

LLM_PROVIDER=google
GEMINI_API_KEY=...
```

OpenAI uses the Responses API for generation and Embeddings API for vectors. Anthropic uses the Messages API for generation. Gemini uses `generateContent` for generation and `embedContent` for vectors. If a configured provider fails, the router can fall back to the deterministic fake route configured for each capability.

## Tool Gateway

Agents do not call external systems directly. Repository operations go through the Tool Gateway, which enforces task-scoped permissions and records audit events.

Current GitHub tool names:

```text
github.read
github.create_branch
github.create_commit
github.open_pr
github.comment
```

Audit events are available locally at:

```sh
curl http://localhost:8080/audit/events
```

Swarm uses a GitHub App for repository access:

```text
GITHUB_APP_ID=123456
GITHUB_APP_INSTALLATION_ID=789012
GITHUB_APP_PRIVATE_KEY_FILE=/run/secrets/github-app-private-key.pem
GITHUB_API_BASE_URL=https://api.github.com
```

For Docker Compose, save the downloaded App private key as
`./secrets/github-app-private-key.pem` (or set `GITHUB_APP_PRIVATE_KEY_HOST_FILE`
to another host path). Compose mounts it read-only at the container path above.

The adapter signs a GitHub App JWT, exchanges it for a short-lived installation access token, caches the token until near expiry, and uses GitHub REST APIs for repository reads, branch creation, file commits, pull requests, issue reads, and issue comments. The same short-lived App token is supplied to Git only during private repository checkout.

## Memory

The MVP includes a scoped memory service for durable project knowledge, repository summaries, task summaries, review findings, and architecture decisions.

Create a memory:

```sh
curl -X POST http://localhost:8080/memory \
  -H 'Content-Type: application/json' \
  -d '{"project_id":"proj_local","scope":"project","type":"architecture_decision","content":"Use a modular monolith before extracting microservices."}'
```

Search memory:

```sh
curl 'http://localhost:8080/memory/search?project_id=proj_local&q=modular%20monolith'
```

The default local mode uses deterministic embeddings and the in-memory memory store. Durable semantic memory is available with Postgres and pgvector:

```text
MEMORY_DRIVER=postgres
```

When Postgres memory is enabled, records are stored in the `memories` table with both JSON embedding data and a pgvector `embedding_vector` column. Search requests embed the query and rank results by vector distance while preserving the same memory service contract and HTTP API.

## Permissions

Orion stamps each task with the permissions and allowed tools for the assigned agent. Agents do not decide their own access.

Examples:

```text
Atlas:    github.read, memory.read, memory.write, llm.invoke
Nova:     github.read, github.create_branch, github.create_commit, github.open_pr
Luna:     github.read, github.create_branch, github.create_commit
Sentinel: github.read, github.comment
Forge:    github.read, deployment.plan
Hermes:   github.read, github.create_branch, github.create_commit
```

The Tool Gateway enforces `allowed_tools` at invocation time and records an audit event for both permitted and denied operations.

## Workflow events

Workflow and task lifecycle events are persisted to the store.

Inspect workflow events:

```sh
curl http://localhost:8080/workflows/{workflow_id}/events
```

Inspect task events:

```sh
curl http://localhost:8080/tasks/{task_id}/events
```

Current lifecycle event types include:

```text
workflow.created
workflow.succeeded
workflow.failed
task.created
task.queued
task.started
task.succeeded
task.failed
task.retry_scheduled
task.dead_lettered
```

## Retry and failure handling

Workers increment `attempt_count` every time a task starts. Failed tasks are retried until `max_attempts` is reached.

Current retry behavior:

```text
task running
→ agent/tool failure
→ task.retry_scheduled event
→ task requeued
→ retries exhausted
→ task.dead_lettered
→ workflow.failed
```

The platform records `retry_after` using exponential backoff. A scheduler scans retry-scheduled tasks and requeues only tasks whose retry time is due.

## Agent runs and artifacts

Every task execution creates an agent run record. Successful tasks also persist generated artifacts separately from the task output JSON.

Inspect task runs:

```sh
curl http://localhost:8080/tasks/{task_id}/runs
```

Inspect task artifacts:

```sh
curl http://localhost:8080/tasks/{task_id}/artifacts
```

Inspect workflow artifacts:

```sh
curl http://localhost:8080/workflows/{workflow_id}/artifacts
```

## Repository workspaces

The repository workspace engine provides a safe local checkout boundary for agents.

Configuration:

```text
WORKSPACE_ROOT=.workspaces
```

Capabilities:

```text
clone repository into workflow-scoped workspace
create/switch branch
read files with path escape protection
write files with path escape protection
inspect git status
inspect git diff
commit all changes
run bounded commands from workspace root
```

Agents should use the workspace engine for repository inspection and modification. Direct filesystem writes outside the workflow workspace are not allowed by this abstraction.

When a GitHub issue workflow includes repository context, Orion stamps every task with the same `workspace_id` (`workflow.ID`) and a review `base_ref` (`origin/HEAD` by default, or the event-provided value). Atlas, Nova, Luna, Sentinel, Forge, and Hermes then reuse that checkout instead of cloning separate copies. The workspace manager serializes access per workflow, so multiple workers cannot mutate or inspect the same workflow checkout at the same time. This lets the workflow build up one branch across agent handoffs while preserving Orion as the only coordinator.

Analyze a repository workspace:

```sh
curl -X POST http://localhost:8080/workspaces/analyze \
  -H 'Content-Type: application/json' \
  -d '{"workflow_id":"wf_local","repository":"/path/to/local/git/repo","branch":"agent/wf_local/change"}'
```

The analyzer returns:

```text
file count
total bytes
language counts
directory list
important file summaries and samples
```

Atlas consumes this repository context automatically when an architecture task includes:

```json
{
  "repository": "/path/to/local/git/repo",
  "branch": "agent/wf_local/change"
}
```

Nova can perform a deterministic MVP repository edit when task input includes repository context:

```json
{
  "repository": "/path/to/local/git/repo",
  "branch": "agent/wf_local/change",
  "target_file": "docs/result.md",
  "content": "# Result\n\nImplemented by Nova.\n"
}
```

Nova writes inside a workflow-scoped workspace, captures a diff artifact, runs `go test ./...` when a `go.mod` file is present, and commits the workspace changes.

When Nova receives GitHub repository identity (`repository_full_name`, or `github_owner` plus `github_repository`, or a parseable GitHub clone URL) and its task allows `github.create_branch`, `github.create_commit`, and `github.open_pr`, it publishes the change through the Tool Gateway using the installed GitHub App. Branch, commit, and pull request operations are audited. Successful publishing adds a `pull_request` output and artifact.

Sentinel can perform a deterministic MVP review when task input includes repository context:

```json
{
  "repository": "/path/to/local/git/repo",
  "branch": "agent/wf_local/change",
  "base_ref": "HEAD~1"
}
```

Sentinel reviews the diff, runs `go test ./...` when a `go.mod` file is present, flags common risks such as secret-like content, and emits a `code_review` artifact.

Hermes can perform a deterministic MVP documentation update when task input includes repository context:

```json
{
  "repository": "/path/to/local/git/repo",
  "branch": "agent/wf_local/change",
  "docs_file": "docs/updates.md",
  "docs_content": "## Change\n\nDocumented by Hermes.\n"
}
```

Hermes writes documentation inside a workflow-scoped workspace, captures a documentation diff artifact, and commits the workspace changes.

Forge can perform a deterministic MVP deployment readiness review when task input includes repository context:

```json
{
  "repository": "/path/to/local/git/repo",
  "branch": "agent/wf_local/change"
}
```

Forge inspects Docker, Kubernetes, Terraform, and GitHub Actions files, runs `go test ./...` when a `go.mod` file is present, flags deployment-readiness gaps, and emits a `deployment_readiness` artifact.

Luna can perform a deterministic MVP frontend update when task input includes repository context:

```json
{
  "repository": "/path/to/local/git/repo",
  "branch": "agent/wf_local/change",
  "ui_file": "frontend/components/BillingWebhookPanel.tsx",
  "ui_content": "export function BillingWebhookPanel() { return <div>Billing webhook status</div>; }\n"
}
```

Luna writes frontend/UI files inside a workflow-scoped workspace, runs `npm test` or `npm run build` when package scripts exist, captures a frontend diff artifact, and commits the workspace changes.

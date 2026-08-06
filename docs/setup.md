# Setup and local development

This guide covers a clean local setup and the durable deployment paths.

## Prerequisites

- Go 1.22 or later
- Git
- curl for the examples
- Docker Engine and Compose for durable local development
- kubectl and an existing cluster for Kubernetes deployment
- Terraform 1.6+ for the Terraform deployment scaffold

Node.js is not required by Swarm itself. Luna may run a target repository's npm
test or npm run build when those scripts exist.

## Fast local mode

This mode needs no Postgres, Redis, or provider credentials. GitHub App
credentials are required when a workflow accesses a real repository. Run the
API, worker, and retry scheduler in one process:

~~~
go test ./...

STORE_DRIVER=memory \
QUEUE_DRIVER=memory \
MEMORY_DRIVER=memory \
LLM_PROVIDER=fake \
RUN_EMBEDDED_WORKER=true \
PORT=:8080 \
go run ./apps/api/cmd
~~~

In another terminal:

~~~
curl http://localhost:8080/healthz

curl -X POST http://localhost:8080/mock/github/issues/opened \
  -H 'Content-Type: application/json' \
  -d '{"project_id":"proj_local","issue_number":1,"title":"Add billing webhook handler","body":"Validate signatures and process events idempotently."}'
~~~

Open http://localhost:8080/dashboard/ to inspect workflows. This mode is
ephemeral: data disappears when the process stops.

## Durable Docker Compose mode

Compose runs Postgres/pgvector, Redis, migrations, and the API. The API uses its
embedded worker, so no separate worker process is needed.

~~~
cp .env.example .env
docker compose up -d --build
docker compose ps
curl http://localhost:8080/healthz
~~~

For the production-shaped local topology, run a separate Redis-backed worker:

~~~
RUN_EMBEDDED_WORKER=false docker compose --profile separate-worker up -d --build
docker compose --profile separate-worker ps
~~~

The API receives webhooks and publishes task IDs to Redis; the worker consumes
those IDs and runs the dependency-aware agent workflow.

### GitHub App private key

Use the file-based GitHub App key configuration. Download the private key from
the GitHub App settings, save it as `./secrets/github-app-private-key.pem`, and
keep it out of version control. Compose mounts that host file read-only at
`/run/secrets/github-app-private-key.pem` and sets
`GITHUB_APP_PRIVATE_KEY_FILE` to that container path. Set
`GITHUB_APP_PRIVATE_KEY_HOST_FILE` if you store the key elsewhere.

Compose waits for the migration service before starting the API. Useful commands:

~~~
docker compose logs -f api
docker compose down
docker compose down -v  # also removes the local Postgres volume
~~~

Use down -v only when deleting local database data is intentional.

### Host-launched API with Compose dependencies

The Compose service URLs in .env.example (postgres and redis) work inside
containers. A process running on the host must use the published ports:

~~~
cp .env.example .env
docker compose up -d postgres redis
docker compose run --rm migrate

STORE_DRIVER=postgres \
QUEUE_DRIVER=redis \
MEMORY_DRIVER=postgres \
DATABASE_URL='postgres://agent_platform:agent_platform@localhost:15432/agent_platform?sslmode=disable' \
REDIS_URL='redis://localhost:16379/0' \
RUN_EMBEDDED_WORKER=true \
go run ./apps/api/cmd
~~~

### Separate API and worker

Set RUN_EMBEDDED_WORKER=false for the API and start the worker in another
terminal. Both processes must use the same Postgres and Redis URLs. For host
processes using the Compose dependencies:

~~~
STORE_DRIVER=postgres QUEUE_DRIVER=redis MEMORY_DRIVER=postgres \
DATABASE_URL='postgres://agent_platform:agent_platform@localhost:15432/agent_platform?sslmode=disable' \
REDIS_URL='redis://localhost:16379/0' \
RUN_EMBEDDED_WORKER=false go run ./apps/api/cmd
~~~

~~~
STORE_DRIVER=postgres QUEUE_DRIVER=redis MEMORY_DRIVER=postgres \
DATABASE_URL='postgres://agent_platform:agent_platform@localhost:15432/agent_platform?sslmode=disable' \
REDIS_URL='redis://localhost:16379/0' \
go run ./apps/worker/cmd
~~~

## Configuration

The application loads .env automatically when present. Explicit process
environment variables take precedence.

| Variable | Values/default | Purpose |
|---|---|---|
| PORT | :8080 | HTTP listen address |
| STORE_DRIVER | memory, postgres | Workflow/task/event/artifact store |
| QUEUE_DRIVER | memory, redis | Task queue |
| MEMORY_DRIVER | memory, postgres | Scoped memory store |
| DATABASE_URL | local Postgres URL | Store, memory, and migrations |
| REDIS_URL | local Redis URL | Redis queue |
| RUN_EMBEDDED_WORKER | true | Embed worker and retry scheduler in API |
| LLM_PROVIDER | fake | openai, anthropic, or google are available |
| LLM_MODEL | empty | Shared fallback model for agents without a per-agent override |
| LLM_MODEL_<AGENT> | empty | Optional per-agent model override, e.g. LLM_MODEL_ATLAS |
| WORKSPACE_ROOT | .workspaces | Workflow checkout root |
| API_VIEWER_TOKENS | empty | Read-only bearer tokens |
| API_OPERATOR_TOKENS | empty | Viewer plus memory/workspace writes |
| API_ADMIN_TOKENS | empty | Operator plus audit access |
| GITHUB_WEBHOOK_SECRET | empty | HMAC verification for issue intake |

For live GitHub App webhooks, expose `POST /webhooks/github` at a public HTTPS URL,
subscribe the App to the `Issues` event, install it on the repositories to monitor,
and set `GITHUB_WEBHOOK_SECRET` to the App webhook secret. The endpoint is
repository-agnostic and handles `action: opened` deliveries.

Provider credentials are optional. For example:

~~~
LLM_PROVIDER=openai OPENAI_API_KEY=... go run ./apps/api/cmd
~~~

The implementation agents use the selected LLM route to generate structured file
changes. Fake fallback responses are rejected when they do not contain valid file
changes.

## Authentication

With no API token variables configured, protected endpoints are intentionally open
for local development. To test roles:

~~~
API_VIEWER_TOKENS=viewer-token \
API_OPERATOR_TOKENS=operator-token \
API_ADMIN_TOKENS=admin-token \
go run ./apps/api/cmd
~~~

~~~
curl -H 'Authorization: Bearer viewer-token' http://localhost:8080/operations
~~~

Never expose an unconfigured API outside a trusted local network.

## Troubleshooting

If the API cannot connect to dependencies, check whether it runs inside Compose
(postgres:5432, redis:6379) or on the host (localhost:15432, localhost:16379).

If tables or pgvector are missing, rerun:

~~~
docker compose run --rm migrate
~~~

If a workflow remains queued, confirm that either the API has
RUN_EMBEDDED_WORKER=true or go run ./apps/worker/cmd is running with the same
durable configuration.

# API reference

The API listens on PORT (default :8080) and returns JSON for management and
workflow endpoints.

## Authentication

/healthz, dashboard assets, and issue intake do not use management-role auth.
Other management endpoints are open only while all API token lists are empty.
Once any token list is configured, send Authorization: Bearer <token>.

| Role | Access |
|---|---|
| viewer | Operations, workflows, tasks, events, runs, artifacts, memory search |
| operator | Viewer access plus memory writes and workspace analysis |
| admin | Operator access plus audit events |

## Routes

| Method | Route | Role | Purpose |
|---|---|---|---|
| GET | /healthz | none | Driver and process health summary |
| GET | /dashboard/ | none | Static operations dashboard |
| POST | /mock/github/issues/opened | webhook | Create an issue workflow |
| GET | /operations | viewer | Recent workflows and task counts |
| GET | /workflows/{id} | viewer | Workflow and tasks |
| GET | /workflows/{id}/events | viewer | Workflow lifecycle events |
| GET | /workflows/{id}/artifacts | viewer | Workflow artifacts |
| GET | /tasks/{id} | viewer | Task details and output |
| GET | /tasks/{id}/events | viewer | Task lifecycle events |
| GET | /tasks/{id}/runs | viewer | Agent runs |
| GET | /tasks/{id}/artifacts | viewer | Task artifacts |
| GET | /memory/search | viewer | Scoped memory search |
| POST | /memory | operator | Store a memory record |
| POST | /workspaces/analyze | operator | Clone and analyze a repository |
| GET | /audit/events | admin | Tool Gateway audit events |

## Issue intake

~~~
curl -X POST http://localhost:8080/mock/github/issues/opened \
  -H 'Content-Type: application/json' \
  -d '{"project_id":"proj_local","issue_number":42,"title":"Add billing webhook handler","body":"Validate signatures and process events idempotently."}'
~~~

The payload also accepts repository, repository_id, repository_full_name,
github_owner, github_repository, branch, base_ref, url, target_file, content,
docs_file, docs_content, ui_file, and ui_content.

When GITHUB_WEBHOOK_SECRET is set, send a GitHub-compatible
X-Hub-Signature-256: sha256=<hex digest> header. An empty secret disables this
check for local development.

## Memory

~~~
curl -X POST http://localhost:8080/memory \
  -H 'Content-Type: application/json' \
  -d '{"project_id":"proj_local","scope":"project","type":"architecture_decision","content":"Keep a modular monolith before extracting services."}'

curl 'http://localhost:8080/memory/search?project_id=proj_local&q=modular%20monolith'
~~~

## Workspace analysis

~~~
curl -X POST http://localhost:8080/workspaces/analyze \
  -H 'Content-Type: application/json' \
  -d '{"workflow_id":"wf_local","repository":"/path/to/local/git/repo","branch":"agent/wf_local/change"}'
~~~

The response includes a workflow-scoped checkout and file, byte, language,
directory, and important-file summaries.

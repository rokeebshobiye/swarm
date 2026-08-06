# Issue to Pull Request workflow

This workflow turns a GitHub `issues` webhook with `action: opened` into an audited,
dependency-aware implementation run. The webhook endpoint is repository-agnostic;
it accepts deliveries for any repository where the GitHub App is installed.

## Workflow graph

~~~
                 Atlas
                   |
             +-----+-----+
             |           |
           Nova        Luna
             |           |
             +-----+-----+
                   |
                Sentinel
                /       \
             Forge     Hermes
~~~

Orion creates all six tasks but queues only Atlas initially. The worker queues a
task when every dependency has succeeded.

## Configure the live webhook

Set the GitHub App webhook URL to:

~~~
https://your-public-host/webhooks/github
~~~

Install the App on all repositories that should be monitored and set the same
secret in `GITHUB_WEBHOOK_SECRET`. Subscribe the App to the `Issues` event.

GitHub cannot deliver directly to `localhost`; use a public HTTPS deployment or a
development tunnel such as Cloudflare Tunnel or ngrok.

## Local/mock workflow

~~~
curl -X POST http://localhost:8080/mock/github/issues/opened \
  -H 'Content-Type: application/json' \
  -d '{
    "project_id":"proj_local",
    "repository":"/path/to/local/git/repo",
    "branch":"agent/wf_local/change",
    "base_ref":"origin/HEAD",
    "issue_number":42,
    "title":"Add billing webhook handler",
    "body":"Validate signatures and process events idempotently."
  }'
~~~

Required issue fields are issue_number, title, and body. project_id defaults to
default. Repository context is optional; when present, repository is cloned into
a workflow-scoped checkout and reused by agents.

## Task responsibilities

| Stage | Agent | Output |
|---|---|---|
| 1 | Atlas | Architecture analysis and implementation plan |
| 2a | Nova | Backend change, tests, commit, optional pull request |
| 2b | Luna | Frontend change, tests/build, commit when applicable |
| 3 | Sentinel | Review artifact, tests, findings, decision |
| 4a | Forge | Deployment-readiness artifact and findings |
| 4b | Hermes | Documentation change and artifact |

The deterministic implementation is conservative. Nova, Luna, and Hermes write files
only when their task input contains the relevant file/content fields. Sentinel and
Forge inspect repository context and produce structured artifacts.

## Repository context

Useful optional fields include:

~~~
{
  "repository": "/path/to/local/git/repo",
  "branch": "agent/wf_local/change",
  "base_ref": "HEAD~1",
  "target_file": "docs/result.md",
  "content": "# Result\n\nImplemented by Nova.\n",
  "docs_file": "docs/updates.md",
  "docs_content": "## Change\n\nDocumented by Hermes.\n",
  "ui_file": "frontend/components/Panel.tsx",
  "ui_content": "export function Panel() { return <div />; }\n"
}
~~~

All tasks share the workflow workspace. The manager serializes access, prevents
path escape, runs bounded commands, and reuses the checkout across handoffs.

For GitHub publication, provide repository_full_name, or github_owner plus
github_repository, and grant the task the relevant Tool Gateway permissions. The
fake client records deterministic operations; the GitHub App client performs real
REST operations when configured.

## Observe progress

Use IDs from the intake response:

~~~
curl http://localhost:8080/workflows/<workflow_id>
curl http://localhost:8080/workflows/<workflow_id>/events
curl http://localhost:8080/workflows/<workflow_id>/artifacts

curl http://localhost:8080/tasks/<task_id>
curl http://localhost:8080/tasks/<task_id>/events
curl http://localhost:8080/tasks/<task_id>/runs
curl http://localhost:8080/tasks/<task_id>/artifacts
~~~

## Failure and retry behavior

A failed attempt records the error and agent run, emits task.retry_scheduled, and
is requeued after exponential backoff. Once attempts are exhausted, the task is
dead-lettered and the workflow fails. Successful tasks emit task.succeeded and
all-successful workflows emit workflow.succeeded.

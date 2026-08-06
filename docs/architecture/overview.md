# Architecture overview

Swarm is a Go modular monolith with separate API, worker, and migration entry
points. Orion is the sole workflow coordinator. Specialist agents return
structured results; they do not assign work or bypass task permissions.

## Runtime topology

~~~
HTTP clients -> API + dashboard -> Orion intake
                                  |
                           Store + task Queue
                                  |
                         Worker + retry scheduler
                                  |
                            Agent registry
             Atlas Nova Luna Sentinel Forge Hermes
                    |       |       |
              Workspace  Tool Gateway  Memory
                    |       |       |
                 Git        GitHub    Postgres/pgvector
~~~

In local mode, Store, Queue, and Memory are in-process. In durable mode, Postgres
stores workflow data and memory, while Redis delivers tasks.

## Request and execution flow

1. The API accepts an issue event and passes it to Orion.
2. Orion creates a workflow, six tasks, dependency edges, and lifecycle events.
3. Atlas is queued first. Nova and Luna become eligible after Atlas succeeds.
4. Sentinel waits for both implementation tasks.
5. Forge and Hermes wait for Sentinel.
6. The worker records an agent run, executes the agent, stores artifacts, emits
   events, and queues newly-ready tasks.
7. All successful tasks mark the workflow successful. A failed task retries until
   max_attempts, then becomes dead-lettered and fails the workflow.

## Package boundaries

| Area | Responsibility |
|---|---|
| internal/api | HTTP routes, auth, limits, dashboard serving |
| internal/orion | Intake, task creation, dependencies, permissions |
| internal/runtime | Queue consumption, execution lifecycle, retries |
| internal/agents | Runtime registry and agent implementations |
| internal/platform/store | Memory and PostgreSQL domain stores |
| internal/platform/queue | Memory and Redis queues |
| internal/tools | Permission checks and audit records |
| internal/workspace | Workflow checkouts, path safety, bounded commands |
| packages/agent-sdk | Shared task/result/artifact contracts and bundles |
| packages/llm | Provider-neutral routing and adapters |
| packages/memory | Memory contract, embeddings, and stores |
| packages/github-client | Fake and GitHub App repository clients |

## Persistence

The first migration creates projects, repositories, workflows, tasks, task
dependencies, events, artifacts, agent runs, tool invocations, and memories.
Migrations are embedded in the migrate binary and protected by PostgreSQL advisory
locking plus version/checksum records.

## Security boundaries

- API role middleware protects management endpoints.
- Orion stamps tasks with permissions and allowed tools.
- The Tool Gateway rechecks allowed tools and audits permitted and denied calls.
- Workspace paths are resolved inside workflow checkouts and reject escape attempts.
- Kubernetes API and worker pods run non-root with read-only filesystems.

## Current status

The deterministic Go agents are the active execution path. LLM adapters and
instruction bundles are loaded and available for a future provider-backed path,
but current agent runs do not invoke the LLM router. The live GitHub webhook
endpoint normalizes signed issues deliveries for any repository where the App
is installed; durable replay protection and public deployment remain operational
hardening work.

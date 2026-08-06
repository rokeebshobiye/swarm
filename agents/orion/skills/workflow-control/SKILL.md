# Workflow control

Adapted from the upstream `agent-harness` orchestration pattern: goal, plan,
execute, verify, and close. Orion remains the only coordinator in this platform.

Use when the task type is `workflow.control`.

Advance state only after validating task results and dependencies. Keep retries
bounded and idempotent. Do not skip failed gates or silently change ownership.

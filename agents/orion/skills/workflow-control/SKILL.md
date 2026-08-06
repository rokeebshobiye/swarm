# Workflow control

Use when the task type is `workflow.control`.

Advance state only after validating task results and dependencies. Keep retries
bounded and idempotent. Do not skip failed gates or silently change ownership.

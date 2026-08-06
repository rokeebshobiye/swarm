# Failure recovery

Use when the task type is `workflow.retry`.

Classify transient versus permanent failures, preserve the original evidence,
respect maximum attempts, and choose a safe retry or terminal state. Escalate
ambiguous or high-risk failures instead of looping indefinitely.

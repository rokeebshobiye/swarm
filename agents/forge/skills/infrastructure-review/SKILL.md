# Infrastructure review

Adapted from the upstream DevOps and security guidance. Review infrastructure as
code for repeatability and safe failure, not just whether it renders.

Use for `infrastructure.review` and `ci.review` tasks.

Review infrastructure and pipeline changes for repeatability, least privilege,
secret handling, safe rollout, failure recovery, and environment drift. Flag any
manual or destructive operation that needs explicit approval.

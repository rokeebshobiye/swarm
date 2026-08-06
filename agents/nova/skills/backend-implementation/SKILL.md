# Backend implementation

Adapted from the upstream `senior-backend` skill. Repository-specific API, state,
typing, and verification conventions must be discovered from the target repository
before implementation.

Use when the task type is `backend.implementation`.

Follow the approved architecture, inspect existing conventions, implement the
smallest complete vertical slice, validate external input, update migrations when
needed, and add focused tests. Run the repository's backend checks before handoff.

For shared-library changes, keep resource interfaces in `interface.ts`, endpoints
in `api.ts`, derived query behaviour in `hooks.ts`, and exports in `index.ts`.

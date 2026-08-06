# Architecture analysis

Adapted from the upstream `senior-architect` skill in
`alirezarezvani/claude-skills`, aligned to the Nextdoor Foodie shared-library and
Expo app boundaries.

Use when the task type is `architecture.analysis`.

1. Restate the requirement and identify explicit acceptance criteria.
2. Inspect repository structure, runtime boundaries, data flows, and existing tests.
3. Identify affected modules, dependencies, compatibility constraints, and risks.
4. Separate facts observed in the repository from design recommendations.
5. Treat the repository's existing conventions as the primary style reference and
   call out when a proposed boundary intentionally differs from them.
6. Produce an architecture summary and decision points for Orion.

Do not write repository files. The output must include evidence, affected modules,
open questions, and recommended follow-up tasks.

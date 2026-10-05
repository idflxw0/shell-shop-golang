# Docs

Reference documentation and the task backlog for the CLI e-commerce project.

## Reference docs (read in order)

| File | Contents |
|---|---|
| [01-overview.md](01-overview.md) | What the project is, the points map, glossary |
| [02-decisions.md](02-decisions.md) | Every locked decision + **the 2 open blockers** |
| [03-architecture.md](03-architecture.md) | Module layout, allowed/forbidden, request flow, auth model |
| [04-domain-model.md](04-domain-model.md) | Entities, money/TVA, business ids, order snapshot, status state machine |
| [05-api-contract.md](05-api-contract.md) | Endpoint list with request/response JSON |
| [06-database-schema.md](06-database-schema.md) | Tables, constraints, indexes, migration runner |
| [07-team-and-delivery.md](07-team-and-delivery.md) | 2-person split, schedule, git hygiene, ZIP delivery, demo script |

## Tasks

`tasks/NN-*.md`, **numbered by priority = build order**. Each file has: goal, dependencies, owner, scope checklist, "done when" acceptance criteria, and gotchas.

Start at [tasks/01-repo-skeleton.md](tasks/01-repo-skeleton.md) and work down. Tasks 01–03 are setup; from Task 04 on, Dev A and Dev B run in parallel.

## Open blockers (awaiting teacher)

1. **DB driver** — is `jackc/pgx/v5` OK as a `database/sql` driver? (fallback: `lib/pq`)
2. **Email** — OK to call Resend's REST API from `net/http`, or must email be fully mocked?

Full text and impact in [02-decisions.md](02-decisions.md#blockers--awaiting-teacher). We proceed on documented assumptions until answered; only **Task 06** is hard-blocked.

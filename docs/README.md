# Docs

Reference documentation and the task backlog for the CLI e-commerce project.

## Reference docs (read in order)

| File | Contents |
|---|---|
| [01-overview.md](01-overview.md) | What the project is, the points map, glossary |
| [02-decisions.md](02-decisions.md) | Every locked decision + the teacher's answers |
| [03-architecture.md](03-architecture.md) | Module layout, allowed/forbidden, request flow, auth model |
| [04-domain-model.md](04-domain-model.md) | Entities, money/TVA, business ids, order snapshot, status state machine |
| [05-api-contract.md](05-api-contract.md) | Endpoint list with request/response JSON |
| [06-database-schema.md](06-database-schema.md) | Tables, constraints, indexes, migration runner |
| [07-team-and-delivery.md](07-team-and-delivery.md) | 2-person split, schedule, git hygiene, ZIP delivery, demo script |
| [08-deployment.md](08-deployment.md) | Live deployment on a VPS behind Traefik (SSH ports, HTTPS API, protected Mailpit) |

## Tasks

`tasks/NN-*.md`, **numbered by priority = build order**. Each file has: goal, dependencies, owner, scope checklist, "done when" acceptance criteria, and gotchas.

Start at [tasks/01-repo-skeleton.md](tasks/01-repo-skeleton.md) and work down. Tasks 01–03 are setup; from [Task 04](tasks/04-auth-schema-hashing-sessions.md) on, Dev A and Dev B run in parallel.

| # | Task | Owner |
|---|---|---|
| [01](tasks/01-repo-skeleton.md) | Repo skeleton & Go module | Both |
| [02](tasks/02-docker-infrastructure.md) | Docker infrastructure | Dev B |
| [03](tasks/03-app-bootstrap.md) | App bootstrap (config, DB, migrations, health) | Dev A |
| [04](tasks/04-auth-schema-hashing-sessions.md) | Auth: schema, password hashing, sessions | Dev B (schema/repos) + Dev A (crypto) |
| [05](tasks/05-register-login-logout.md) | Register / login / logout endpoints | Dev A |
| [06](tasks/06-mailer-abstraction.md) | Mailer abstraction | Dev B |
| [07](tasks/07-confirmation-and-reset-flows.md) | Email confirmation + password reset flows | Dev A |
| [08](tasks/08-role-middleware-and-seed.md) | Role middleware & seed-admin command | Dev B |
| [09](tasks/09-business-id-generator.md) | Business-id generator | Dev B |
| [10](tasks/10-catalog-cart-schema-repos.md) | Catalog & cart: schema & repos | Dev B |
| [11](tasks/11-product-endpoints.md) | Product endpoints (admin add + search) | Dev A |
| [12](tasks/12-cart-endpoints.md) | Cart endpoints | Dev A |
| [13](tasks/13-orders-schema-repos-state-machine.md) | Orders: schema, repos, status state machine | Dev B (schema/repos) + Dev A (state machine) |
| [14](tasks/14-payment-and-order-creation.md) | Payment: card validation + order creation | Dev A |
| [15](tasks/15-order-endpoints-client-and-admin.md) | Order endpoints: client view + admin management | Dev A |
| [16](tasks/16-admin-user-management.md) | Admin user management | Dev A |
| [17](tasks/17-api-client-package.md) | API client package | Both (design together) |
| [18](tasks/18-client-tui.md) | Client TUI | Dev A |
| [19](tasks/19-admin-tui.md) | Admin TUI | Dev B |
| [20](tasks/20-ssh-interface.md) | SSH interface via wish | Both |
| [21](tasks/21-tests-polish-delivery.md) | Tests, polish, seed, README, ZIP | Both |

## Teacher answers

1. **DB driver** — `pgx` is allowed (via `database/sql`). SQL drivers, `golang.org/x/crypto` and a JWT library are also allowed.
2. **Email** — Mailpit in dev and prod, with the prod web UI on a subdomain. No Resend.

Details in [02-decisions.md](02-decisions.md#teacher-answers-2026-10-05). Nothing is blocked any more.

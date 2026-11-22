# Task 11 — Product endpoints (admin add + search)

**Priority:** 11 · **Owner:** Dev A · **Block:** 2 · **Status:** done
**Blocked by:** [Task 10](10-catalog-cart-schema-repos.md), [Task 08](08-role-middleware-and-seed.md)

## Goal
Create products (admin) and search them (any user).

## Depends on
- [Task 10](10-catalog-cart-schema-repos.md) (repos), [Task 08](08-role-middleware-and-seed.md) (requireAdmin)

## Scope
- [x] `POST /admin/products` (admin) `{name, description, category, price_ht_cents}` → validate (`name` non-empty, `price_ht_cents >= 0`) → generate `PDT-` id with retry → `201 Product` — `CatalogService.Create` validates (trimmed name required and ≤ 200 chars, category ≤ 100, description ≤ 2000, `0 ≤ price_ht_cents ≤ 1,000,000,000`); the repository generates the `PDT-` id with retry; admin-only via `RequireAuth(RequireAdmin(...))` ✅ 2026-11-22
- [x] `GET /products/{business_id}` (user) → `200 Product` / `404` — the id is normalised to upper case, so `pdt-…` also works; unknown id → `404` ✅ 2026-11-22
- [x] `GET /products/search` (user) `?q=&category=&min_price=&max_price=` → see semantics in [05-api-contract.md](../05-api-contract.md); return `{products: [...]}` (cap at e.g. 100, no pagination needed) — `min_price`/`max_price` must be integers (`400` otherwise) and `min ≤ max`; the result is always `{"products": [...]}` with `[]` when empty; capped at 200 (the doc said ~100) and ordered by name ✅ 2026-11-22
- [x] Search SQL: `ILIKE '%'||$q||'%'` across name/description/category, `OR` numeric match on `price_ht_cents`/`price_ttc_cents` when `q` parses as int; `AND` the optional filters — built in `ProductRepo.Search` (numbered placeholders; the numeric `q` is parsed once in Go; `%`/`_` in the text are escaped so they are literal) ✅ 2026-11-22

## Done when
- curl adds a product as admin; as client → `403` ✅ verified live
- Search finds it by a name fragment, by category, by description word, and by its exact prix TTC (in cents) ✅ verified live
- `min_price`/`max_price` narrow correctly ✅ verified live

## Notes / gotchas
- Parse `q` as int **once** in Go; pass a nullable `qNum` param to SQL rather than doing string→int in SQL.
- Empty `q` with only filters is valid (returns filtered list).
- Keep the response shape identical to [05-api-contract.md](../05-api-contract.md) so `apiclient` ([Task 17](17-api-client-package.md)) matches.

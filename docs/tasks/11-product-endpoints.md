# Task 11 — Product endpoints (admin add + search)

**Priority:** 11 · **Owner:** Dev A · **Block:** 2 · **Status:** not started
**Blocked by:** [Task 10](10-catalog-cart-schema-repos.md), [Task 08](08-role-middleware-and-seed.md)

## Goal
Create products (admin) and search them (any user).

## Depends on
- [Task 10](10-catalog-cart-schema-repos.md) (repos), [Task 08](08-role-middleware-and-seed.md) (requireAdmin)

## Scope
- [ ] `POST /admin/products` (admin) `{name, description, category, price_ht_cents}` → validate (`name` non-empty, `price_ht_cents >= 0`) → generate `PDT-` id with retry → `201 Product`
- [ ] `GET /products/{business_id}` (user) → `200 Product` / `404`
- [ ] `GET /products/search` (user) `?q=&category=&min_price=&max_price=` → see semantics in [05-api-contract.md](../05-api-contract.md); return `{products: [...]}` (cap at e.g. 100, no pagination needed)
- [ ] Search SQL: `ILIKE '%'||$q||'%'` across name/description/category, `OR` numeric match on `price_ht_cents`/`price_ttc_cents` when `q` parses as int; `AND` the optional filters

## Done when
- curl adds a product as admin; as client → `403`
- Search finds it by a name fragment, by category, by description word, and by its exact prix TTC (in cents)
- `min_price`/`max_price` narrow correctly

## Notes / gotchas
- Parse `q` as int **once** in Go; pass a nullable `qNum` param to SQL rather than doing string→int in SQL.
- Empty `q` with only filters is valid (returns filtered list).
- Keep the response shape identical to [05-api-contract.md](../05-api-contract.md) so `apiclient` ([Task 17](17-api-client-package.md)) matches.

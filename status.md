# Status

## Current: move the backend from Laravel PHP to Go (Goravel)

Only the backend language changes. URLs, route names, React pages, page builder JSON, database schema, prices and checkout flow stay the same. The site is not live yet.

Base branch: `main` (no staging or production branch). One feature branch and one PR per phase.

| Phase | Scope | State |
|---|---|---|
| 0 | Save the add-ons, Buy Now, pickup and product page work | PR open |
| 1 | Prove Goravel on one real page, measure PHP vs Go | Next |
| 2 | Foundation: config, models, auth, roles, validation, parity tool | |
| 3 | Catalogue, media, CMS, page builder | |
| 4 | Pricing, tax, stock, coupons, shipping, add-ons, cart | |
| 5 | Checkout, orders, payments, refunds, emails | |
| 6 | Dashboard, users, settings, account, reviews, search, sitemap | |
| 7 | High traffic: caching, SSR workers, load test | |
| 8 | Packaging, final checks, cutover. PHP removed only after approval | |

## Baseline

Pest 554 passed. Vitest 157 passed. tsc, ESLint, Pint and PHPStan clean.

## Decisions

- Go code lives in `server/`, because `app/Http` and `app/http` collide on macOS.
- MySQL and SQLite both stay supported. Session, cache and queue drivers stay selectable by env.
- `COMMERCE_ADDONS_ENABLED` and `COMMERCE_BUY_NOW_ENABLED` stay off by default.

## Open questions

- Load target: 50,000 users at the same time, or per day?
- Checkout shows no shipping methods until the customer edits State or Country (`resources/js/Pages/Storefront/Checkout.tsx`, the effect that calls `fetchMethods`). Older than this work. Fix it?

## Key paths

- PHP domain code: `app/Domain/*`
- Order placement: `app/Domain/Orders/Services/OrderPlacementService.php`
- Shared Inertia props: `app/Http/Middleware/HandleInertiaRequests.php`
- Phase 0 screenshots: `docs/proof/phase-0/`

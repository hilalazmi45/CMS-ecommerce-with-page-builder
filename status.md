# Status

## Current: move the backend from Laravel PHP to Go (Goravel)

Only the backend language changes. URLs, route names, React pages, page builder JSON, database schema, prices and checkout flow stay the same. The site is not live yet.

Base branch: `main` (no staging or production branch). One feature branch and one PR per phase.

| Phase | Scope | State |
|---|---|---|
| 0 | Save the add-ons, Buy Now, pickup and product page work | Merged |
| 1 | Prove Goravel on one real page, measure PHP vs Go | Merged. Numbers in `status-archive.md` |
| 2 | Foundation: config, models, auth, roles, validation, parity tool | In progress on `feature/go-phase-2` |
| 3 | Catalogue, media, CMS, page builder | |
| 4 | Pricing, tax, stock, coupons, shipping, add-ons, cart | |
| 5 | Checkout, orders, payments, refunds, emails | |
| 6 | Dashboard, users, settings, account, reviews, search, sitemap | |
| 7 | High traffic: caching, SSR workers, load test | |
| 8 | Packaging, final checks, cutover. PHP removed only after approval | |

## Baseline

Pest 554 passed. Vitest 157 passed. tsc, ESLint, Pint and PHPStan clean.

## Phase 2 to do

- `auth` and `wishlist` props are fixed to a guest. A cart with a coupon returns an error until Phase 4.
- `distinct` marks only the second duplicate in a list; Laravel marks both.
- The session driver's insert is MySQL only. SQLite needs its own form.
- Write new password hashes with the `$2y$` prefix, or Laravel refuses them on rollback.
- HTTP tests against a real test database. Phase 1 checked these by script.
- `ssr.tsx` and `tsconfig.json` still import Ziggy from `vendor/`. Switch before PHP is removed.

## Run it

`server/.env` from `server/.env.example`, then `npm run build`, `node bootstrap/ssr/ssr.js`, and `go run -C server .` (port 8127). Load test: `go run ./tools/loadtest -url <page> -c 50` inside `server/`.

## Decisions

- Inertia responses are built in `server/app/http/inertia` instead of `goravel/inertia`, which adds props PHP does not send.
- The app runs its own HTTP server, because Goravel's has no timeouts and trusts `X-Forwarded-For` from anyone. Set `TRUSTED_PROXIES` behind a load balancer.
- The SSR server listens on 127.0.0.1 only.

- Go code lives in `server/`, because `app/Http` and `app/http` collide on macOS.
- MySQL and SQLite both stay supported. Session, cache and queue drivers stay selectable by env.
- `COMMERCE_ADDONS_ENABLED` and `COMMERCE_BUY_NOW_ENABLED` stay off by default.

## Open questions

- Load target: 50,000 users at the same time, or per day?

## Noticed, not fixed

- Selling a bundle add-on does not reduce the linked product's stock. The admin form cannot link products yet.
- On desktop checkout, the sticky order summary covers the Place Order button once the page is scrolled.
- A "free shipping" method with a cost shows "Free", but the cost is charged and included in the total.

## Key paths

- PHP domain code: `app/Domain/*`
- Order placement: `app/Domain/Orders/Services/OrderPlacementService.php`
- Shared Inertia props: `app/Http/Middleware/HandleInertiaRequests.php`
- Go routes and controllers: `server/routes/web.go`, `server/app/http/controllers`
- Go domain code: `server/app/domain/*`
- Route names shared with `route()`: `server/resources/inertia/routes.json`
- Screenshots: `docs/proof/phase-0/`, `docs/proof/phase-1/`

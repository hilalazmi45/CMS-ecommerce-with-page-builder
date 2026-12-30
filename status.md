# Status

## Current: move the backend from Laravel PHP to Go (Goravel)

Only the backend language changes. URLs, route names, React pages, page builder JSON, database schema, prices and checkout flow stay the same. The site is not live yet.

Base branch: `main` (no staging or production branch). One feature branch and one PR per phase.

| Phase | Scope | State |
|---|---|---|
| 0 | Save the add-ons, Buy Now, pickup and product page work | Merged |
| 1 | Prove Goravel on one real page, measure PHP vs Go | Merged. Numbers in `status-archive.md` |
| 2 | Foundation: config, models, auth, roles, validation, parity tool | Merged. Details in `status-archive.md` |
| 3 | Catalogue, media, CMS, page builder | |
| 4 | Pricing, tax, stock, coupons, shipping, add-ons, cart | |
| 5 | Checkout, orders, payments, refunds, emails | |
| 6 | Dashboard, users, settings, account, reviews, search, sitemap | |
| 7 | High traffic: caching, SSR workers, load test | |
| 8 | Packaging, final checks, cutover. PHP removed only after approval | |

## Baseline

Pest 574 passed. Vitest 160 passed. tsc, ESLint, Pint and PHPStan clean. Go tests pass with `-race` on SQLite and MySQL. Parity: 76 steps, no unexpected difference.

## Waiting for merge

- `fix/keep-super-administrator`: the site always keeps one active Super Administrator (Go only). The last one cannot be deleted, deactivated or lose the role, and the role itself cannot be deleted. Seeding restores a deleted system role.

## Next: Phase 3

Take the routes and tests under phase 3 in the checklist. The home page comes first, because sign-out leads there.

Carried forward:

- A cart with a coupon returns an error until Phase 4.
- Existing PHP sessions and remember-me cookies are not read by Go, so everyone signs in again at cutover.

## Fix in review

- `fix/product-form-categories`: saving a product in the admin form no longer removes its categories, and a refused SKU or slug shows its message. React only, so PHP and Go both get it. Screenshots: `docs/proof/product-form-categories/`

## Run it

`server/.env` from `server/.env.example`, then `npm run build`, `node bootstrap/ssr/ssr.js`, and `go run -C server .` (port 8127). Load test: `go run ./tools/loadtest -url <page> -c 50` inside `server/`.

- First database: `go run -C server . artisan migrate`, then `artisan db:seed`. The administrator comes from `SUPER_ADMIN_EMAIL` and `SUPER_ADMIN_PASSWORD`.
- Tests: `go test -race ./...` inside `server/` uses a temporary SQLite file. For MySQL set `TEST_DB_PORT` and `TEST_DB_DATABASE`. The name must end in `_test`, because the tests delete every row.
- Parity: `go run ./tools/parity -php <url> -go <url>` inside `server/`, with one copy of the same scratch database per server. It creates and deletes accounts, so never point it at real data.

## Decisions

- Inertia responses are built in `server/app/http/inertia` instead of `goravel/inertia`, which adds props PHP does not send.
- The app runs its own HTTP server, because Goravel's has no timeouts and trusts `X-Forwarded-For` from anyone. Set `TRUSTED_PROXIES` behind a load balancer.
- The SSR server listens on 127.0.0.1 only.
- Permissions are read from the database on every request, so a role change applies at once.
- New passwords are hashed in the format Laravel accepts, so going back to PHP stays possible.
- Go code lives in `server/`, because `app/Http` and `app/http` collide on macOS.
- MySQL and SQLite both stay supported. Session, cache and queue drivers stay selectable by env.
- `COMMERCE_ADDONS_ENABLED` and `COMMERCE_BUY_NOW_ENABLED` stay off by default.

## Open questions

- Load target: 50,000 users at the same time, or per day?

## Noticed, not fixed

- Selling a bundle add-on does not reduce the linked product's stock. The admin form cannot link products yet.
- A "free shipping" method with a cost shows "Free", but the cost is charged and included in the total.
- On mobile, the checkout page is wider than the screen (448 px on a 375 px screen), because the form grid in `Checkout.tsx` has no `grid-cols-1`.
- On the profile page, the grey layer covers the dialog that deletes an account, so its buttons cannot be clicked.

## Key paths

- PHP domain code: `app/Domain/*`
- Order placement: `app/Domain/Orders/Services/OrderPlacementService.php`
- Shared Inertia props: `app/Http/Middleware/HandleInertiaRequests.php`
- Go routes and controllers: `server/routes/web.go`, `server/app/http/controllers`
- Go domain code: `server/app/domain/*`
- Request rules and messages: `server/app/http/requests`
- Sessions and sign-in: `server/app/http/session`, `server/app/http/auth`
- HTTP tests: `server/tests`
- Route names shared with `route()`: `server/resources/inertia/routes.json`
- Screenshots: `docs/proof/phase-0/`, `docs/proof/phase-1/`, `docs/proof/phase-2/`

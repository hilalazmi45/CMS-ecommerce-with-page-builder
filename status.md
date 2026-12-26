# Status

## Current: move the backend from Laravel PHP to Go (Goravel)

Only the backend language changes. URLs, route names, React pages, page builder JSON, database schema, prices and checkout flow stay the same. The site is not live yet.

Base branch: `main` (no staging or production branch). One feature branch and one PR per phase.

| Phase | Scope | State |
|---|---|---|
| 0 | Save the add-ons, Buy Now, pickup and product page work | Merged |
| 1 | Prove Goravel on one real page, measure PHP vs Go | Merged. Numbers in `status-archive.md` |
| 2 | Foundation: config, models, auth, roles, validation, parity tool | Done on `feature/go-phase-2`, waiting for merge |
| 3 | Catalogue, media, CMS, page builder | |
| 4 | Pricing, tax, stock, coupons, shipping, add-ons, cart | |
| 5 | Checkout, orders, payments, refunds, emails | |
| 6 | Dashboard, users, settings, account, reviews, search, sitemap | |
| 7 | High traffic: caching, SSR workers, load test | |
| 8 | Packaging, final checks, cutover. PHP removed only after approval | |

## Baseline

Pest 574 passed. Vitest 160 passed. tsc, ESLint, Pint and PHPStan clean. Go tests pass with `-race` on SQLite and MySQL. Parity: 76 steps, no unexpected difference.

## Phase 2: done

- Config, models for all tables, a baseline migration and seeders. Go can start from an empty database.
- Sign-in, registration, sign-out, password reset, email verification, remember me, profile. Sessions are stored in the `sessions` table and work on MySQL and SQLite.
- Roles, permissions, the 10 policies, and the admin pages for the dashboard, users and roles.
- Form rules with Laravel's messages, rate limits, security headers, the idempotency service, and emails (log or SMTP).
- `tools/parity` and [the checklist](docs/go-port-checklist.md): 34 of 143 routes and 89 of 574 PHP tests are covered.

## Next: Phase 3

Take the routes and tests under phase 3 in the checklist. The home page comes first, because sign-out leads there.

Carried forward:

- A cart with a coupon returns an error until Phase 4.
- Existing PHP sessions and remember-me cookies are not read by Go, so everyone signs in again at cutover.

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

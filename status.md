# Status

## Current: move the backend from Laravel PHP to Go (Goravel)

Only the backend language changes. URLs, route names, React pages, page builder JSON, database schema, prices and checkout flow stay the same. The site is not live yet.

Base branch: `main` (no staging or production branch). One feature branch and one PR per phase.

| Phase | Scope | State |
|---|---|---|
| 0 | Save the add-ons, Buy Now, pickup and product page work | Reviewed and corrected: PR from `feature/addons-pickup-pdp`. Merge first |
| 1 | Prove Goravel on one real page, measure PHP vs Go | Reviewed and corrected: PR from `feature/go-phase-1`. Phase 2 waits for approval |
| 2 | Foundation: config, models, auth, roles, validation, parity tool | Next |
| 3 | Catalogue, media, CMS, page builder | |
| 4 | Pricing, tax, stock, coupons, shipping, add-ons, cart | |
| 5 | Checkout, orders, payments, refunds, emails | |
| 6 | Dashboard, users, settings, account, reviews, search, sitemap | |
| 7 | High traffic: caching, SSR workers, load test | |
| 8 | Packaging, final checks, cutover. PHP removed only after approval | |

## Baseline

Pest 554 passed. Vitest 157 passed. tsc, ESLint, Pint and PHPStan clean.

## Phase 1 result

`/product/{slug}` (with SSR and `route()`) and `POST /cart/add` run in Go. Compared with PHP: 12 of 12 product pages return the same JSON, and 23 of 24 cart cases match, including the corrections from review. The one difference is listed under Phase 2.

Measured on one 8-core Mac that also ran MySQL, Node and the load tester. PHP: php-fpm with 16 workers behind Apache, OPcache, cached config and routes. No page cache on either side.

| Test | PHP | Go |
|---|---|---|
| In-app visit, 50 visitors | 233 req/s, p95 314 ms, 439 MB | 1,640 req/s, p95 44 ms, 71 MB |
| Full page with SSR, 50 visitors | 149 req/s, p95 418 ms, 499 MB | 248 req/s, p95 261 ms, 59 MB |
| Full page without SSR, 50 visitors | not measured | 1,620 req/s, p95 45 ms, 73 MB |
| In-app visit, 500 visitors | 286 req/s, p95 4.5 s, 66 of 2,284 failed | 1,630 req/s, p95 420 ms, 0 failed, 189 MB |
| Full page with SSR, 500 visitors | not measured | 1,510 req/s, p95 425 ms, 0 failed, 346 MB, 3% rendered on the server |

- One Node process renders about 250 pages per second, whatever the backend. Above that, Go lets the browser render the page. Phase 7 adds Node workers and the page cache.
- Old Laravel password hashes work in Go. WebP encoding works without C libraries, about 520 ms for a 1920 px photo (PHP 110 ms), so it belongs in the queue.

### Run it

`server/.env` from `server/.env.example`, then `npm run build`, `node bootstrap/ssr/ssr.js`, and `go run -C server .` (port 8127). Load test: `go run ./tools/loadtest -url <page> -c 50` inside `server/`.

### Carry into Phase 2

- `auth` and `wishlist` props are fixed to a guest. A cart with a coupon returns an error until Phase 4.
- `distinct` marks only the second duplicate in a list; Laravel marks both.
- The session driver's insert is MySQL only. SQLite needs its own form.
- Write new password hashes with the `$2y$` prefix, or Laravel refuses them on rollback.
- HTTP tests against a real test database. Phase 1 checked these by script.
- `ssr.tsx` and `tsconfig.json` still import Ziggy from `vendor/`. Switch before PHP is removed.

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

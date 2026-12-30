# Status archive

Finished work, newest first. Open work is in `status.md`.

## Always one Super Administrator (merged December 2026, [PR 5](https://github.com/hilalazmi45/CMS-ecommerce-with-page-builder/pull/5))

The site always keeps one active Super Administrator (Go only). The last one cannot be deleted, deactivated or lose the role, and the role itself cannot be deleted. Seeding restores a deleted system role.

## Phase 2: foundation in Go (merged 26 December 2026, [PR 4](https://github.com/hilalazmi45/CMS-ecommerce-with-page-builder/pull/4))

- Config, models for all tables, a baseline migration and seeders. Go can start from an empty database.
- Sign-in, registration, sign-out, password reset, email verification, remember me, profile. Sessions are stored in the `sessions` table and work on MySQL and SQLite.
- Roles, permissions, the 10 policies, and the admin pages for the dashboard, users and roles.
- Form rules with Laravel's messages, rate limits, security headers, the idempotency service, and emails (log or SMTP).
- `tools/parity` and [the checklist](docs/go-port-checklist.md): 34 of 143 routes and 89 of 574 PHP tests are covered.

## Phase 1: one real page in Go (merged 26 December 2026, [PR 2](https://github.com/hilalazmi45/CMS-ecommerce-with-page-builder/pull/2))

`/product/{slug}` (with SSR and `route()`) and `POST /cart/add` run in Go. Compared with PHP: 12 of 12 product pages return the same JSON, and 23 of 24 cart cases match, including the corrections from review. The one difference (`distinct`) moved to Phase 2.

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

## Phase 0: add-ons, Buy Now, pickup and product page (merged 26 December 2026, [PR 1](https://github.com/hilalazmi45/CMS-ecommerce-with-page-builder/pull/1))

Saved the unfinished commerce work before the move started. Add-ons and Buy Now stay behind their flags, both off by default.

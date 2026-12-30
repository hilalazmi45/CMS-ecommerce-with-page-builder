# Status

## Current: move the backend from Laravel PHP to Go (Goravel)

Only the backend language changes. URLs, route names, React pages, page builder JSON, database schema, prices and checkout flow stay the same. The site is not live yet.

Base branch: `main` (no staging or production branch). One feature branch and one PR per phase.

| Phase | Scope | State |
|---|---|---|
| 0 | Save the add-ons, Buy Now, pickup and product page work | Merged |
| 1 | Prove Goravel on one real page, measure PHP vs Go | Merged. Numbers in `status-archive.md` |
| 2 | Foundation: config, models, auth, roles, validation, parity tool | Merged. Details in `status-archive.md` |
| 3 | Catalogue, media, CMS, page builder | In review |
| 4 | Pricing, tax, stock, coupons, shipping, add-ons, cart | |
| 5 | Checkout, orders, payments, refunds, emails | |
| 6 | Dashboard, users, settings, account, reviews, search, sitemap | |
| 7 | High traffic: caching, SSR workers, load test | |
| 8 | Packaging, final checks, cutover. PHP removed only after approval | |

## Baseline

Pest 574 passed. Vitest 160 passed. tsc, ESLint, Pint and PHPStan clean. Go tests pass with `-race` on SQLite and MySQL. Parity: 195 steps, no unexpected difference. Go serves 73 of 142 routes.

## Waiting for merge

- `feature/go-phase-3`: home, category, brand and CMS pages, form widget, `/storage`, and the admin pages for products, categories, brands, CMS pages, media, theme templates and the page builder. Same URLs, props, messages and builder JSON as PHP. PHP still serves the site.

## Next: Phase 4

Take the routes and tests under phase 4 in the checklist.

Carried forward:

- Checkout must check again that each product in the cart is active and has a price.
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
- Uploads are named by their content, and SVG drawings are written again from a list of allowed parts. `MEDIA_ROOT` is the folder behind `/storage`.
- The server keeps only formatting in text widgets: iframes, forms and scripts are dropped. Custom CSS may load files from this site only. Content that is already fine is not touched.
- Only active products, categories and brands have a page. Others give 404, also for staff. A product whose price is empty cannot be added to the cart; a typed price of 0 is a gift.
- An empty slug on an update keeps the old address. PHP fails there.
- `COMMERCE_ADDONS_ENABLED` and `COMMERCE_BUY_NOW_ENABLED` stay off by default.

## Open questions

- Load target: 50,000 users at the same time, or per day?

## Noticed, not fixed

- Selling a bundle add-on does not reduce the linked product's stock. The admin form cannot link products yet.
- A "free shipping" method with a cost shows "Free", but the cost is charged and included in the total.
- On mobile, the checkout page is wider than the screen (448 px on a 375 px screen), because the form grid in `Checkout.tsx` has no `grid-cols-1`.
- On the profile page, the grey layer covers the dialog that deletes an account, so its buttons cannot be clicked.
- **Saving a product in the admin form removes it from all its categories**, because the page never receives `category_ids`.
- The product form shows no message for a refused SKU or slug.
- A product without a price still shows "RM 0.00" and the button on its page; the server refuses the purchase.
- The demo product template shows "Text block" in place of its breadcrumb, because the text is stored as `content` instead of `text`.
- The media page shows no thumbnails, because the list has no `url`.
- Form widgets on the storefront always fail, because they send their fields without the `fields` name the server expects.
- Text widgets are nearly invisible inside the editor (light text on white). The storefront shows them correctly.
- The editor says "Saved" even when the server refuses a save.
- Custom CSS targets `#el-{id}`, which no storefront element has, and rules with commas or `@media` are scoped wrongly.
- Theme templates of type archive, single and 404 have an edit link that gives 404.
- Deleting a picture leaves its smaller copies on the disk. Smaller copies ignore the camera's rotation.
- New products get the stock status `in_stock`, while the shop checks `instock`.
- Large pictures are converted during the upload (about 1.6 s for 12 megapixels). Move this to the queue in Phase 7.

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
- Screenshots: `docs/proof/phase-0/`, `docs/proof/phase-1/`, `docs/proof/phase-2/`, `docs/proof/phase-3/`

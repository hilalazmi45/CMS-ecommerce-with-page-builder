# Go port checklist

Every PHP route and test, and what replaces it in Go. Tick a line only when the Go version is tested. PHP is removed after every line is ticked or marked as not needed.

| Phase | Routes | Tests |
|---|---|---|
| 2. Foundation | 32 of 32 | 66 of 67 |
| 3. Catalogue, media, CMS, page builder | 40 of 40 | 105 of 105 |
| 4. Pricing, tax, stock, coupons, shipping, add-ons, cart | 1 of 30 | 27 of 180 |
| 5. Checkout, orders, payments, refunds, emails | 0 of 13 | 0 of 134 |
| 6. Users, settings, account, reviews, search, sitemap | 0 of 26 | 1 of 70 |
| 7. High traffic | 0 of 0 | 0 of 12 |
| 8. Packaging and cutover | 0 of 1 | 0 of 0 |
| Total | 73 of 142 | 200 of 574 |

With each ported route, add its request to `server/tools/parity/steps.json`.

## Routes

### Phase 2: Foundation

| | Method | URL | Name | PHP controller | Notes |
|---|---|---|---|---|---|
| ✅ | GET | `/admin` | `admin.dashboard` | Admin/DashboardController@index |  |
| ✅ | GET | `/admin/roles` | `admin.roles.index` | Admin/RoleController@index |  |
| ✅ | POST | `/admin/roles` | `admin.roles.store` | Admin/RoleController@store |  |
| ✅ | GET | `/admin/roles/create` | `admin.roles.create` | Admin/RoleController@create |  |
| ✅ | PUT, PATCH | `/admin/roles/{role}` | `admin.roles.update` | Admin/RoleController@update |  |
| ✅ | DELETE | `/admin/roles/{role}` | `admin.roles.destroy` | Admin/RoleController@destroy |  |
| ✅ | GET | `/admin/roles/{role}/edit` | `admin.roles.edit` | Admin/RoleController@edit |  |
| ✅ | GET | `/admin/users` | `admin.users.index` | Admin/UserController@index |  |
| ✅ | POST | `/admin/users` | `admin.users.store` | Admin/UserController@store |  |
| ✅ | GET | `/admin/users/create` | `admin.users.create` | Admin/UserController@create |  |
| ✅ | PUT, PATCH | `/admin/users/{user}` | `admin.users.update` | Admin/UserController@update |  |
| ✅ | DELETE | `/admin/users/{user}` | `admin.users.destroy` | Admin/UserController@destroy |  |
| ✅ | GET | `/admin/users/{user}/edit` | `admin.users.edit` | Admin/UserController@edit |  |
| ✅ | GET | `/confirm-password` | `password.confirm` | Auth/ConfirmablePasswordController@show |  |
| ✅ | POST | `/confirm-password` |  | Auth/ConfirmablePasswordController@store |  |
| ✅ | GET | `/dashboard` | `dashboard` | Closure |  |
| ✅ | POST | `/email/verification-notification` | `verification.send` | Auth/EmailVerificationNotificationController@store |  |
| ✅ | GET | `/forgot-password` | `password.request` | Auth/PasswordResetLinkController@create |  |
| ✅ | POST | `/forgot-password` | `password.email` | Auth/PasswordResetLinkController@store |  |
| ✅ | GET | `/login` | `login` | Auth/AuthenticatedSessionController@create |  |
| ✅ | POST | `/login` |  | Auth/AuthenticatedSessionController@store |  |
| ✅ | POST | `/logout` | `logout` | Auth/AuthenticatedSessionController@destroy |  |
| ✅ | PUT | `/password` | `password.update` | Auth/PasswordController@update |  |
| ✅ | GET | `/profile` | `profile.edit` | ProfileController@edit |  |
| ✅ | PATCH | `/profile` | `profile.update` | ProfileController@update |  |
| ✅ | DELETE | `/profile` | `profile.destroy` | ProfileController@destroy |  |
| ✅ | GET | `/register` | `register` | Auth/RegisteredUserController@create |  |
| ✅ | POST | `/register` |  | Auth/RegisteredUserController@store |  |
| ✅ | POST | `/reset-password` | `password.store` | Auth/NewPasswordController@store |  |
| ✅ | GET | `/reset-password/{token}` | `password.reset` | Auth/NewPasswordController@create |  |
| ✅ | GET | `/verify-email` | `verification.notice` | Auth/EmailVerificationPromptController |  |
| ✅ | GET | `/verify-email/{id}/{hash}` | `verification.verify` | Auth/VerifyEmailController |  |

### Phase 3: Catalogue, media, CMS, page builder

| | Method | URL | Name | PHP controller | Notes |
|---|---|---|---|---|---|
| ✅ | GET | `/` | `storefront.home` | Storefront/HomeController@index |  |
| ✅ | GET | `/admin/builder/templates` | `admin.builder.templates.index` | Admin/BuilderTemplateController@index |  |
| ✅ | POST | `/admin/builder/templates` | `admin.builder.templates.store` | Admin/BuilderTemplateController@store |  |
| ✅ | DELETE | `/admin/builder/templates/{template}` | `admin.builder.templates.destroy` | Admin/BuilderTemplateController@destroy |  |
| ✅ | GET | `/admin/builder/{type}/{ulid}/edit` | `admin.builder.edit` | Admin/BuilderController@edit |  |
| ✅ | POST | `/admin/builder/{type}/{ulid}/restore` | `admin.builder.restore` | Admin/BuilderController@restore |  |
| ✅ | GET | `/admin/builder/{type}/{ulid}/revisions` | `admin.builder.revisions` | Admin/BuilderController@revisions |  |
| ✅ | POST | `/admin/builder/{type}/{ulid}/save` | `admin.builder.save` | Admin/BuilderController@save |  |
| ✅ | GET | `/admin/cms-pages` | `admin.cms-pages.index` | Admin/CmsPageController@index |  |
| ✅ | POST | `/admin/cms-pages` | `admin.cms-pages.store` | Admin/CmsPageController@store |  |
| ✅ | GET | `/admin/cms-pages/create` | `admin.cms-pages.create` | Admin/CmsPageController@create |  |
| ✅ | PUT, PATCH | `/admin/cms-pages/{cmsPage}` | `admin.cms-pages.update` | Admin/CmsPageController@update |  |
| ✅ | DELETE | `/admin/cms-pages/{cmsPage}` | `admin.cms-pages.destroy` | Admin/CmsPageController@destroy |  |
| ✅ | GET | `/admin/cms-pages/{cmsPage}/edit` | `admin.cms-pages.edit` | Admin/CmsPageController@edit |  |
| ✅ | POST | `/admin/cms-pages/{cmsPage}/content` | `admin.cms-pages.save-content` | Admin/CmsPageController@saveContent |  |
| ✅ | GET | `/admin/media` | `admin.media.index` | Admin/MediaController@index |  |
| ✅ | POST | `/admin/media` | `admin.media.store` | Admin/MediaController@store |  |
| ✅ | DELETE | `/admin/media/{media}` | `admin.media.destroy` | Admin/MediaController@destroy |  |
| ✅ | GET | `/admin/product-brands` | `admin.product-brands.index` | Admin/ProductBrandController@index |  |
| ✅ | POST | `/admin/product-brands` | `admin.product-brands.store` | Admin/ProductBrandController@store |  |
| ✅ | PUT, PATCH | `/admin/product-brands/{productBrand}` | `admin.product-brands.update` | Admin/ProductBrandController@update |  |
| ✅ | DELETE | `/admin/product-brands/{productBrand}` | `admin.product-brands.destroy` | Admin/ProductBrandController@destroy |  |
| ✅ | GET | `/admin/product-categories` | `admin.product-categories.index` | Admin/ProductCategoryController@index |  |
| ✅ | POST | `/admin/product-categories` | `admin.product-categories.store` | Admin/ProductCategoryController@store |  |
| ✅ | PUT, PATCH | `/admin/product-categories/{productCategory}` | `admin.product-categories.update` | Admin/ProductCategoryController@update |  |
| ✅ | DELETE | `/admin/product-categories/{productCategory}` | `admin.product-categories.destroy` | Admin/ProductCategoryController@destroy |  |
| ✅ | GET | `/admin/products` | `admin.products.index` | Admin/ProductController@index |  |
| ✅ | POST | `/admin/products` | `admin.products.store` | Admin/ProductController@store |  |
| ✅ | GET | `/admin/products/create` | `admin.products.create` | Admin/ProductController@create |  |
| ✅ | PUT, PATCH | `/admin/products/{product}` | `admin.products.update` | Admin/ProductController@update |  |
| ✅ | DELETE | `/admin/products/{product}` | `admin.products.destroy` | Admin/ProductController@destroy |  |
| ✅ | GET | `/admin/products/{product}/edit` | `admin.products.edit` | Admin/ProductController@edit |  |
| ✅ | GET | `/admin/theme-templates` | `admin.theme-templates.index` | Admin/ThemeTemplateController@index |  |
| ✅ | PATCH | `/admin/theme-templates/{themeTemplate}/conditions` | `admin.theme-templates.update-conditions` | Admin/ThemeTemplateController@updateConditions |  |
| ✅ | GET | `/brand/{brand}` | `storefront.brand` | Storefront/BrandController@show |  |
| ✅ | POST | `/forms/submit` | `storefront.forms.submit` | Storefront/FormSubmissionController@store |  |
| ✅ | GET | `/product-category/{category}` | `storefront.category` | Storefront/CategoryController@show |  |
| ✅ | GET | `/product/{product}` | `storefront.product` | Storefront/ProductController@show | Reviews form and page cache follow in phases 6 and 7 |
| ✅ | GET | `/storage/{path}` | `storage.local` | Closure | Serves the public files, which PHP leaves to the web server |
| ✅ | GET | `/{slug}` | `storefront.cms-page` | Storefront/CmsPageController@show |  |

### Phase 4: Pricing, tax, stock, coupons, shipping, add-ons, cart

| | Method | URL | Name | PHP controller | Notes |
|---|---|---|---|---|---|
|  | GET | `/admin/coupons` | `admin.coupons.index` | Admin/CouponController@index |  |
|  | POST | `/admin/coupons` | `admin.coupons.store` | Admin/CouponController@store |  |
|  | GET | `/admin/coupons/create` | `admin.coupons.create` | Admin/CouponController@create |  |
|  | PUT, PATCH | `/admin/coupons/{coupon}` | `admin.coupons.update` | Admin/CouponController@update |  |
|  | DELETE | `/admin/coupons/{coupon}` | `admin.coupons.destroy` | Admin/CouponController@destroy |  |
|  | GET | `/admin/coupons/{coupon}/edit` | `admin.coupons.edit` | Admin/CouponController@edit |  |
|  | GET | `/admin/inventory` | `admin.inventory.index` | Admin/InventoryController@index |  |
|  | POST | `/admin/inventory/adjust` | `admin.inventory.adjust` | Admin/InventoryController@adjust |  |
|  | GET | `/admin/pickup-locations` | `admin.pickup-locations.index` | Admin/PickupLocationController@index |  |
|  | POST | `/admin/pickup-locations` | `admin.pickup-locations.store` | Admin/PickupLocationController@store |  |
|  | GET | `/admin/pickup-locations/create` | `admin.pickup-locations.create` | Admin/PickupLocationController@create |  |
|  | PUT, PATCH | `/admin/pickup-locations/{pickupLocation}` | `admin.pickup-locations.update` | Admin/PickupLocationController@update |  |
|  | DELETE | `/admin/pickup-locations/{pickupLocation}` | `admin.pickup-locations.destroy` | Admin/PickupLocationController@destroy |  |
|  | GET | `/admin/pickup-locations/{pickupLocation}/edit` | `admin.pickup-locations.edit` | Admin/PickupLocationController@edit |  |
|  | GET | `/admin/shipping-zones` | `admin.shipping-zones.index` | Admin/ShippingController@index |  |
|  | POST | `/admin/shipping-zones` | `admin.shipping-zones.store` | Admin/ShippingController@store |  |
|  | GET | `/admin/shipping-zones/create` | `admin.shipping-zones.create` | Admin/ShippingController@create |  |
|  | PUT, PATCH | `/admin/shipping-zones/{zone}` | `admin.shipping-zones.update` | Admin/ShippingController@update |  |
|  | DELETE | `/admin/shipping-zones/{zone}` | `admin.shipping-zones.destroy` | Admin/ShippingController@destroy |  |
|  | GET | `/admin/shipping-zones/{zone}/edit` | `admin.shipping-zones.edit` | Admin/ShippingController@edit |  |
|  | POST | `/admin/shipping-zones/{zone}/methods` | `admin.shipping-zones.methods.store` | Admin/ShippingController@storeMethod |  |
|  | PATCH | `/admin/shipping-zones/{zone}/methods/{method}` | `admin.shipping-zones.methods.update` | Admin/ShippingController@updateMethod |  |
|  | DELETE | `/admin/shipping-zones/{zone}/methods/{method}` | `admin.shipping-zones.methods.destroy` | Admin/ShippingController@destroyMethod |  |
|  | GET | `/cart` | `cart.index` | Storefront/CartController@index |  |
|  | DELETE | `/cart` | `cart.clear` | Storefront/CartController@clear |  |
| ✅ | POST | `/cart/add` | `cart.add` | Storefront/CartController@store | A cart that holds a coupon waits for phase 4 |
|  | POST | `/cart/coupon` | `cart.coupon.apply` | Storefront/CartController@applyCoupon |  |
|  | DELETE | `/cart/coupon` | `cart.coupon.remove` | Storefront/CartController@removeCoupon |  |
|  | PATCH | `/cart/items/{item}` | `cart.items.update` | Storefront/CartController@update |  |
|  | DELETE | `/cart/items/{item}` | `cart.items.destroy` | Storefront/CartController@destroy |  |

### Phase 5: Checkout, orders, payments, refunds, emails

| | Method | URL | Name | PHP controller | Notes |
|---|---|---|---|---|---|
|  | GET | `/admin/orders` | `admin.orders.index` | Admin/OrderController@index |  |
|  | GET | `/admin/orders/{order}` | `admin.orders.show` | Admin/OrderController@show |  |
|  | POST | `/admin/orders/{order}/notes` | `admin.orders.add-note` | Admin/OrderController@addNote |  |
|  | POST | `/admin/orders/{order}/refund` | `admin.orders.refund` | Admin/OrderController@refund |  |
|  | PATCH | `/admin/orders/{order}/status` | `admin.orders.update-status` | Admin/OrderController@updateStatus |  |
|  | POST | `/buy-now` | `buy-now.store` | Storefront/BuyNowController@store |  |
|  | GET | `/checkout` | `checkout.index` | Storefront/CheckoutController@index |  |
|  | POST | `/checkout` | `checkout.store` | Storefront/CheckoutController@store |  |
|  | GET | `/checkout/pickup-locations` | `checkout.pickup-locations` | Storefront/CheckoutController@pickupLocations |  |
|  | POST | `/checkout/shipping-methods` | `checkout.shipping-methods` | Storefront/CheckoutController@shippingMethods |  |
|  | GET | `/order-confirmation/{order}` | `checkout.confirmation` | Storefront/CheckoutController@confirmation |  |
|  | POST | `/webhooks/billplz` | `webhooks.billplz` | Webhooks/BillplzWebhookController@handle | Gateway stays off |
|  | POST | `/webhooks/stripe` | `webhooks.stripe` | Webhooks/StripeWebhookController@handle | Gateway stays off |

### Phase 6: Users, settings, account, reviews, search, sitemap

| | Method | URL | Name | PHP controller | Notes |
|---|---|---|---|---|---|
|  | GET | `/admin/customers` | `admin.customers.index` | Admin/CustomerController@index |  |
|  | GET | `/admin/customers/{customer}` | `admin.customers.show` | Admin/CustomerController@show |  |
|  | PATCH | `/admin/customers/{customer}/toggle-active` | `admin.customers.toggle-active` | Admin/CustomerController@toggleActive |  |
|  | GET | `/admin/reviews` | `admin.reviews.index` | Admin/ReviewController@index |  |
|  | DELETE | `/admin/reviews/{review}` | `admin.reviews.destroy` | Admin/ReviewController@destroy |  |
|  | PATCH | `/admin/reviews/{review}/approve` | `admin.reviews.approve` | Admin/ReviewController@approve |  |
|  | GET | `/admin/settings` | `admin.settings.index` | Admin/SettingController@index |  |
|  | PATCH | `/admin/settings` | `admin.settings.update` | Admin/SettingController@update |  |
|  | GET | `/admin/settings/design-system` | `admin.settings.design-system` | Admin/DesignSystemController@show |  |
|  | PATCH | `/admin/settings/design-system` | `admin.settings.design-system.update` | Admin/DesignSystemController@update |  |
|  | GET | `/compare` | `compare.index` | Storefront/CompareController@index |  |
|  | GET | `/my-account` | `account.dashboard` | Storefront/AccountController@dashboard |  |
|  | GET | `/my-account/addresses` | `account.addresses` | Storefront/AccountController@addresses |  |
|  | POST | `/my-account/addresses` | `account.addresses.store` | Storefront/AccountController@storeAddress |  |
|  | PUT | `/my-account/addresses/{address}` | `account.addresses.update` | Storefront/AccountController@updateAddress |  |
|  | DELETE | `/my-account/addresses/{address}` | `account.addresses.destroy` | Storefront/AccountController@destroyAddress |  |
|  | GET | `/my-account/details` | `account.details` | Storefront/AccountController@details |  |
|  | GET | `/my-account/orders` | `account.orders` | Storefront/AccountController@orders |  |
|  | GET | `/my-account/orders/{order}` | `account.orders.show` | Storefront/AccountController@showOrder |  |
|  | GET | `/my-account/wishlist` | `account.wishlist` | Storefront/WishlistController@index |  |
|  | DELETE | `/my-account/wishlist/{wishlist}` | `account.wishlist.destroy` | Storefront/WishlistController@destroy |  |
|  | POST | `/product/{product}/reviews` | `storefront.product.reviews.store` | Storefront/ReviewController@store |  |
|  | GET | `/search` | `storefront.search.index` | Storefront/SearchController@index |  |
|  | GET | `/search/suggest` | `storefront.search.suggest` | Storefront/SearchController@suggest |  |
|  | GET | `/sitemap.xml` | `sitemap` | SitemapController@index |  |
|  | POST | `/wishlist/toggle` | `wishlist.toggle` | Storefront/WishlistController@toggle |  |

### Phase 8: Packaging and cutover

| | Method | URL | Name | PHP controller | Notes |
|---|---|---|---|---|---|
|  | GET | `/up` |  | Closure |  |

### Not needed

Nothing in the React code calls this.

| | Method | URL | Name | PHP controller | Notes |
|---|---|---|---|---|---|
|  | GET | `/sanctum/csrf-cookie` | `sanctum.csrf-cookie` | Laravel/Sanctum/Http/Controllers/CsrfCookieController@show |  |
|  | PUT | `/storage/{path}` | `storage.local.upload` | Closure |  |

## Tests

`→` names the Go test in `server/`. The activity log line still open in phase 2 waits for the first action that a guest can trigger.

### Phase 2: Foundation

**Feature/ActivityLogTest.php** (3 of 4)

- [x] ActivityLogger::log creates a record with correct fields → `TestManagingUsers`
- [x] ActivityLogger::log stores old and new values for updates → `TestManagingUsers`
- [ ] ActivityLogger::log works without an authenticated user
- [x] ActivityLog records do not have an updated_at timestamp column → `TestModelsMatchTheTables`

**Feature/Admin/DashboardTest.php** (9 of 9)

- [x] unauthenticated request to dashboard is redirected → `TestAdminIsClosedToCustomers`
- [x] authenticated verified user can access the dashboard → `TestStaffSeeOnlyWhatTheirRoleAllows`
- [x] dashboard returns all required analytics keys → `TestDashboardFigures`
- [x] revenue_series contains exactly 30 entries → `TestDashboardFigures`
- [x] total_revenue_30d sums paid order totals from the last 30 days → `TestDashboardFigures`
- [x] low_stock_count reflects the number of managed products at or below threshold → `TestDashboardFigures`
- [x] top_by_units lists products ordered by units sold descending → `TestDashboardFigures`
- [x] recent_orders returns at most 5 orders with expected shape → `TestDashboardFigures`
- [x] new_customers_count includes users created in the last 30 days → `TestDashboardFigures`

**Feature/Auth/AuthenticationTest.php** (4 of 4)

- [x] login screen can be rendered → `TestAccountScreens`
- [x] users can authenticate using the login screen → `TestSignInAndOut`
- [x] users can not authenticate with invalid password → `TestSignInRefusals`
- [x] users can logout → `TestSignInAndOut`

**Feature/Auth/EmailVerificationTest.php** (3 of 3)

- [x] email verification screen can be rendered → `TestAccountScreens`
- [x] email can be verified → `TestEmailVerification`
- [x] email is not verified with invalid hash → `TestEmailVerification`

**Feature/Auth/PasswordConfirmationTest.php** (3 of 3)

- [x] confirm password screen can be rendered → `TestAccountScreens`
- [x] password can be confirmed → `TestConfirmAndChangePassword`
- [x] password is not confirmed with invalid password → `TestConfirmAndChangePassword`

**Feature/Auth/PasswordResetTest.php** (4 of 4)

- [x] reset password link screen can be rendered → `TestAccountScreens`
- [x] reset password link can be requested → `TestPasswordReset`
- [x] reset password screen can be rendered → `TestAccountScreens`
- [x] password can be reset with valid token → `TestPasswordReset`

**Feature/Auth/PasswordUpdateTest.php** (2 of 2)

- [x] password can be updated → `TestConfirmAndChangePassword`
- [x] correct password must be provided to update password → `TestConfirmAndChangePassword`

**Feature/Auth/RegistrationTest.php** (2 of 2)

- [x] registration screen can be rendered → `TestAccountScreens`
- [x] new users can register → `TestRegister`

**Feature/Idempotency/IdempotencyServiceTest.php** (7 of 7)

- [x] runs the work once and stores the result → `TestWorkRunsOncePerKey`
- [x] replays the stored result for a duplicate request without re-running the work → `TestWorkRunsOncePerKey`
- [x] is insensitive to payload key ordering when replaying → `TestIdempotencyKeyCannotBeReusedForSomethingElse`
- [x] throws a conflict when the same key is reused with a different payload → `TestIdempotencyKeyCannotBeReusedForSomethingElse`
- [x] throws a conflict while a request with the same key is in progress → `TestWorkRunsOncePerKey`
- [x] releases the claim when the work throws, allowing a retry → `TestFailedWorkMayBeTriedAgain`
- [x] prunes keys older than the cutoff → `TestPruneCommand`

**Feature/ProfileTest.php** (5 of 5)

- [x] profile page is displayed → `TestAccountScreens`
- [x] profile information can be updated → `TestProfile`
- [x] email verification status is unchanged when the email address is unchanged → `TestProfile`
- [x] user can delete their account → `TestProfile`
- [x] correct password must be provided to delete account → `TestProfile`

**Feature/RBACServiceTest.php** (9 of 9)

- [x] hasPermission returns true when user has the permission via role → `TestCan`
- [x] hasPermission returns false when user lacks the permission → `TestCan`
- [x] hasPermission returns true for super admin regardless of explicit permissions → `TestCan`
- [x] isSuperAdmin returns true only for user with super_administrator role → `TestCan`
- [x] getUserPermissions returns deduplicated list of permission codes → `TestRoleChangesApplyAtOnce`
- [x] getUserPermissions is cached and the cache can be cleared → `TestRoleChangesApplyAtOnce`
- [x] hasAnyPermission returns true when user has at least one (not needed: no caller)
- [x] hasAllPermissions returns true only when user has all (not needed: no caller)
- [x] canManageUser compares levels correctly → `TestUserPolicy`

**Feature/RoleManagementTest.php** (9 of 9)

- [x] unauthenticated user is redirected from roles index → `TestAdminIsClosedToCustomers`
- [x] user without role.view_all gets 403 on roles index → `TestStaffSeeOnlyWhatTheirRoleAllows`
- [x] user with role.view_all can access roles index → `TestStaffSeeOnlyWhatTheirRoleAllows`
- [x] user with role.create_custom can store a new role → `TestManagingRoles`
- [x] user without role.create_custom cannot store a role → `TestStaffSeeOnlyWhatTheirRoleAllows`
- [x] user cannot edit a system role — receives 403 → `TestNobodyGivesMoreThanTheyHave`
- [x] user can edit a custom role with role.update_custom → `TestManagingRoles`
- [x] user cannot delete a system role → `TestNobodyGivesMoreThanTheyHave`
- [x] deleting a custom role removes it from the database → `TestManagingRoles`

**Feature/RolePolicyTest.php** (6 of 6)

- [x] user can update a custom role when they have role.update_custom → `TestRolePolicy`
- [x] user cannot update a system role even with role.update_custom → `TestRolePolicy`
- [x] user cannot delete a system role → `TestRolePolicy`
- [x] user without role.update_custom cannot update a custom role → `TestRolePolicy`
- [x] super admin can update any custom role → `TestRolePolicy`
- [x] super admin bypasses policy and can update even system roles → `TestRolePolicy`

### Phase 3: Catalogue, media, CMS, page builder

**Unit/PageBuilder/PageSchemaValidatorTest.php** (11 of 11)

- [x] accepts a valid schema → `TestCheckSchema`
- [x] accepts a component without children (leaf widget) → `TestCheckSchema`
- [x] accepts styles serialized as an empty array (PHP empty object) → `TestCheckSchema`
- [x] rejects a non-integer schemaVersion → `TestCheckSchema`
- [x] rejects components that are not an array → `TestCheckSchema`
- [x] rejects a component missing a valid id → `TestCheckSchema`
- [x] rejects a component with a non-array settings field → `TestCheckSchema`
- [x] rejects a component with a non-integer version → `TestCheckSchema`
- [x] rejects nesting deeper than the maximum depth → `TestCheckSchema`
- [x] rejects more components than the maximum count → `TestCheckSchema`
- [x] rejects a non-array child collection → `TestCheckSchema`

**Feature/Admin/ProductVariationsTest.php** (13 of 13)

- [x] unauthenticated POST to products store is redirected → `TestCatalogueChangesNeedPermission`
- [x] user without catalogue.create is forbidden from store → `TestCatalogueChangesNeedPermission`
- [x] unauthenticated PATCH to products update is redirected → `TestCatalogueChangesNeedPermission`
- [x] user without catalogue.update is forbidden from update → `TestCatalogueChangesNeedPermission`
- [x] store validates required fields → `TestProductFormRefusals`
- [x] store validates variations.*.regular_price must be non-negative integer → `TestProductFormRefusals`
- [x] store validates meta_title max 255 chars → `TestProductFormRefusals`
- [x] creating a variable product with two variations persists both rows → `TestProductVariations`
- [x] creating a product stores meta_title and meta_description → `TestManagingProducts`
- [x] updating a variable product syncs existing and adds new variations → `TestProductVariations`
- [x] updating a variable product removes variations not in the submitted list → `TestProductVariations`
- [x] switching product type from variable to simple deletes variations → `TestProductVariations`
- [x] creating a product with image_ids sets sort_order and marks first as featured → `TestManagingProducts`

**Feature/Catalogue/CategoryCacheTest.php** (5 of 5)

- [x] caches the category tree on first call and reuses it on subsequent calls (not needed: no caller)
- [x] busts the category tree cache when a category is saved (not needed: no caller)
- [x] busts the category tree cache when a category is deleted (not needed: no caller)
- [x] allows explicit cache bust via CategoryService::bustTreeCache() (not needed: no caller)
- [x] loads the category tree with children in a bounded number of queries (not needed: no caller)

**Feature/ExampleTest.php** (1 of 1)

- [x] returns a successful response → `TestHomePage`

**Feature/Media/ImagePipelineTest.php** (5 of 5)

- [x] generateVariants skips non-image mime types without error → `TestUploadedDrawingsCannotRunScripts`
- [x] generateVariants generates webp and width variants for a jpeg → `TestUploadingMedia`
- [x] generateVariants does not upscale images smaller than variant widths → `TestUploadingMedia`
- [x] generateVariants skips image exceeding MAX_DIMENSION → `TestLargeUploadsAreRefused`
- [x] upload endpoint stores media with srcset after variant generation → `TestUploadingMedia`

**Feature/MediaUploadTest.php** (6 of 6)

- [x] authenticated user with media.upload can upload a file → `TestUploadingMedia`
- [x] file is persisted on the storage disk after upload → `TestUploadingMedia`
- [x] unauthenticated user cannot upload media → `TestCatalogueChangesNeedPermission`
- [x] user without media.upload permission gets 403 → `TestCatalogueChangesNeedPermission`
- [x] files with disallowed mime types are rejected → `TestUploadsAreKnownByTheirContent`
- [x] user with media.delete can delete a media record → `TestUploadingMedia`

**Feature/PageBuilder/BuilderTemplateTest.php** (14 of 14)

- [x] rejects unauthenticated access to template index → `TestCatalogueChangesNeedPermission`
- [x] rejects a user without settings.update permission → `TestCatalogueChangesNeedPermission`
- [x] returns an empty templates list for a new user → `TestSavedTemplates`
- [x] returns templates created by the authenticated user → `TestSavedTemplates`
- [x] returns global templates regardless of creator → `TestSavedTemplates`
- [x] does not return private templates of another user → `TestSavedTemplates`
- [x] rejects unauthenticated template store → `TestCatalogueChangesNeedPermission`
- [x] rejects template store without permission → `TestCatalogueChangesNeedPermission`
- [x] validates required name → `TestSavedTemplates`
- [x] validates content structure → `TestSavedTemplates`
- [x] creates a template and returns 201 with ulid → `TestSavedTemplates`
- [x] assigns the authenticated user as created_by → `TestSavedTemplates`
- [x] allows a user to delete their own template → `TestSavedTemplates`
- [x] prevents a user from deleting another user's template → `TestSavedTemplates`

**Feature/PageBuilder/ConditionResolverTest.php** (17 of 17)

- [x] resolves a header with null conditions as site-wide on the front page → `TestPickPrefersTheMostSpecificTemplate`
- [x] resolves a header with empty-array conditions as site-wide on any context → `TestPickPrefersTheMostSpecificTemplate`
- [x] returns null when no active template exists for the type → `TestPickPrefersTheMostSpecificTemplate`
- [x] returns null when the only template is inactive → `TestThemeTemplatesFollowTheirConditions`
- [x] prefers a product-specific header over entire_site on a matching product page → `TestPickPrefersTheMostSpecificTemplate`
- [x] falls back to entire_site header on a product page that has no specific header → `TestPickPrefersTheMostSpecificTemplate`
- [x] prefers wildcard entity over entire_site → `TestPickPrefersTheMostSpecificTemplate`
- [x] prefers exact id over wildcard entity → `TestPickPrefersTheMostSpecificTemplate`
- [x] prefers front_page over entire_site on the homepage → `TestPickPrefersTheMostSpecificTemplate`
- [x] excludes a template when an exclude rule matches the current context → `TestPickPrefersTheMostSpecificTemplate`
- [x] does not exclude a template when the exclude rule does not match → `TestPickPrefersTheMostSpecificTemplate`
- [x] resolves a category-archive-specific header on a category page → `TestPickPrefersTheMostSpecificTemplate`
- [x] does not apply a category header on a different category → `TestPickPrefersTheMostSpecificTemplate`
- [x] resolves an e404 header on the not-found page → `TestPickPrefersTheMostSpecificTemplate`
- [x] does not apply the e404 header on a non-404 page → `TestPickPrefersTheMostSpecificTemplate`
- [x] returns the content array via matchedContent when a template matches → `TestThemeTemplatesFollowTheirConditions`
- [x] returns null from matchedContent when nothing matches → `TestThemeTemplatesFollowTheirConditions`

**Feature/PageBuilder/SaveBuilderContentTest.php** (8 of 8)

- [x] rejects an unauthenticated save → `TestCatalogueChangesNeedPermission`
- [x] forbids a user without cms.update → `TestCatalogueChangesNeedPermission`
- [x] saves valid content and writes a revision → `TestBuildingAPage`
- [x] rejects a payload missing schemaVersion → `TestBuilderRefusesBadContent`
- [x] rejects components with the wrong shape → `TestBuilderRefusesBadContent`
- [x] rejects a tree deeper than the maximum depth → `TestBuilderRefusesBadContent`
- [x] rejects more components than the maximum count → `TestBuilderRefusesBadContent`
- [x] still accepts a valid empty-components document → `TestBuilderRefusesBadContent`

**Feature/Storefront/FormSubmissionTest.php** (11 of 11)

- [x] valid form submission is stored and redirects with success → `TestFormWidget`
- [x] stored submission payload matches submitted fields → `TestFormWidget`
- [x] submission with filled honeypot is silently rejected with no DB record → `TestFormWidget`
- [x] form_key is required → `TestFormWidget`
- [x] form_key must be alpha_dash → `TestFormWidget`
- [x] fields is required → `TestFormWidget`
- [x] empty fields array is rejected → `TestFormWidget`
- [x] individual field values are truncated to 2000 chars → `TestFormWidget`
- [x] form_submissions table exists and ulid is generated on creation → `TestFormWidget`
- [x] form_submissions stores ip_address → `TestFormWidget`
- [x] storefront.forms.submit route exists → `TestFormWidget`

**Feature/Storefront/ThemeConditionsTest.php** (10 of 10)

- [x] serves the site-wide header on the home page → `TestThemeTemplatesFollowTheirConditions`
- [x] serves null header when no template has a matching condition → `TestThemeTemplatesFollowTheirConditions`
- [x] serves the product-specific header on the matching product page → `TestThemeTemplatesFollowTheirConditions`
- [x] does NOT serve the product-specific header on a different product → `TestThemeTemplatesFollowTheirConditions`
- [x] does not serve a header excluded for the current page context → `TestThemeTemplatesFollowTheirConditions`
- [x] denies updateConditions to unauthenticated users with 403 → `TestCatalogueChangesNeedPermission`
- [x] denies updateConditions to an authenticated user without cms.update permission → `TestCatalogueChangesNeedPermission`
- [x] saves conditions for an authorised user → `TestThemeTemplateConditions`
- [x] rejects an invalid rule format in updateConditions → `TestThemeTemplateConditions`
- [x] rejects an invalid mode in updateConditions → `TestThemeTemplateConditions`

**Feature/Storefront/ThemeTemplateResolutionTest.php** (4 of 4)

- [x] renders the entire-site product template on a product page → `TestThemeTemplatesFollowTheirConditions`
- [x] prefers a product-specific template over the entire-site one → `TestThemeTemplatesFollowTheirConditions`
- [x] falls back to an archive template when a category has no own content → `TestBrandAndCategoryPages`
- [x] uses the category own content over the archive template when present → `TestBrandAndCategoryPages`

### Phase 4: Pricing, tax, stock, coupons, shipping, add-ons, cart

**Unit/Addons/AddonConfigurationTest.php** (1 of 6)

- [ ] an empty configuration has no total and an empty-string fingerprint
- [ ] sums price deltas across all selections, including negative ones
- [x] produces the same fingerprint regardless of selection order → `TestFingerprintMatchesPHP`
- [ ] produces a different fingerprint for a different set of options
- [ ] round-trips through toSnapshot/fromSnapshot
- [ ] rehydrates a null or empty snapshot as an empty configuration

**Unit/Addons/AddonPricingServiceTest.php** (0 of 5)

- [ ] returns the base price unchanged for an empty configuration
- [ ] adds a positive price delta to the base price
- [ ] applies a negative price delta as a discount
- [ ] clamps the result at zero when deltas would push it negative
- [ ] sums multiple selections before adding to the base price

**Unit/Addons/SelectedAddonTest.php** (0 of 3)

- [ ] round-trips through toArray/fromArray
- [ ] preserves a null optional sku and linked product id
- [ ] preserves a negative price delta

**Unit/Orders/OrderCalculationTest.php** (0 of 8)

- [ ] sums line totals into the subtotal
- [ ] adds shipping and tax and subtracts discount
- [ ] caps the discount at the subtotal
- [ ] handles an empty cart as zero totals
- [ ] flattens to the persisted minor-unit columns
- [ ] rejects mixed currencies across the inputs
- [ ] rejects a line item priced in a different currency
- [ ] rejects a non-positive quantity

**Unit/Pricing/MoneyTest.php** (5 of 10)

- [x] constructs from minor units and exposes currency → `TestMoneyArithmetic`
- [x] rejects an invalid currency code → `TestMoneyRejectsBadCurrency`
- [x] adds and subtracts same-currency amounts → `TestMoneyArithmetic`
- [x] multiplies by an integer quantity exactly → `TestMoneyArithmetic`
- [x] throws when mixing currencies → `TestMoneyRejectsBadCurrency`
- [ ] rounds rate multiplication half-up by default
- [ ] supports floor and ceiling rounding
- [ ] reports zero and negative correctly
- [ ] compares equality by minor and currency
- [ ] returns the min and max of two amounts

**Feature/Admin/InventoryTest.php** (0 of 10)

- [ ] unauthenticated request is redirected from inventory index
- [ ] user without inventory.view gets 403 on inventory index
- [ ] user with inventory.view gets 200 and correct Inertia component
- [ ] inventory index paginates more than one page of SKUs at 20 per page
- [ ] inventory index paginates variation rows and respects the search filter
- [ ] unauthenticated request is redirected from inventory adjust
- [ ] user without inventory.adjust gets 403 on POST adjust
- [ ] user with inventory.adjust can increase stock by 5
- [ ] delta of zero returns 422 validation error
- [ ] variation adjustment updates the variation stock not the parent product

**Feature/Admin/PickupLocationTest.php** (0 of 12)

- [ ] unauthenticated request is redirected from admin pickup locations index
- [ ] admin without shipping.view gets 403 on pickup locations index
- [ ] admin with shipping.view can access pickup locations index
- [ ] admin without shipping.create gets 403 creating a pickup location
- [ ] admin with shipping.create can create a pickup location
- [ ] rejects a pickup location missing required fields
- [ ] rejects a pickup location with an invalid country code
- [ ] admin without shipping.update gets 403 updating a pickup location
- [ ] admin with shipping.update can update a pickup location
- [ ] admin without shipping.delete gets 403 deleting a pickup location
- [ ] admin with shipping.delete can delete a pickup location
- [ ] soft-deleted pickup locations are excluded from the index list

**Feature/Admin/ProductAddonsTest.php** (9 of 9)

- [x] creating a product with addon groups and options persists both → `TestProductAddons`
- [x] creating a product without addon_groups behaves exactly as before → `TestManagingProducts`
- [x] updating a product syncs existing addon group/option by ulid and adds new ones → `TestProductAddons`
- [x] updating a product soft-deletes addon groups not in the submitted list → `TestProductAddons`
- [x] updating a product soft-deletes addon options not in the submitted list → `TestProductAddons`
- [x] updating a product without the addon_groups key leaves existing groups untouched → `TestProductAddons`
- [x] store validates addon_groups.*.type must be an allowed value → `TestProductFormRefusals`
- [x] store validates addon_groups.*.options.*.price_delta is required and an integer → `TestProductFormRefusals`
- [x] store validates addon_groups.*.options.*.label is required → `TestProductFormRefusals`

**Feature/Admin/ShippingZoneTest.php** (0 of 18)

- [ ] unauthenticated request is redirected from admin shipping zones index
- [ ] admin without shipping.view gets 403 on shipping zones index
- [ ] admin with shipping.view can access shipping zones index
- [ ] admin without shipping.create gets 403 creating a shipping zone
- [ ] admin with shipping.create can create a shipping zone
- [ ] rejects a shipping zone with no regions
- [ ] admin without shipping.update gets 403 updating a shipping zone
- [ ] admin with shipping.update can update a shipping zone
- [ ] admin without shipping.delete gets 403 deleting a shipping zone
- [ ] admin with shipping.delete can delete a shipping zone and its methods cascade
- [ ] admin without shipping.update gets 403 adding a method to a zone
- [ ] admin with shipping.update can add a method to a zone
- [ ] rejects an unknown method_type
- [ ] admin with shipping.update can update a method
- [ ] returns 404 when method does not belong to the given zone
- [ ] admin without shipping.update gets 403 deleting a method
- [ ] admin with shipping.update can delete a method
- [ ] accepts full state names as zone regions

**Feature/Catalogue/AddonConfigurationValidatorTest.php** (9 of 16)

- [x] a valid single selection builds a snapshotted configuration → `TestBuildPricesFromTheDatabase`
- [ ] no selection is valid when no group is required
- [x] duplicate option ids are treated as a single selection → `TestBuildPricesFromTheDatabase`
- [ ] an option id belonging to a different product is rejected
- [x] a non-existent option id is rejected → `TestBuildRejectsBadSelections`
- [ ] an inactive option is treated as unknown
- [x] an unavailable option with managed availability is rejected → `TestBuildRejectsBadSelections`
- [ ] an unavailable option without managed availability is still selectable
- [x] selecting two options in a single-selection group is rejected → `TestBuildRejectsBadSelections`
- [x] a required group with no selection is rejected → `TestBuildRejectsBadSelections`
- [ ] a multiple-selection group enforces min_selections
- [x] a multiple-selection group enforces max_selections → `TestBuildRejectsBadSelections`
- [ ] a multiple-selection group within min/max bounds succeeds
- [x] a bundle option whose linked product is inactive is refused → `TestInactiveLinkedProductIsRefused`
- [ ] option ids submitted as strings are accepted
- [x] a bundle option whose linked product is active is included → `TestBuildPricesFromTheDatabase`

**Feature/Inventory/InventoryReservationTest.php** (0 of 11)

- [ ] reserves stock and records a movement
- [ ] cannot oversell available stock
- [ ] allows reserving up to exactly the available quantity
- [ ] permits backorders beyond on-hand when enabled
- [ ] does not cap reservations when stock is not managed
- [ ] releases reserved stock back to available
- [ ] cannot release more than is reserved
- [ ] commits a reservation by deducting on-hand exactly once
- [ ] cannot commit more than is reserved
- [ ] rejects a non-positive reservation quantity
- [ ] writes an immutable movement row for each reservation operation

**Feature/Orders/TaxServiceTest.php** (0 of 7)

- [ ] returns zero tax when no rates exist
- [ ] applies a single matching rate, rounded half-up
- [ ] ignores rates for a different country
- [ ] applies wildcard (null country) rates everywhere
- [ ] matches state-specific rates only for that state
- [ ] stacks a compound rate on top of the base plus prior tax
- [ ] feeds into the order totals calculator

**Feature/Promotions/CouponRulesTest.php** (0 of 17)

- [ ] product-restricted percent coupon discounts only the eligible line subtotal
- [ ] category-restricted coupon discounts only lines whose categoryIds intersect
- [ ] excluded product lines are not discounted
- [ ] excluded category lines are not discounted
- [ ] exclude_sale_items flag removes on-sale lines from discount calculation
- [ ] fixed_cart coupon larger than eligible subtotal is capped at eligible subtotal
- [ ] BOGO: qty=1 gives zero discount
- [ ] BOGO: qty=2 gives 1 unit free
- [ ] BOGO: qty=3 gives 1 unit free
- [ ] BOGO: qty=4 gives 2 units free
- [ ] BOGO respects product eligibility — ineligible lines are not discounted
- [ ] BOGO respects category eligibility — ineligible category lines not discounted
- [ ] unrestricted percent coupon discounts the whole cart (backward compat)
- [ ] unrestricted fixed_cart coupon applies to whole eligible subtotal
- [ ] BOGO discount never exceeds the eligible subtotal
- [ ] free_shipping coupon type returns zero from calculateDiscountForLines
- [ ] returns zero when no lines are eligible due to product restriction

**Feature/Storefront/CartAddonTest.php** (0 of 12)

- [ ] ignores addon_option_ids when the add-on engine is disabled
- [ ] a product with no add-on groups behaves exactly as before, flag on or off
- [ ] adds the selected add-on price delta to the cart line total
- [ ] adding the same product with the same add-on selection twice merges into one line
- [ ] the same product with a different add-on selection creates a separate line
- [ ] the same product with vs without add-ons creates separate lines
- [ ] rejects an add-on option id belonging to a different product and creates no cart line
- [ ] rejects two selections in a single-selection-mode group
- [ ] merging on login preserves distinct add-on-configured lines as separate rows
- [ ] merging on login merges identical add-on-configured lines by summing quantity
- [ ] refuses to add a product while a required add-on group has no selection
- [ ] the cart shows the current add-on price, and none once the engine is off

**Feature/Storefront/CartTest.php** (3 of 17)

- [x] guest can add a product to cart and item_count reflects quantity → `TestGuestCartMovesToTheUser`
- [ ] adding the same product twice deduplicates into one cart row
- [ ] adding more than available stock is rejected with an error flash and no item is created
- [ ] allows adding beyond stock when backorders are enabled
- [ ] allows adding beyond stock when manage_stock is false
- [ ] update quantity changes the line quantity
- [ ] updating quantity beyond available stock returns error
- [ ] remove deletes the cart line
- [ ] clear empties the cart
- [ ] prevents a user from modifying a cart item belonging to a different cart
- [ ] ignores any price field posted with add — totals come from product record
- [x] authenticated user gets their own cart keyed by user_id not session → `TestGuestCartMovesToTheUser`
- [x] merges guest cart into user cart on login → `TestGuestCartMovesToTheUser`
- [ ] summarize returns zero totals and empty items for a null cart
- [ ] totals reflect server-side prices and correct line totals
- [ ] inactive product cannot be added to cart
- [ ] a variable product cannot be added without choosing a variation

**Feature/Storefront/CouponTest.php** (0 of 13)

- [ ] applying a valid percent coupon reduces discount_total and total
- [ ] applying a fixed_cart coupon caps discount at subtotal
- [ ] invalid code returns error flash and cart coupon_code stays null
- [ ] expired coupon is rejected
- [ ] inactive coupon is rejected
- [ ] min_spend not met is rejected
- [ ] global usage_limit reached is rejected
- [ ] per_customer_limit at limit is rejected for that user
- [ ] removing a coupon clears it and discount returns to zero
- [ ] URL auto-apply via ?coupon=CODE applies the coupon when cart has items
- [ ] redeem increments usage_count and writes a CouponUsage row against the order
- [ ] redeem when usage_limit reached throws CouponException
- [ ] discount is computed from the stored coupon — client cannot inject amount

**Feature/Storefront/ProductPageAddonTest.php** (0 of 6)

- [ ] exposes an empty addonGroups array when the add-on engine is disabled, even if groups exist
- [ ] exposes an empty addonGroups array when the engine is enabled but the product has no groups
- [ ] exposes active groups and options with the shape the PDP add-on selector expects
- [ ] excludes inactive groups and unavailable options
- [ ] shares commerce.buyNowEnabled mirroring the config flag
- [ ] hides an option whose linked product is no longer sold

### Phase 5: Checkout, orders, payments, refunds, emails

**Feature/Admin/RefundTest.php** (0 of 11)

- [ ] unauthenticated request is redirected from refund endpoint
- [ ] user without process_refund permission gets 403
- [ ] full refund: amount_refunded equals total, payment_status becomes refunded, transaction recorded, event dispatched, history added
- [ ] partial refund: payment_status becomes partially_refunded and balance is reduced
- [ ] two partial refunds that together equal the total → payment_status becomes refunded
- [ ] refund exceeding the refundable balance is rejected with error, no state change
- [ ] COD order (gateway does not support refund) is recorded as offline manual refund
- [ ] duplicate submission with the same idempotency_key does not double-refund
- [ ] gateway refund failure leaves amount_refunded unchanged and returns an error
- [ ] show() passes canRefund = true to the Inertia page when user has permission
- [ ] show() passes canRefund = false when user lacks the permission

**Feature/Orders/OrderAddonsAndPickupTest.php** (0 of 3)

- [ ] staff see the add-ons and pickup location of an order
- [ ] customers see the add-ons and pickup location in their account, without internal ids
- [ ] order emails list the add-ons and pickup location, escaped (2 cases)

**Feature/Orders/OrderEmailsTest.php** (0 of 10)

- [ ] placing a COD order queues an OrderConfirmedMail to the billing address email
- [ ] OrderPlaced is dispatched on first checkout submit but NOT re-dispatched on duplicate idempotency key replay
- [ ] transitioning an order to completed dispatches OrderShipped and queues OrderShippedMail
- [ ] OrderShipped event is dispatched when status becomes completed
- [ ] OrderShipped event is NOT dispatched when status changes to a non-completed value
- [ ] refunding an order queues an OrderRefundedMail
- [ ] OrderRefunded event is dispatched after a successful refund
- [ ] listener does not crash when no email address can be resolved on confirmed mail
- [ ] listener does not crash when no email address can be resolved on shipped mail
- [ ] listener does not crash when no email address can be resolved on refunded mail

**Feature/Payments/BillplzGatewayTest.php** (0 of 14)

- [ ] is disabled by default when config key is false
- [ ] is disabled when enabled=true but credentials are missing
- [ ] is disabled when api_key is missing even if other keys are set
- [ ] is enabled when all credentials are set
- [ ] reports name and label
- [ ] supports redirect, webhook, and refund
- [ ] POSTs to sandbox API with correct params and returns redirect result
- [ ] throws PaymentException when Billplz API returns a failure
- [ ] produces the correct HMAC-SHA256 from sorted params
- [ ] includes billplz in enabled() when properly configured
- [ ] excludes billplz from enabled() when config is off
- [ ] always includes billplz in all()
- [ ] checkout with billplz creates pending order and redirects to Billplz URL
- [ ] checkout rejects billplz when gateway is disabled

**Feature/Payments/BillplzWebhookTest.php** (0 of 7)

- [ ] marks order as paid on valid paid callback
- [ ] returns 400 on invalid signature
- [ ] is idempotent — duplicate callback does not double-process
- [ ] rejects callback with wrong amount and leaves order pending
- [ ] does not update order that is already paid (idempotency guard)
- [ ] returns 200 for an unpaid callback (failed/cancelled payment)
- [ ] webhook route is accessible without CSRF token

**Feature/Payments/CodGatewayTest.php** (0 of 17)

- [ ] reports its machine name and human label
- [ ] is enabled by default via config
- [ ] is disabled when config is false
- [ ] reports no capabilities
- [ ] createPayment records a PaymentTransaction with gateway=cod and status=pending
- [ ] createPayment idempotency key is stored in the transaction payload
- [ ] refund() throws UnsupportedCapabilityException
- [ ] handleWebhook() returns an ignored WebhookResult
- [ ] can register and retrieve a gateway by name
- [ ] get() throws PaymentException for an unregistered gateway
- [ ] has() returns true for registered gateway and false for unknown
- [ ] enabled() includes cod when config is on
- [ ] enabled() excludes cod when config is off
- [ ] all() returns every registered gateway regardless of enabled state
- [ ] singleton is registered in the container and returns the same instance
- [ ] placing a COD order creates a payment_transactions row with gateway=cod
- [ ] checkout rejects a payment_method that is not a registered enabled gateway

**Feature/Payments/StripeGatewayTest.php** (0 of 17)

- [ ] is disabled by default (STRIPE_ENABLED=false)
- [ ] is disabled when enabled flag is true but credentials are missing
- [ ] is disabled when secret_key is present but webhook_secret is missing
- [ ] is enabled when flag and all required credentials are set
- [ ] is registered in PaymentGatewayManager
- [ ] reports correct name and label
- [ ] supports webhook and refund but not redirect
- [ ] createPayment posts correct payload to Stripe and returns pending result with client_secret
- [ ] createPayment records a pending PaymentTransaction
- [ ] createPayment throws PaymentException on Stripe HTTP failure
- [ ] refund() posts to Stripe refunds endpoint and records a refund transaction
- [ ] refund() throws PaymentException when order has no payment_reference
- [ ] handleWebhook returns ignored() for unrecognised event types
- [ ] handleWebhook returns invalid when Stripe-Signature header is missing
- [ ] handleWebhook rejects invalid HMAC signature
- [ ] handleWebhook rejects stale timestamp (replay attack prevention)
- [ ] handleWebhook parses payment_intent.succeeded and returns Paid status with meta

**Feature/Payments/StripeWebhookTest.php** (0 of 12)

- [ ] marks order as paid on valid payment_intent.succeeded event
- [ ] records a paid PaymentTransaction after successful webhook
- [ ] creates an OrderStatusHistory entry when order is marked paid
- [ ] returns 400 when Stripe-Signature header is missing
- [ ] returns 400 when Stripe-Signature HMAC is invalid
- [ ] returns 400 when timestamp is stale (older than 300 s)
- [ ] processes duplicate event ID only once (idempotency)
- [ ] rejects event when amount does not match the order total
- [ ] rejects event when currency does not match the order currency
- [ ] returns 200 and makes no state changes for ignored event types
- [ ] does not double-process when the order is already paid
- [ ] finds order via PaymentTransaction reference when order_ulid is absent from metadata

**Feature/Storefront/BuyNowTest.php** (0 of 10)

- [ ] returns 404 when the buy-now flag is disabled
- [ ] buy now never touches the shopper standard cart
- [ ] clears express session state after a successful order, returning to normal checkout afterwards
- [ ] a reused idempotency key with a different buy-now item is rejected
- [ ] rejects a buy-now request for an unknown product
- [ ] rejects a buy-now request exceeding available stock
- [ ] checkout of a buy-now item with add-ons prices and snapshots them correctly
- [ ] a plain checkout shows the standard cart after Buy Now was abandoned
- [ ] logging in during Buy Now keeps the item, separate from the standard cart
- [ ] the shipping quote follows the cart being checked out

**Feature/Storefront/CheckoutAddonTest.php** (0 of 7)

- [ ] checkout includes the add-on price delta in totals and snapshots it on the order item
- [ ] checkout with no add-on selection stores an empty snapshot and unaffected pricing
- [ ] rolls back the entire order when an add-on option is deactivated after adding to cart
- [ ] rolls back the entire order when a required add-on group gains no selection before checkout
- [ ] rolls back the entire order when the add-on engine is disabled but stale cart data would otherwise price it
- [ ] sells at the base price and asks for no add-ons while the engine is off
- [ ] shows the chosen add-ons on the confirmation page without internal ids

**Feature/Storefront/CheckoutTest.php** (0 of 26)

- [ ] guest can place an order with correct totals and structure
- [ ] server ignores any tampered total/subtotal/price fields submitted by the client
- [ ] duplicate submission with same idempotency key returns the same order only once
- [ ] fails when requested quantity exceeds stock
- [ ] fails when second order exhausts remaining stock after first order commits it
- [ ] inventory is committed after a successful order: on_hand decreases and movement row exists
- [ ] applies coupon discount and records coupon usage on the order
- [ ] rolls back the entire order when coupon usage limit is exhausted at the last instant
- [ ] rejects an invalid shipping method and creates no order
- [ ] redirects to cart when cart is empty
- [ ] redirects to cart on checkout submission with empty cart
- [ ] order placer (session) can view the confirmation page
- [ ] a different session cannot view the confirmation page (403)
- [ ] transaction rolls back fully when coupon redeem throws — no order, items, or stock change
- [ ] authenticated user can place an order and view confirmation
- [ ] shipping methods endpoint returns available methods for valid address
- [ ] shipping methods endpoint returns empty array for country with no zone
- [ ] guest can place a pickup order without a shipping address
- [ ] rejects a pickup checkout with no pickup_location_id
- [ ] rejects a pickup checkout with an inactive pickup location
- [ ] ignores billing_same_as_shipping and requires billing details directly for pickup
- [ ] non-pickup checkout still requires a shipping address (regression)
- [ ] a delivery order ignores an empty or leftover pickup location (2 cases)
- [ ] quotes the same shipping, tax and total that the order is charged
- [ ] refuses an order for a variable product without a chosen variation
- [ ] the confirmation page still shows a pickup location that was deleted later

### Phase 6: Users, settings, account, reviews, search, sitemap

**Feature/Admin/ReviewModerationTest.php** (0 of 8)

- [ ] unauthenticated request is redirected from admin reviews index
- [ ] admin without reviews.moderate gets 403 on reviews index
- [ ] admin with reviews.moderate can access reviews index
- [ ] default filter shows only pending reviews
- [ ] admin without reviews.moderate gets 403 on approve
- [ ] admin with reviews.moderate can approve a pending review
- [ ] admin without reviews.moderate gets 403 on delete
- [ ] admin with reviews.moderate can delete a review

**Feature/SitemapTest.php** (0 of 10)

- [ ] returns 200 with application/xml content-type
- [ ] includes a published cms page URL in the sitemap
- [ ] excludes a draft cms page from the sitemap
- [ ] includes an active product URL in the sitemap
- [ ] excludes an inactive product from the sitemap
- [ ] includes an active category URL in the sitemap
- [ ] excludes an inactive category from the sitemap
- [ ] includes an active brand URL in the sitemap
- [ ] excludes an inactive brand from the sitemap
- [ ] returns valid xml with a urlset root element

**Feature/Storefront/AccountTest.php** (0 of 20)

- [ ] redirects unauthenticated requests to login for every account route (4 cases)
- [ ] redirects unauthenticated POST to store address to login
- [ ] dashboard shows only the authenticated user's recent orders
- [ ] dashboard payload never includes ip_address or admin_note
- [ ] orders index shows only the authenticated user's orders
- [ ] orders payload does not include internal fields
- [ ] shows order detail to the owning user
- [ ] denies access to another user's order with 403
- [ ] order detail payload never includes ip_address or admin_note
- [ ] order detail timeline includes customer notes but omits admin note text
- [ ] addresses index lists only the authenticated user's addresses
- [ ] authenticated user can store a new address scoped to themselves
- [ ] unauthenticated POST to store address redirects to login
- [ ] owner can update their own address
- [ ] non-owner cannot update another user's address
- [ ] owner can delete their own address
- [ ] non-owner cannot delete another user's address
- [ ] setting an address as default unsets the previous default of the same type
- [ ] default flag is isolated per type: billing default does not affect shipping defaults
- [ ] details page renders for authenticated user

**Feature/Storefront/ReviewTest.php** (0 of 10)

- [ ] guest submitting a review is redirected to login
- [ ] authenticated user can submit a review which is created pending approval
- [ ] is_verified_purchase is true when user has a paid order containing the product
- [ ] is_verified_purchase is false when user has no paid order for the product
- [ ] pending review is not returned in the product page reviews prop
- [ ] approved review IS returned in the product page reviews prop
- [ ] duplicate review by same user returns a validation error
- [ ] review summary counts only approved reviews
- [ ] review submission fails with invalid rating
- [ ] review submission fails with empty body

**Feature/Storefront/SearchTest.php** (0 of 13)

- [ ] suggest returns matching active products as JSON
- [ ] suggest only returns active products
- [ ] suggest returns empty array when query is shorter than 2 characters
- [ ] suggest returns empty array when no products match
- [ ] suggest caps results at 8 even when more match
- [ ] suggest matches by SKU as well as name
- [ ] search index page renders the Inertia component
- [ ] search index passes the query prop
- [ ] search index returns matching products in the products prop
- [ ] search index excludes inactive products from results
- [ ] search index returns empty products and null pagination for short query
- [ ] search index includes pagination meta when results exist
- [ ] suggest route exists and is reachable

**Feature/Storefront/WishlistTest.php** (1 of 9)

- [ ] unauthenticated toggle redirects to login
- [ ] authenticated toggle adds then removes a wishlist row
- [ ] toggle three times leaves exactly one wishlist row
- [ ] wishlist index shows only the authenticated user items
- [ ] destroying another user wishlist row returns 403
- [x] shared wishlist prop count equals the number of user wishlist rows → `TestWishlistIsShared`
- [ ] compare page loads active products by id query
- [ ] compare page with no ids returns empty products array
- [ ] compare page does not include inactive products

### Phase 7: High traffic

**Feature/Performance/PageCacheTest.php** (0 of 12)

- [ ] returns X-Cache: MISS on first anonymous request and HIT on second
- [ ] serves identical HTML body from cache on HIT
- [ ] never caches authenticated requests
- [ ] never serves a cached page to an authenticated user even if an anonymous request was cached first
- [ ] bypasses cache when the session contains a cart_token
- [ ] never writes a cache entry when the request has a cart_token session
- [ ] bypasses cache when the URL has a query string
- [ ] invalidates the cache version when a Product is saved so next request is a MISS
- [ ] invalidates the cache version when a ProductCategory is saved
- [ ] invalidates the cache version when a ProductBrand is saved
- [ ] does not cache when the master flag is disabled (default)
- [ ] home route is also cached for anonymous clean requests

### Not needed

**Unit/ExampleTest.php** (1 of 1)

- [x] that true is true (not needed: placeholder)

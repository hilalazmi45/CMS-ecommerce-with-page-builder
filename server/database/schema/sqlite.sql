-- The schema the Laravel migrations in database/migrations build. Do not edit: add a Go migration instead.

CREATE TABLE "cache" ("key" varchar not null, "value" text not null, "expiration" integer not null, primary key ("key"));
CREATE INDEX "cache_expiration_index" on "cache" ("expiration");

CREATE TABLE "cache_locks" ("key" varchar not null, "owner" varchar not null, "expiration" integer not null, primary key ("key"));
CREATE INDEX "cache_locks_expiration_index" on "cache_locks" ("expiration");

CREATE TABLE "failed_jobs" ("id" integer primary key autoincrement not null, "uuid" varchar not null, "connection" text not null, "queue" text not null, "payload" text not null, "exception" text not null, "failed_at" datetime not null default CURRENT_TIMESTAMP);
CREATE UNIQUE INDEX "failed_jobs_uuid_unique" on "failed_jobs" ("uuid");

CREATE TABLE "form_submissions" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "form_key" varchar not null, "payload" text not null, "ip_address" varchar, "created_at" datetime not null default CURRENT_TIMESTAMP);
CREATE INDEX "form_submissions_form_key_index" on "form_submissions" ("form_key");
CREATE INDEX "form_submissions_created_at_index" on "form_submissions" ("created_at");
CREATE UNIQUE INDEX "form_submissions_ulid_unique" on "form_submissions" ("ulid");

CREATE TABLE "idempotency_keys" ("id" integer primary key autoincrement not null, "scope" varchar not null, "idempotency_key" varchar not null, "request_fingerprint" varchar not null, "status" varchar not null default 'processing', "response" text, "created_at" datetime, "updated_at" datetime);
CREATE UNIQUE INDEX "idempotency_keys_scope_idempotency_key_unique" on "idempotency_keys" ("scope", "idempotency_key");
CREATE INDEX "idempotency_keys_created_at_index" on "idempotency_keys" ("created_at");

CREATE TABLE "job_batches" ("id" varchar not null, "name" varchar not null, "total_jobs" integer not null, "pending_jobs" integer not null, "failed_jobs" integer not null, "failed_job_ids" text not null, "options" text, "cancelled_at" integer, "created_at" integer not null, "finished_at" integer, primary key ("id"));

CREATE TABLE "jobs" ("id" integer primary key autoincrement not null, "queue" varchar not null, "payload" text not null, "attempts" integer not null, "reserved_at" integer, "available_at" integer not null, "created_at" integer not null);
CREATE INDEX "jobs_queue_index" on "jobs" ("queue");

CREATE TABLE "password_reset_tokens" ("email" varchar not null, "token" varchar not null, "created_at" datetime, primary key ("email"));

CREATE TABLE "permissions" ("id" integer primary key autoincrement not null, "code" varchar not null, "module" varchar not null, "action" varchar not null, "description" text, "created_at" datetime, "updated_at" datetime);
CREATE INDEX "permissions_module_action_index" on "permissions" ("module", "action");
CREATE UNIQUE INDEX "permissions_code_unique" on "permissions" ("code");

CREATE TABLE "pickup_locations" ("id" integer primary key autoincrement not null, "name" varchar not null, "address_line_1" varchar not null, "address_line_2" varchar, "city" varchar not null, "state" varchar, "postcode" varchar, "country" varchar not null, "phone" varchar, "note" text, "is_active" tinyint(1) not null default '1', "created_at" datetime, "updated_at" datetime, "deleted_at" datetime);
CREATE INDEX "pickup_locations_is_active_index" on "pickup_locations" ("is_active");

CREATE TABLE "product_attributes" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "name" varchar not null, "slug" varchar not null, "type" varchar not null default 'select', "is_global" tinyint(1) not null default '1', "sort_order" integer not null default '0', "created_at" datetime, "updated_at" datetime);
CREATE UNIQUE INDEX "product_attributes_ulid_unique" on "product_attributes" ("ulid");
CREATE UNIQUE INDEX "product_attributes_slug_unique" on "product_attributes" ("slug");

CREATE TABLE "sessions" ("id" varchar not null, "user_id" integer, "ip_address" varchar, "user_agent" text, "payload" text not null, "last_activity" integer not null, primary key ("id"));
CREATE INDEX "sessions_user_id_index" on "sessions" ("user_id");
CREATE INDEX "sessions_last_activity_index" on "sessions" ("last_activity");

CREATE TABLE "settings" ("id" integer primary key autoincrement not null, "group" varchar not null default 'general', "key" varchar not null, "value" text, "type" varchar not null default 'string', "is_public" tinyint(1) not null default '0', "created_at" datetime, "updated_at" datetime);
CREATE UNIQUE INDEX "settings_group_key_unique" on "settings" ("group", "key");
CREATE INDEX "settings_group_index" on "settings" ("group");

CREATE TABLE "shipping_zones" ("id" integer primary key autoincrement not null, "name" varchar not null, "regions" text not null, "sort_order" integer not null default '0', "created_at" datetime, "updated_at" datetime);

CREATE TABLE "tax_rates" ("id" integer primary key autoincrement not null, "name" varchar not null, "country" varchar, "state" varchar, "postcode" varchar, "rate" numeric not null, "is_compound" tinyint(1) not null default '0', "priority" integer not null default '0', "created_at" datetime, "updated_at" datetime);
CREATE INDEX "tax_rates_country_state_index" on "tax_rates" ("country", "state");
CREATE INDEX "tax_rates_priority_index" on "tax_rates" ("priority");

CREATE TABLE "users" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "name" varchar not null, "email" varchar not null, "email_verified_at" datetime, "password" varchar not null, "is_active" tinyint(1) not null default '1', "must_change_password" tinyint(1) not null default '0', "last_login_at" datetime, "remember_token" varchar, "created_at" datetime, "updated_at" datetime, "deleted_at" datetime);
CREATE UNIQUE INDEX "users_ulid_unique" on "users" ("ulid");
CREATE UNIQUE INDEX "users_email_unique" on "users" ("email");

CREATE TABLE "activity_logs" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "user_id" integer, "module" varchar not null, "action" varchar not null, "entity_type" varchar, "entity_id" integer, "old_values" text, "new_values" text, "ip_address" varchar, "user_agent" text, "created_at" datetime not null default CURRENT_TIMESTAMP, foreign key("user_id") references "users"("id") on delete set null);
CREATE INDEX "activity_logs_entity_type_entity_id_index" on "activity_logs" ("entity_type", "entity_id");
CREATE INDEX "activity_logs_user_id_index" on "activity_logs" ("user_id");
CREATE INDEX "activity_logs_created_at_index" on "activity_logs" ("created_at");
CREATE UNIQUE INDEX "activity_logs_ulid_unique" on "activity_logs" ("ulid");

CREATE TABLE "builder_revisions" ("id" integer primary key autoincrement not null, "owner_type" varchar not null, "owner_id" integer not null, "content" text not null, "label" varchar, "is_published" tinyint(1) not null default '0', "created_by" integer, "created_at" datetime not null default CURRENT_TIMESTAMP, foreign key("created_by") references "users"("id") on delete set null);
CREATE INDEX "builder_revisions_owner_type_owner_id_created_at_index" on "builder_revisions" ("owner_type", "owner_id", "created_at");

CREATE TABLE "carts" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "user_id" integer, "session_id" varchar, "coupon_code" varchar, "expires_at" datetime, "created_at" datetime, "updated_at" datetime, "type" varchar not null default 'standard', foreign key("user_id") references "users"("id") on delete set null);
CREATE INDEX "carts_user_id_index" on "carts" ("user_id");
CREATE UNIQUE INDEX "carts_ulid_unique" on "carts" ("ulid");
CREATE INDEX "carts_session_id_index" on "carts" ("session_id");
CREATE INDEX "carts_type_index" on "carts" ("type");

CREATE TABLE "cms_pages" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "title" varchar not null, "slug" varchar not null, "status" varchar not null default 'draft', "template" varchar not null default 'default', "meta_title" varchar, "meta_description" text, "og_image" varchar, "published_at" datetime, "scheduled_at" datetime, "created_by" integer, "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, "builder_content" text, foreign key("created_by") references "users"("id") on delete set null);
CREATE INDEX "cms_pages_status_index" on "cms_pages" ("status");
CREATE INDEX "cms_pages_slug_index" on "cms_pages" ("slug");
CREATE UNIQUE INDEX "cms_pages_ulid_unique" on "cms_pages" ("ulid");
CREATE UNIQUE INDEX "cms_pages_slug_unique" on "cms_pages" ("slug");

CREATE TABLE "coupons" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "code" varchar not null, "type" varchar not null, "amount" integer not null default '0', "min_spend" integer, "max_spend" integer, "usage_limit" integer, "usage_count" integer not null default '0', "per_customer_limit" integer, "individual_use" tinyint(1) not null default '0', "exclude_sale_items" tinyint(1) not null default '0', "allowed_emails" text, "expires_at" datetime, "is_active" tinyint(1) not null default '1', "created_by" integer, "created_at" datetime, "updated_at" datetime, foreign key("created_by") references "users"("id") on delete set null);
CREATE INDEX "coupons_code_index" on "coupons" ("code");
CREATE UNIQUE INDEX "coupons_ulid_unique" on "coupons" ("ulid");
CREATE UNIQUE INDEX "coupons_code_unique" on "coupons" ("code");

CREATE TABLE "customer_addresses" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "user_id" integer not null, "type" varchar not null default 'shipping', "label" varchar, "first_name" varchar not null, "last_name" varchar not null, "company" varchar, "address_1" varchar not null, "address_2" varchar, "city" varchar not null, "state" varchar, "postcode" varchar, "country" varchar not null, "phone" varchar, "is_default" tinyint(1) not null default '0', "created_at" datetime, "updated_at" datetime, foreign key("user_id") references "users"("id") on delete cascade);
CREATE INDEX "customer_addresses_user_id_index" on "customer_addresses" ("user_id");
CREATE UNIQUE INDEX "customer_addresses_ulid_unique" on "customer_addresses" ("ulid");

CREATE TABLE "media" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "disk" varchar not null default 'public', "path" varchar not null, "file_name" varchar not null, "mime_type" varchar not null, "extension" varchar not null, "size" integer not null, "width" integer, "height" integer, "alt" varchar, "title" varchar, "collection" varchar, "uploaded_by" integer, "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, "srcset" text, foreign key("uploaded_by") references "users"("id") on delete set null);
CREATE INDEX "media_collection_index" on "media" ("collection");
CREATE INDEX "media_mime_type_index" on "media" ("mime_type");
CREATE INDEX "media_uploaded_by_index" on "media" ("uploaded_by");
CREATE UNIQUE INDEX "media_ulid_unique" on "media" ("ulid");

CREATE TABLE "orders" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "order_number" varchar not null, "user_id" integer, "status" varchar not null default 'pending', "payment_status" varchar not null default 'pending', "payment_method" varchar, "payment_reference" varchar, "currency" varchar not null default 'MYR', "subtotal" integer not null default '0', "discount_total" integer not null default '0', "shipping_total" integer not null default '0', "tax_total" integer not null default '0', "total" integer not null default '0', "amount_refunded" integer not null default '0', "coupon_code" varchar, "shipping_method" varchar, "customer_note" text, "admin_note" text, "ip_address" varchar, "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, foreign key("user_id") references "users"("id") on delete set null);
CREATE INDEX "orders_status_index" on "orders" ("status");
CREATE INDEX "orders_user_id_index" on "orders" ("user_id");
CREATE INDEX "orders_created_at_index" on "orders" ("created_at");
CREATE UNIQUE INDEX "orders_ulid_unique" on "orders" ("ulid");
CREATE UNIQUE INDEX "orders_order_number_unique" on "orders" ("order_number");
CREATE INDEX "orders_user_id_created_at_index" on "orders" ("user_id", "created_at");
CREATE INDEX "orders_status_created_at_index" on "orders" ("status", "created_at");

CREATE TABLE "page_builder_theme_templates" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "name" varchar not null, "type" varchar not null, "content" text not null, "conditions" text, "is_active" tinyint(1) not null default '1', "created_by" integer, "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, foreign key("created_by") references "users"("id") on delete set null);
CREATE UNIQUE INDEX "page_builder_theme_templates_ulid_unique" on "page_builder_theme_templates" ("ulid");

CREATE TABLE "product_attribute_values" ("id" integer primary key autoincrement not null, "attribute_id" integer not null, "value" varchar not null, "slug" varchar not null, "color_hex" varchar, "sort_order" integer not null default '0', foreign key("attribute_id") references "product_attributes"("id") on delete cascade);
CREATE UNIQUE INDEX "product_attribute_values_attribute_id_slug_unique" on "product_attribute_values" ("attribute_id", "slug");

CREATE TABLE "roles" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "name" varchar not null, "slug" varchar not null, "description" text, "level" integer not null default '10', "is_system_role" tinyint(1) not null default '0', "is_custom_role" tinyint(1) not null default '0', "created_by" integer, "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, foreign key("created_by") references "users"("id") on delete set null);
CREATE INDEX "roles_level_index" on "roles" ("level");
CREATE INDEX "roles_is_system_role_index" on "roles" ("is_system_role");
CREATE UNIQUE INDEX "roles_ulid_unique" on "roles" ("ulid");
CREATE UNIQUE INDEX "roles_slug_unique" on "roles" ("slug");

CREATE TABLE "shipping_zone_methods" ("id" integer primary key autoincrement not null, "zone_id" integer not null, "method_type" varchar not null, "title" varchar not null, "cost" integer not null default '0', "conditions" text, "is_active" tinyint(1) not null default '1', "sort_order" integer not null default '0', "created_at" datetime, "updated_at" datetime, foreign key("zone_id") references "shipping_zones"("id") on delete cascade);

CREATE TABLE "cms_page_revisions" ("id" integer primary key autoincrement not null, "page_id" integer not null, "content" text not null, "label" varchar, "created_by" integer, "created_at" datetime not null default CURRENT_TIMESTAMP, foreign key("page_id") references "cms_pages"("id") on delete cascade, foreign key("created_by") references "users"("id") on delete set null);
CREATE INDEX "cms_page_revisions_page_id_created_at_index" on "cms_page_revisions" ("page_id", "created_at");

CREATE TABLE "coupon_usages" ("id" integer primary key autoincrement not null, "coupon_id" integer not null, "order_id" integer not null, "user_id" integer, "discount_amount" integer not null, "used_at" datetime not null default CURRENT_TIMESTAMP, foreign key("coupon_id") references "coupons"("id") on delete cascade, foreign key("order_id") references "orders"("id") on delete cascade, foreign key("user_id") references "users"("id") on delete set null);

CREATE TABLE "order_addresses" ("id" integer primary key autoincrement not null, "order_id" integer not null, "type" varchar not null, "first_name" varchar not null, "last_name" varchar not null, "company" varchar, "address_1" varchar not null, "address_2" varchar, "city" varchar not null, "state" varchar, "postcode" varchar, "country" varchar not null, "phone" varchar, "email" varchar, foreign key("order_id") references "orders"("id") on delete cascade);

CREATE TABLE "order_pickups" ("id" integer primary key autoincrement not null, "order_id" integer not null, "pickup_location_id" integer not null, "created_at" datetime not null default CURRENT_TIMESTAMP, foreign key("order_id") references "orders"("id") on delete cascade, foreign key("pickup_location_id") references "pickup_locations"("id") on delete restrict);

CREATE TABLE "order_status_history" ("id" integer primary key autoincrement not null, "order_id" integer not null, "from_status" varchar, "to_status" varchar not null, "note" text, "is_customer_note" tinyint(1) not null default '0', "created_by" integer, "created_at" datetime not null default CURRENT_TIMESTAMP, foreign key("order_id") references "orders"("id") on delete cascade, foreign key("created_by") references "users"("id") on delete set null);

CREATE TABLE "page_builder_templates" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "name" varchar not null, "type" varchar not null default 'section', "content" text not null, "preview_image_id" integer, "is_global" tinyint(1) not null default '0', "created_by" integer, "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, foreign key("preview_image_id") references "media"("id") on delete set null, foreign key("created_by") references "users"("id") on delete set null);
CREATE UNIQUE INDEX "page_builder_templates_ulid_unique" on "page_builder_templates" ("ulid");

CREATE TABLE "payment_transactions" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "order_id" integer not null, "gateway" varchar not null, "status" varchar not null, "amount" integer not null, "reference" varchar, "payload" text, "created_at" datetime not null default CURRENT_TIMESTAMP, foreign key("order_id") references "orders"("id") on delete cascade);
CREATE UNIQUE INDEX "payment_transactions_ulid_unique" on "payment_transactions" ("ulid");

CREATE TABLE "permission_role" ("id" integer primary key autoincrement not null, "permission_id" integer not null, "role_id" integer not null, foreign key("permission_id") references "permissions"("id") on delete cascade, foreign key("role_id") references "roles"("id") on delete cascade);
CREATE UNIQUE INDEX "permission_role_permission_id_role_id_unique" on "permission_role" ("permission_id", "role_id");

CREATE TABLE "product_brands" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "name" varchar not null, "slug" varchar not null, "description" text, "logo_id" integer, "is_active" tinyint(1) not null default '1', "created_at" datetime, "updated_at" datetime, "builder_content" text, foreign key("logo_id") references "media"("id") on delete set null);
CREATE UNIQUE INDEX "product_brands_ulid_unique" on "product_brands" ("ulid");
CREATE UNIQUE INDEX "product_brands_slug_unique" on "product_brands" ("slug");

CREATE TABLE "product_categories" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "name" varchar not null, "slug" varchar not null, "description" text, "parent_id" integer, "image_id" integer, "sort_order" integer not null default '0', "is_active" tinyint(1) not null default '1', "created_at" datetime, "updated_at" datetime, "builder_content" text, foreign key("parent_id") references "product_categories"("id") on delete set null, foreign key("image_id") references "media"("id") on delete set null);
CREATE UNIQUE INDEX "product_categories_ulid_unique" on "product_categories" ("ulid");
CREATE UNIQUE INDEX "product_categories_slug_unique" on "product_categories" ("slug");
CREATE INDEX "product_categories_parent_id_is_active_index" on "product_categories" ("parent_id", "is_active");

CREATE TABLE "role_user" ("id" integer primary key autoincrement not null, "role_id" integer not null, "user_id" integer not null, "created_at" datetime, "updated_at" datetime, foreign key("role_id") references "roles"("id") on delete cascade, foreign key("user_id") references "users"("id") on delete cascade);
CREATE UNIQUE INDEX "role_user_role_id_user_id_unique" on "role_user" ("role_id", "user_id");

CREATE TABLE "coupon_category_restrictions" ("coupon_id" integer not null, "product_category_id" integer not null, "is_excluded" tinyint(1) not null default '0', foreign key("coupon_id") references "coupons"("id") on delete cascade, foreign key("product_category_id") references "product_categories"("id") on delete cascade, primary key ("coupon_id", "product_category_id"));

CREATE TABLE "products" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "name" varchar not null, "slug" varchar not null, "sku" varchar, "type" varchar not null default ('simple'), "status" varchar not null default ('draft'), "description" text, "short_description" text, "regular_price" integer, "sale_price" integer, "sale_starts_at" datetime, "sale_ends_at" datetime, "tax_status" varchar not null default ('taxable'), "tax_class" varchar not null default (''), "weight" numeric, "length" numeric, "width" numeric, "height" numeric, "is_virtual" tinyint(1) not null default ('0'), "is_downloadable" tinyint(1) not null default ('0'), "is_featured" tinyint(1) not null default ('0'), "visibility" varchar not null default ('public'), "manage_stock" tinyint(1) not null default ('0'), "stock_quantity" integer, "stock_status" varchar not null default ('in_stock'), "backorders" varchar not null default ('no'), "low_stock_amount" integer, "sold_individually" tinyint(1) not null default ('0'), "brand_id" integer, "created_by" integer, "sort_order" integer not null default ('0'), "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, "reserved_quantity" integer not null default ('0'), "meta_title" varchar, "meta_description" text, "og_image_id" integer, foreign key("created_by") references users("id") on delete set null on update no action, foreign key("brand_id") references product_brands("id") on delete set null on update no action, foreign key("og_image_id") references "media"("id") on delete set null);
CREATE INDEX "products_brand_id_index" on "products" ("brand_id");
CREATE UNIQUE INDEX "products_sku_unique" on "products" ("sku");
CREATE UNIQUE INDEX "products_slug_unique" on "products" ("slug");
CREATE INDEX "products_status_index" on "products" ("status");
CREATE INDEX "products_type_index" on "products" ("type");
CREATE UNIQUE INDEX "products_ulid_unique" on "products" ("ulid");
CREATE INDEX "products_status_created_at_index" on "products" ("status", "created_at");
CREATE INDEX "products_brand_id_status_index" on "products" ("brand_id", "status");
CREATE INDEX "products_is_featured_status_index" on "products" ("is_featured", "status");

CREATE TABLE "coupon_product_restrictions" ("coupon_id" integer not null, "product_id" integer not null, "is_excluded" tinyint(1) not null default '0', foreign key("coupon_id") references "coupons"("id") on delete cascade, foreign key("product_id") references "products"("id") on delete cascade, primary key ("coupon_id", "product_id"));

CREATE TABLE "product_addon_groups" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "product_id" integer not null, "name" varchar not null, "type" varchar not null default 'extra', "selection_mode" varchar not null default 'single', "is_required" tinyint(1) not null default '0', "min_selections" integer, "max_selections" integer, "sort_order" integer not null default '0', "is_active" tinyint(1) not null default '1', "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, foreign key("product_id") references "products"("id") on delete cascade);
CREATE INDEX "product_addon_groups_product_id_index" on "product_addon_groups" ("product_id");
CREATE INDEX "product_addon_groups_product_id_sort_order_index" on "product_addon_groups" ("product_id", "sort_order");
CREATE UNIQUE INDEX "product_addon_groups_ulid_unique" on "product_addon_groups" ("ulid");

CREATE TABLE "product_category_product" ("product_id" integer not null, "product_category_id" integer not null, foreign key("product_id") references "products"("id") on delete cascade, foreign key("product_category_id") references "product_categories"("id") on delete cascade, primary key ("product_id", "product_category_id"));

CREATE TABLE "product_images" ("id" integer primary key autoincrement not null, "product_id" integer not null, "media_id" integer not null, "sort_order" integer not null default '0', "is_featured" tinyint(1) not null default '0', foreign key("product_id") references "products"("id") on delete cascade, foreign key("media_id") references "media"("id") on delete cascade);
CREATE UNIQUE INDEX "product_images_product_id_media_id_unique" on "product_images" ("product_id", "media_id");

CREATE TABLE "product_reviews" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "product_id" integer not null, "user_id" integer, "author_name" varchar not null, "rating" integer not null, "title" varchar, "body" text not null, "is_approved" tinyint(1) not null default '0', "is_verified_purchase" tinyint(1) not null default '0', "created_at" datetime, "updated_at" datetime, foreign key("product_id") references "products"("id") on delete cascade, foreign key("user_id") references "users"("id") on delete set null);
CREATE INDEX "product_reviews_product_id_is_approved_index" on "product_reviews" ("product_id", "is_approved");
CREATE INDEX "product_reviews_user_id_product_id_index" on "product_reviews" ("user_id", "product_id");
CREATE UNIQUE INDEX "product_reviews_ulid_unique" on "product_reviews" ("ulid");

CREATE TABLE "product_variations" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "product_id" integer not null, "sku" varchar, "regular_price" integer not null, "sale_price" integer, "sale_starts_at" datetime, "sale_ends_at" datetime, "weight" numeric, "length" numeric, "width" numeric, "height" numeric, "manage_stock" tinyint(1) not null default '0', "stock_quantity" integer, "stock_status" varchar not null default 'in_stock', "backorders" varchar not null default 'no', "attribute_values" text, "image_id" integer, "is_active" tinyint(1) not null default '1', "sort_order" integer not null default '0', "created_at" datetime, "updated_at" datetime, "reserved_quantity" integer not null default '0', foreign key("product_id") references "products"("id") on delete cascade, foreign key("image_id") references "media"("id") on delete set null);
CREATE INDEX "product_variations_product_id_index" on "product_variations" ("product_id");
CREATE UNIQUE INDEX "product_variations_ulid_unique" on "product_variations" ("ulid");
CREATE UNIQUE INDEX "product_variations_sku_unique" on "product_variations" ("sku");

CREATE TABLE "cart_items" ("id" integer primary key autoincrement not null, "cart_id" integer not null, "product_id" integer not null, "variation_id" integer, "quantity" integer not null, "meta" text, "created_at" datetime, "updated_at" datetime, "addon_config" text, "addon_fingerprint" varchar not null default '', "addon_price_delta" integer not null default '0', foreign key("cart_id") references "carts"("id") on delete cascade, foreign key("product_id") references "products"("id") on delete cascade, foreign key("variation_id") references "product_variations"("id") on delete set null);
CREATE UNIQUE INDEX "cart_items_line_identity_unique" on "cart_items" ("cart_id", "product_id", "variation_id", "addon_fingerprint");

CREATE TABLE "inventory_movements" ("id" integer primary key autoincrement not null, "product_id" integer not null, "variation_id" integer, "type" varchar not null, "quantity" integer not null, "stock_after" integer not null, "reference_type" varchar, "reference_id" integer, "note" text, "created_by" integer, "created_at" datetime not null default CURRENT_TIMESTAMP, foreign key("product_id") references "products"("id") on delete cascade, foreign key("variation_id") references "product_variations"("id") on delete set null, foreign key("created_by") references "users"("id") on delete set null);
CREATE INDEX "inventory_movements_product_id_variation_id_index" on "inventory_movements" ("product_id", "variation_id");
CREATE INDEX "inventory_movements_reference_type_reference_id_index" on "inventory_movements" ("reference_type", "reference_id");

CREATE TABLE "order_items" ("id" integer primary key autoincrement not null, "order_id" integer not null, "product_id" integer, "variation_id" integer, "name" varchar not null, "sku" varchar, "quantity" integer not null, "unit_price" integer not null, "subtotal" integer not null, "discount" integer not null default '0', "tax" integer not null default '0', "total" integer not null, "meta" text, "addon_config" text, "addon_price_delta" integer not null default '0', foreign key("order_id") references "orders"("id") on delete cascade, foreign key("product_id") references "products"("id") on delete set null, foreign key("variation_id") references "product_variations"("id") on delete set null);

CREATE TABLE "product_addon_options" ("id" integer primary key autoincrement not null, "ulid" varchar not null, "addon_group_id" integer not null, "label" varchar not null, "sku" varchar, "price_delta" integer not null default '0', "linked_product_id" integer, "is_default" tinyint(1) not null default '0', "manage_availability" tinyint(1) not null default '0', "is_available" tinyint(1) not null default '1', "sort_order" integer not null default '0', "is_active" tinyint(1) not null default '1', "created_at" datetime, "updated_at" datetime, "deleted_at" datetime, foreign key("addon_group_id") references "product_addon_groups"("id") on delete cascade, foreign key("linked_product_id") references "products"("id") on delete set null);
CREATE INDEX "product_addon_options_addon_group_id_index" on "product_addon_options" ("addon_group_id");
CREATE INDEX "product_addon_options_addon_group_id_sort_order_index" on "product_addon_options" ("addon_group_id", "sort_order");
CREATE INDEX "product_addon_options_linked_product_id_index" on "product_addon_options" ("linked_product_id");
CREATE UNIQUE INDEX "product_addon_options_ulid_unique" on "product_addon_options" ("ulid");

CREATE TABLE "wishlists" ("id" integer primary key autoincrement not null, "user_id" integer not null, "product_id" integer not null, "variation_id" integer, "created_at" datetime not null default CURRENT_TIMESTAMP, foreign key("user_id") references "users"("id") on delete cascade, foreign key("product_id") references "products"("id") on delete cascade, foreign key("variation_id") references "product_variations"("id") on delete set null);
CREATE UNIQUE INDEX "wishlists_user_id_product_id_variation_id_unique" on "wishlists" ("user_id", "product_id", "variation_id");
CREATE INDEX "wishlists_user_id_created_at_index" on "wishlists" ("user_id", "created_at");

INSERT INTO migrations (migration, batch) VALUES
('0001_01_01_000000_create_users_table', 1),
('0001_01_01_000001_create_cache_table', 1),
('0001_01_01_000002_create_jobs_table', 1),
('2026_06_26_000001_create_roles_table', 1),
('2026_06_26_000002_create_permissions_table', 1),
('2026_06_26_000003_create_role_user_table', 1),
('2026_06_26_000004_create_permission_role_table', 1),
('2026_06_26_000005_create_activity_logs_table', 1),
('2026_06_26_000006_create_settings_table', 1),
('2026_06_26_000007_create_media_table', 1),
('2026_06_26_001000_create_product_categories_table', 1),
('2026_06_26_001001_create_product_brands_table', 1),
('2026_06_26_001002_create_product_attributes_table', 1),
('2026_06_26_001003_create_products_table', 1),
('2026_06_26_001004_create_product_images_table', 1),
('2026_06_26_001005_create_product_variations_table', 1),
('2026_06_26_001006_create_inventory_movements_table', 1),
('2026_06_26_002000_create_coupons_table', 1),
('2026_06_26_002001_create_shipping_tables', 1),
('2026_06_26_002002_create_orders_table', 1),
('2026_06_26_002003_create_carts_table', 1),
('2026_06_26_003000_create_customer_addresses_table', 1),
('2026_06_26_004000_create_cms_pages_table', 1),
('2026_06_26_005000_create_page_builder_tables', 1),
('2026_06_26_006000_create_builder_system', 1),
('2026_06_27_000001_create_idempotency_keys_table', 1),
('2026_06_27_000002_add_reserved_quantity_to_stock_tables', 1),
('2026_06_27_000003_create_tax_rates_table', 1),
('2026_06_28_000001_create_wishlists_table', 1),
('2026_06_28_000002_create_product_reviews_table', 1),
('2026_06_28_000003_create_form_submissions_table', 1),
('2026_06_28_100001_add_seo_columns_to_products_table', 1),
('2026_06_28_200001_add_composite_indexes_for_query_optimisation', 1),
('2026_06_28_300001_add_srcset_to_media_table', 1),
('2026_07_02_155000_create_pickup_locations_table', 1),
('2026_07_02_162325_create_order_pickups_table', 1),
('2026_07_03_090000_create_product_addon_groups_table', 1),
('2026_07_03_090100_create_product_addon_options_table', 1),
('2026_07_03_100000_add_addon_columns_to_cart_items_table', 1),
('2026_07_03_110000_add_addon_columns_to_order_items_table', 1),
('2026_07_03_120000_add_type_to_carts_table', 1);

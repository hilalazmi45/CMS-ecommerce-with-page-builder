<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('cart_items', function (Blueprint $table) {
            // Snapshot of the validated add-on selection for this line (see
            // App\Domain\Addons\ValueObjects\AddonConfiguration::toSnapshot()).
            $table->json('addon_config')->nullable()->after('meta');

            // Canonical fingerprint of the selection (sorted option ids,
            // sha256-hashed). NOT NULL with a '' default — deliberately never
            // NULL, because MySQL treats each NULL as distinct in a unique
            // index, which would silently defeat deduplication for the
            // common "no add-ons" case.
            $table->string('addon_fingerprint', 64)->default('')->after('addon_config');

            // Cached total price delta (integer minor units) validated and
            // computed at add-to-cart time. Re-validated and re-priced from
            // the database at order placement — never trusted as-is there.
            $table->bigInteger('addon_price_delta')->default(0)->after('addon_fingerprint');
        });

        // Replace the 3-column uniqueness with a 4-column one so identical
        // configurations still merge (qty++) while different ones create a
        // separate line, mirroring the pre-existing product+variation dedup.
        //
        // The new index is added BEFORE the old one is dropped: the old
        // composite unique index (leftmost column cart_id) is silently
        // reused by InnoDB as the supporting index for the cart_id foreign
        // key, so MySQL refuses to drop it unless another leftmost-cart_id
        // index already exists to take over that role.
        //
        // The index is given an explicit short name — Laravel's default
        // auto-generated name for four columns exceeds MySQL's 64-character
        // identifier limit.
        Schema::table('cart_items', function (Blueprint $table) {
            $table->unique(
                ['cart_id', 'product_id', 'variation_id', 'addon_fingerprint'],
                'cart_items_line_identity_unique',
            );
        });

        Schema::table('cart_items', function (Blueprint $table) {
            $table->dropUnique(['cart_id', 'product_id', 'variation_id']);
        });
    }

    public function down(): void
    {
        Schema::table('cart_items', function (Blueprint $table) {
            $table->unique(['cart_id', 'product_id', 'variation_id']);
        });

        Schema::table('cart_items', function (Blueprint $table) {
            $table->dropUnique('cart_items_line_identity_unique');
        });

        Schema::table('cart_items', function (Blueprint $table) {
            $table->dropColumn(['addon_config', 'addon_fingerprint', 'addon_price_delta']);
        });
    }
};

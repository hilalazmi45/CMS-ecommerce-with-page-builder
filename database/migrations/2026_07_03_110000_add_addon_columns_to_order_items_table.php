<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('order_items', function (Blueprint $table) {
            // Immutable snapshot of the add-on selection validated and priced
            // at order placement time (see
            // App\Domain\Addons\ValueObjects\AddonConfiguration::toSnapshot()).
            // No fingerprint column here — unlike cart lines, order lines are
            // never merged/deduplicated.
            $table->json('addon_config')->nullable()->after('meta');
            $table->bigInteger('addon_price_delta')->default(0)->after('addon_config');
        });
    }

    public function down(): void
    {
        Schema::table('order_items', function (Blueprint $table) {
            $table->dropColumn(['addon_config', 'addon_price_delta']);
        });
    }
};

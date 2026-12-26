<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::table('carts', function (Blueprint $table) {
            // 'standard' (the shopper's real shopping cart) or 'express' (an
            // ephemeral single-intent cart built for the Buy Now flow — never
            // returned by CartService::resolve(), only by resolveExpress()).
            // Existing rows default to 'standard', preserving current behaviour.
            $table->string('type', 20)->default('standard')->after('session_id');
            $table->index('type');
        });
    }

    public function down(): void
    {
        Schema::table('carts', function (Blueprint $table) {
            $table->dropIndex(['type']);
            $table->dropColumn('type');
        });
    }
};

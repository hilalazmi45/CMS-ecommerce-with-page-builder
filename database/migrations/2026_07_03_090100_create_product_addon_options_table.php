<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('product_addon_options', function (Blueprint $table) {
            $table->id();
            $table->string('ulid', 26)->unique();
            $table->foreignId('addon_group_id')->constrained('product_addon_groups')->cascadeOnDelete();
            $table->string('label');
            $table->string('sku', 100)->nullable();
            // Integer minor units added to the base unit price. May be negative.
            $table->bigInteger('price_delta')->default(0);
            // Optional bundle link to another product (e.g. a case bundled with a phone).
            $table->foreignId('linked_product_id')->nullable()->constrained('products')->nullOnDelete();
            $table->boolean('is_default')->default(false);
            $table->boolean('manage_availability')->default(false);
            $table->boolean('is_available')->default(true);
            $table->unsignedInteger('sort_order')->default(0);
            $table->boolean('is_active')->default(true);
            $table->timestamps();
            $table->softDeletes();

            $table->index('addon_group_id');
            $table->index(['addon_group_id', 'sort_order']);
            $table->index('linked_product_id');
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('product_addon_options');
    }
};

<?php

declare(strict_types=1);

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration
{
    public function up(): void
    {
        Schema::create('product_addon_groups', function (Blueprint $table) {
            $table->id();
            $table->string('ulid', 26)->unique();
            $table->foreignId('product_id')->constrained()->cascadeOnDelete();
            $table->string('name');
            // Allow-list enforced in Form Request validation: warranty|bundle|extra.
            $table->string('type')->default('extra');
            // Allow-list enforced in Form Request validation: single|multiple.
            $table->string('selection_mode')->default('single');
            $table->boolean('is_required')->default(false);
            $table->unsignedInteger('min_selections')->nullable();
            $table->unsignedInteger('max_selections')->nullable();
            $table->unsignedInteger('sort_order')->default(0);
            $table->boolean('is_active')->default(true);
            $table->timestamps();
            $table->softDeletes();

            $table->index('product_id');
            $table->index(['product_id', 'sort_order']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('product_addon_groups');
    }
};

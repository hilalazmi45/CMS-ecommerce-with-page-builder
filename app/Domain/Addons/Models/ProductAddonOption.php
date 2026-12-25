<?php

declare(strict_types=1);

namespace App\Domain\Addons\Models;

use App\Domain\Catalogue\Models\Product;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\SoftDeletes;
use Illuminate\Support\Str;

/**
 * A single selectable option within a ProductAddonGroup (e.g. "2-Year
 * Extended Warranty" at +RM99). `price_delta` is an integer minor-unit
 * amount added to the product's base unit price when selected; it may be
 * negative. Soft-deleted so historical order/cart snapshots survive removal.
 */
class ProductAddonOption extends Model
{
    use SoftDeletes;

    protected $fillable = [
        'ulid', 'addon_group_id', 'label', 'sku', 'price_delta',
        'linked_product_id', 'is_default', 'manage_availability', 'is_available',
        'sort_order', 'is_active',
    ];

    protected $casts = [
        'price_delta' => 'integer',
        'is_default' => 'boolean',
        'manage_availability' => 'boolean',
        'is_available' => 'boolean',
        'sort_order' => 'integer',
        'is_active' => 'boolean',
    ];

    protected static function booted(): void
    {
        static::creating(function (self $model): void {
            $model->ulid ??= Str::ulid()->toString();
        });
    }

    public function getRouteKeyName(): string
    {
        return 'ulid';
    }

    /** @return BelongsTo<ProductAddonGroup, $this> */
    public function group(): BelongsTo
    {
        return $this->belongsTo(ProductAddonGroup::class, 'addon_group_id');
    }

    /** @return BelongsTo<Product, $this> */
    public function linkedProduct(): BelongsTo
    {
        return $this->belongsTo(Product::class, 'linked_product_id');
    }
}

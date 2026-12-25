<?php

declare(strict_types=1);

namespace App\Domain\Addons\Models;

use App\Domain\Catalogue\Models\Product;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\HasMany;
use Illuminate\Database\Eloquent\SoftDeletes;
use Illuminate\Support\Str;

/**
 * A named group of selectable add-on options attached to a product (e.g.
 * "Warranty" or "Bundle & Save"). Soft-deleted so historical order/cart
 * snapshots referencing an option can still resolve its parent group.
 */
class ProductAddonGroup extends Model
{
    use SoftDeletes;

    protected $fillable = [
        'ulid', 'product_id', 'name', 'type', 'selection_mode',
        'is_required', 'min_selections', 'max_selections', 'sort_order', 'is_active',
    ];

    protected $casts = [
        'is_required' => 'boolean',
        'min_selections' => 'integer',
        'max_selections' => 'integer',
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

    /** @return BelongsTo<Product, $this> */
    public function product(): BelongsTo
    {
        return $this->belongsTo(Product::class);
    }

    /** @return HasMany<ProductAddonOption, $this> */
    public function options(): HasMany
    {
        return $this->hasMany(ProductAddonOption::class, 'addon_group_id')->orderBy('sort_order');
    }
}

<?php

declare(strict_types=1);

namespace App\Domain\Cart\Models;

use App\Domain\Addons\ValueObjects\AddonConfiguration;
use App\Domain\Catalogue\Models\Product;
use App\Domain\Catalogue\Models\ProductVariation;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Support\Carbon;

/**
 * @property int $id
 * @property int $cart_id
 * @property int $product_id
 * @property int|null $variation_id
 * @property int $quantity
 * @property array<string, mixed>|null $meta
 * @property list<array<string, mixed>>|null $addon_config
 * @property string $addon_fingerprint
 * @property int $addon_price_delta
 * @property Carbon|null $created_at
 * @property Carbon|null $updated_at
 * @property-read Cart $cart
 * @property-read Product|null $product
 * @property-read ProductVariation|null $variation
 */
class CartItem extends Model
{
    protected $table = 'cart_items';

    protected $fillable = [
        'cart_id', 'product_id', 'variation_id', 'quantity', 'meta',
        'addon_config', 'addon_fingerprint', 'addon_price_delta',
    ];

    protected $casts = [
        'quantity' => 'integer',
        'meta' => 'array',
        'addon_config' => 'array',
        'addon_price_delta' => 'integer',
    ];

    /** Rehydrate the stored add-on snapshot as a domain value object. */
    public function addonConfiguration(): AddonConfiguration
    {
        return AddonConfiguration::fromSnapshot($this->addon_config);
    }

    public function cart(): BelongsTo
    {
        return $this->belongsTo(Cart::class);
    }

    public function product(): BelongsTo
    {
        return $this->belongsTo(Product::class);
    }

    public function variation(): BelongsTo
    {
        return $this->belongsTo(ProductVariation::class);
    }
}

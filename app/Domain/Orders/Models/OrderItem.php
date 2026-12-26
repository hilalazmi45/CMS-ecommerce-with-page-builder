<?php

declare(strict_types=1);

namespace App\Domain\Orders\Models;

use App\Domain\Addons\ValueObjects\AddonConfiguration;
use App\Domain\Addons\ValueObjects\SelectedAddon;
use App\Domain\Catalogue\Models\Product;
use App\Domain\Catalogue\Models\ProductVariation;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class OrderItem extends Model
{
    protected $table = 'order_items';

    public $timestamps = false;

    protected $fillable = [
        'order_id', 'product_id', 'variation_id', 'name', 'sku',
        'quantity', 'unit_price', 'subtotal', 'discount', 'tax', 'total', 'meta',
        'addon_config', 'addon_price_delta',
    ];

    protected $casts = [
        'quantity' => 'integer',
        'unit_price' => 'integer',
        'subtotal' => 'integer',
        'discount' => 'integer',
        'tax' => 'integer',
        'total' => 'integer',
        'meta' => 'array',
        'addon_config' => 'array',
        'addon_price_delta' => 'integer',
    ];

    /** Rehydrate the purchase-time add-on snapshot as a domain value object. */
    public function addonConfiguration(): AddonConfiguration
    {
        return AddonConfiguration::fromSnapshot($this->addon_config);
    }

    /**
     * The add-ons as shown to the customer, without internal ids.
     *
     * @return list<array{group_name: string, option_label: string, price_delta: int}>
     */
    public function addonRows(): array
    {
        return array_map(fn (SelectedAddon $s): array => [
            'group_name' => $s->groupName,
            'option_label' => $s->optionLabel,
            'price_delta' => $s->priceDelta,
        ], $this->addonConfiguration()->selections);
    }

    public function order(): BelongsTo
    {
        return $this->belongsTo(Order::class);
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

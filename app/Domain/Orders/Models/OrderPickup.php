<?php

declare(strict_types=1);

namespace App\Domain\Orders\Models;

use App\Domain\Shipping\Models\PickupLocation;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;

class OrderPickup extends Model
{
    protected $table = 'order_pickups';

    public $timestamps = false;

    protected $fillable = [
        'order_id', 'pickup_location_id',
    ];

    protected $casts = [
        'created_at' => 'datetime',
    ];

    /** @return BelongsTo<Order, $this> */
    public function order(): BelongsTo
    {
        return $this->belongsTo(Order::class);
    }

    /**
     * Includes deleted locations: past orders must still show where they were collected.
     *
     * @return BelongsTo<PickupLocation, $this>
     */
    public function location(): BelongsTo
    {
        return $this->belongsTo(PickupLocation::class, 'pickup_location_id')->withTrashed();
    }

    /**
     * The pickup point as shown to the customer.
     *
     * @return array<string, string|null>
     */
    public function toCustomerArray(): array
    {
        return $this->location->only([
            'name', 'address_line_1', 'address_line_2', 'city', 'state', 'postcode', 'country', 'phone',
        ]);
    }
}

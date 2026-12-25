<?php

declare(strict_types=1);

namespace App\Domain\Shipping\Models;

use Database\Factories\Domain\Shipping\PickupLocationFactory;
use Illuminate\Database\Eloquent\Factories\Factory;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\SoftDeletes;

class PickupLocation extends Model
{
    /** @use HasFactory<PickupLocationFactory> */
    use HasFactory, SoftDeletes;

    protected $fillable = [
        'name', 'address_line_1', 'address_line_2', 'city', 'state', 'postcode',
        'country', 'phone', 'note', 'is_active',
    ];

    protected $casts = [
        'is_active' => 'boolean',
    ];

    /** @return Factory<self> */
    protected static function newFactory(): Factory
    {
        return PickupLocationFactory::new();
    }
}

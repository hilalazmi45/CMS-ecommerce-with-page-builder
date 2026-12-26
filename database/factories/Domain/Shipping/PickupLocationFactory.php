<?php

declare(strict_types=1);

namespace Database\Factories\Domain\Shipping;

use App\Domain\Shipping\Models\PickupLocation;
use Illuminate\Database\Eloquent\Factories\Factory;

/**
 * @extends Factory<PickupLocation>
 */
class PickupLocationFactory extends Factory
{
    protected $model = PickupLocation::class;

    /** @return array<model-property<PickupLocation>, mixed> */
    public function definition(): array
    {
        return [
            'name' => $this->faker->company().' Store',
            'address_line_1' => $this->faker->streetAddress(),
            'address_line_2' => null,
            'city' => $this->faker->city(),
            'state' => null,
            'postcode' => $this->faker->postcode(),
            'country' => 'MY',
            'phone' => null,
            'note' => null,
            'is_active' => true,
        ];
    }
}

<?php

declare(strict_types=1);

namespace App\Domain\Shipping\Services;

use App\Domain\Shared\Services\ActivityLogger;
use App\Domain\Shipping\Models\PickupLocation;
use Illuminate\Database\Eloquent\Collection;

class PickupLocationService
{
    /** @return Collection<int, PickupLocation> */
    public function list(): Collection
    {
        return PickupLocation::orderBy('name')->get();
    }

    /**
     * Active locations only — for storefront checkout display.
     *
     * @return Collection<int, PickupLocation>
     */
    public function activeList(): Collection
    {
        return PickupLocation::where('is_active', true)->orderBy('name')->get();
    }

    /** @param array<string, mixed> $data */
    public function create(array $data): PickupLocation
    {
        $location = PickupLocation::create($data);

        ActivityLogger::log('shipping', 'location_created', PickupLocation::class, $location->id, null, [
            'name' => $location->name,
        ]);

        return $location;
    }

    /** @param array<string, mixed> $data */
    public function update(PickupLocation $location, array $data): PickupLocation
    {
        $old = ['name' => $location->name];

        $location->update($data);

        ActivityLogger::log('shipping', 'location_updated', PickupLocation::class, $location->id, $old, [
            'name' => $location->name,
        ]);

        return $location;
    }

    public function delete(PickupLocation $location): void
    {
        $name = $location->name;
        $id = $location->id;

        $location->delete();

        ActivityLogger::log('shipping', 'location_deleted', PickupLocation::class, $id, ['name' => $name], null);
    }
}

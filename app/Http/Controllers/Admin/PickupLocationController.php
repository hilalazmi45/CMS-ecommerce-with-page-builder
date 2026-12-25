<?php

declare(strict_types=1);

namespace App\Http\Controllers\Admin;

use App\Domain\Shipping\Models\PickupLocation;
use App\Domain\Shipping\Services\PickupLocationService;
use App\Http\Controllers\Controller;
use App\Http\Requests\Admin\StorePickupLocationRequest;
use App\Http\Requests\Admin\UpdatePickupLocationRequest;
use Illuminate\Http\RedirectResponse;
use Inertia\Inertia;
use Inertia\Response;

class PickupLocationController extends Controller
{
    public function __construct(private PickupLocationService $locations) {}

    public function index(): Response
    {
        $this->authorize('viewAny', PickupLocation::class);

        return Inertia::render('Admin/Shipping/Locations/Index', [
            'locations' => $this->locations->list(),
        ]);
    }

    public function create(): Response
    {
        $this->authorize('create', PickupLocation::class);

        return Inertia::render('Admin/Shipping/Locations/Form');
    }

    public function store(StorePickupLocationRequest $request): RedirectResponse
    {
        $this->locations->create($request->validated());

        return redirect()->route('admin.pickup-locations.index')->with('success', 'Pickup location created.');
    }

    public function edit(PickupLocation $pickupLocation): Response
    {
        $this->authorize('update', $pickupLocation);

        return Inertia::render('Admin/Shipping/Locations/Form', [
            'location' => $pickupLocation,
        ]);
    }

    public function update(UpdatePickupLocationRequest $request, PickupLocation $pickupLocation): RedirectResponse
    {
        $this->locations->update($pickupLocation, $request->validated());

        return back()->with('success', 'Pickup location updated.');
    }

    public function destroy(PickupLocation $pickupLocation): RedirectResponse
    {
        $this->authorize('delete', $pickupLocation);
        $this->locations->delete($pickupLocation);

        return redirect()->route('admin.pickup-locations.index')->with('success', 'Pickup location deleted.');
    }
}

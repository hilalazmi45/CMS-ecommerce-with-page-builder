<?php

declare(strict_types=1);

namespace App\Http\Controllers\Admin;

use App\Domain\Shared\Services\ActivityLogger;
use App\Domain\Shipping\Models\ShippingZone;
use App\Domain\Shipping\Models\ShippingZoneMethod;
use App\Http\Controllers\Controller;
use App\Http\Requests\Admin\StoreShippingZoneMethodRequest;
use App\Http\Requests\Admin\StoreShippingZoneRequest;
use App\Http\Requests\Admin\UpdateShippingZoneMethodRequest;
use App\Http\Requests\Admin\UpdateShippingZoneRequest;
use Illuminate\Http\RedirectResponse;
use Inertia\Inertia;
use Inertia\Response;
use Symfony\Component\HttpKernel\Exception\NotFoundHttpException;

class ShippingController extends Controller
{
    public function index(): Response
    {
        $this->authorize('viewAny', ShippingZone::class);

        return Inertia::render('Admin/Shipping/Index', [
            'zones' => ShippingZone::with('methods')->orderBy('sort_order')->get(),
        ]);
    }

    public function create(): Response
    {
        $this->authorize('create', ShippingZone::class);

        return Inertia::render('Admin/Shipping/Form');
    }

    public function store(StoreShippingZoneRequest $request): RedirectResponse
    {
        $data = $request->validated();

        $zone = ShippingZone::create([
            'name' => $data['name'],
            'regions' => $data['regions'],
            'sort_order' => $data['sort_order'] ?? 0,
        ]);

        ActivityLogger::log('shipping', 'created', ShippingZone::class, $zone->id, null, [
            'name' => $zone->name,
        ]);

        return redirect()->route('admin.shipping-zones.index')->with('success', 'Shipping zone created.');
    }

    public function edit(ShippingZone $zone): Response
    {
        $this->authorize('update', $zone);

        return Inertia::render('Admin/Shipping/Form', [
            'zone' => $zone->load('methods'),
        ]);
    }

    public function update(UpdateShippingZoneRequest $request, ShippingZone $zone): RedirectResponse
    {
        $data = $request->validated();

        $old = ['name' => $zone->name, 'regions' => $zone->regions];

        $zone->update([
            'name' => $data['name'],
            'regions' => $data['regions'],
            'sort_order' => $data['sort_order'] ?? 0,
        ]);

        ActivityLogger::log('shipping', 'updated', ShippingZone::class, $zone->id, $old, [
            'name' => $zone->name,
            'regions' => $zone->regions,
        ]);

        return back()->with('success', 'Shipping zone updated.');
    }

    public function destroy(ShippingZone $zone): RedirectResponse
    {
        $this->authorize('delete', $zone);

        $name = $zone->name;
        $zone->delete();

        ActivityLogger::log('shipping', 'deleted', ShippingZone::class, null, ['name' => $name]);

        return redirect()->route('admin.shipping-zones.index')->with('success', 'Shipping zone deleted.');
    }

    public function storeMethod(StoreShippingZoneMethodRequest $request, ShippingZone $zone): RedirectResponse
    {
        $data = $request->validated();

        $method = $zone->methods()->create([
            'method_type' => $data['method_type'],
            'title' => $data['title'],
            'cost' => $data['cost'],
            'conditions' => $data['conditions'] ?? null,
            'is_active' => $data['is_active'] ?? true,
            'sort_order' => $data['sort_order'] ?? 0,
        ]);

        ActivityLogger::log('shipping', 'method_created', ShippingZoneMethod::class, $method->id, null, [
            'zone_id' => $zone->id,
            'title' => $method->title,
        ]);

        return back()->with('success', 'Shipping method added.');
    }

    public function updateMethod(UpdateShippingZoneMethodRequest $request, ShippingZone $zone, ShippingZoneMethod $method): RedirectResponse
    {
        $this->assertMethodBelongsToZone($zone, $method);

        $data = $request->validated();

        $old = ['title' => $method->title, 'cost' => $method->cost];

        $method->update([
            'method_type' => $data['method_type'],
            'title' => $data['title'],
            'cost' => $data['cost'],
            'conditions' => $data['conditions'] ?? null,
            'is_active' => $data['is_active'] ?? true,
            'sort_order' => $data['sort_order'] ?? 0,
        ]);

        ActivityLogger::log('shipping', 'method_updated', ShippingZoneMethod::class, $method->id, $old, [
            'title' => $method->title,
            'cost' => $method->cost,
        ]);

        return back()->with('success', 'Shipping method updated.');
    }

    public function destroyMethod(ShippingZone $zone, ShippingZoneMethod $method): RedirectResponse
    {
        $this->authorize('update', $zone);
        $this->assertMethodBelongsToZone($zone, $method);

        $title = $method->title;
        $method->delete();

        ActivityLogger::log('shipping', 'method_deleted', ShippingZoneMethod::class, null, [
            'zone_id' => $zone->id,
            'title' => $title,
        ]);

        return back()->with('success', 'Shipping method removed.');
    }

    private function assertMethodBelongsToZone(ShippingZone $zone, ShippingZoneMethod $method): void
    {
        if ($method->zone_id !== $zone->id) {
            throw new NotFoundHttpException;
        }
    }
}

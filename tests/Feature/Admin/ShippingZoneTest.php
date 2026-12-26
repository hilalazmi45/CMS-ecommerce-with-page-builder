<?php

declare(strict_types=1);

use App\Domain\Shipping\Models\ShippingZone;
use App\Domain\Shipping\Models\ShippingZoneMethod;
use App\Models\Permission;
use App\Models\Role;
use App\Models\User;

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function shippingAdminWithPermissions(string ...$codes): User
{
    $user = User::factory()->create();
    $role = Role::factory()->create(['level' => 2]);

    foreach ($codes as $code) {
        $perm = Permission::factory()->code($code)->create();
        $role->permissions()->attach($perm);
    }

    $user->roles()->attach($role);

    return $user;
}

function shippingZone(array $overrides = []): ShippingZone
{
    return ShippingZone::create(array_merge([
        'name' => 'Malaysia',
        'regions' => ['MY'],
        'sort_order' => 0,
    ], $overrides));
}

function shippingZoneMethod(ShippingZone $zone, array $overrides = []): ShippingZoneMethod
{
    return $zone->methods()->create(array_merge([
        'method_type' => 'flat_rate',
        'title' => 'Standard Shipping',
        'cost' => 500,
        'conditions' => null,
        'is_active' => true,
        'sort_order' => 0,
    ], $overrides));
}

// ---------------------------------------------------------------------------
// Index
// ---------------------------------------------------------------------------

it('unauthenticated request is redirected from admin shipping zones index', function () {
    $this->get(route('admin.shipping-zones.index'))
        ->assertRedirect(route('login'));
});

it('admin without shipping.view gets 403 on shipping zones index', function () {
    $user = User::factory()->create();

    $this->actingAs($user)
        ->get(route('admin.shipping-zones.index'))
        ->assertForbidden();
});

it('admin with shipping.view can access shipping zones index', function () {
    $admin = shippingAdminWithPermissions('shipping.view');
    $zone = shippingZone();
    shippingZoneMethod($zone);

    $this->actingAs($admin)
        ->get(route('admin.shipping-zones.index'))
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('Admin/Shipping/Index')
            ->has('zones', 1)
            ->has('zones.0.methods', 1)
        );
});

// ---------------------------------------------------------------------------
// Store zone
// ---------------------------------------------------------------------------

it('admin without shipping.create gets 403 creating a shipping zone', function () {
    $user = User::factory()->create();

    $this->actingAs($user)
        ->post(route('admin.shipping-zones.store'), [
            'name' => 'Singapore',
            'regions' => ['SG'],
        ])
        ->assertForbidden();

    $this->assertDatabaseMissing('shipping_zones', ['name' => 'Singapore']);
});

it('admin with shipping.create can create a shipping zone', function () {
    $admin = shippingAdminWithPermissions('shipping.create');

    $this->actingAs($admin)
        ->post(route('admin.shipping-zones.store'), [
            'name' => 'Singapore',
            'regions' => ['SG'],
            'sort_order' => 1,
        ])
        ->assertRedirect(route('admin.shipping-zones.index'))
        ->assertSessionHas('success');

    $this->assertDatabaseHas('shipping_zones', ['name' => 'Singapore']);
});

it('rejects a shipping zone with no regions', function () {
    $admin = shippingAdminWithPermissions('shipping.create');

    $this->actingAs($admin)
        ->post(route('admin.shipping-zones.store'), [
            'name' => 'Empty Zone',
            'regions' => [],
        ])
        ->assertSessionHasErrors('regions');
});

// ---------------------------------------------------------------------------
// Update zone
// ---------------------------------------------------------------------------

it('admin without shipping.update gets 403 updating a shipping zone', function () {
    $user = User::factory()->create();
    $zone = shippingZone();

    $this->actingAs($user)
        ->patch(route('admin.shipping-zones.update', $zone->id), [
            'name' => 'Renamed',
            'regions' => ['MY'],
        ])
        ->assertForbidden();
});

it('admin with shipping.update can update a shipping zone', function () {
    $admin = shippingAdminWithPermissions('shipping.update');
    $zone = shippingZone();

    $this->actingAs($admin)
        ->patch(route('admin.shipping-zones.update', $zone->id), [
            'name' => 'Renamed Zone',
            'regions' => ['MY', 'SG'],
        ])
        ->assertRedirect()
        ->assertSessionHas('success');

    expect($zone->refresh()->name)->toBe('Renamed Zone');
    expect($zone->regions)->toBe(['MY', 'SG']);
});

// ---------------------------------------------------------------------------
// Delete zone
// ---------------------------------------------------------------------------

it('admin without shipping.delete gets 403 deleting a shipping zone', function () {
    $user = User::factory()->create();
    $zone = shippingZone();

    $this->actingAs($user)
        ->delete(route('admin.shipping-zones.destroy', $zone->id))
        ->assertForbidden();

    $this->assertModelExists($zone);
});

it('admin with shipping.delete can delete a shipping zone and its methods cascade', function () {
    $admin = shippingAdminWithPermissions('shipping.delete');
    $zone = shippingZone();
    $method = shippingZoneMethod($zone);

    $this->actingAs($admin)
        ->delete(route('admin.shipping-zones.destroy', $zone->id))
        ->assertRedirect(route('admin.shipping-zones.index'))
        ->assertSessionHas('success');

    $this->assertModelMissing($zone);
    $this->assertModelMissing($method);
});

// ---------------------------------------------------------------------------
// Methods — store
// ---------------------------------------------------------------------------

it('admin without shipping.update gets 403 adding a method to a zone', function () {
    $user = User::factory()->create();
    $zone = shippingZone();

    $this->actingAs($user)
        ->post(route('admin.shipping-zones.methods.store', $zone->id), [
            'method_type' => 'flat_rate',
            'title' => 'Standard',
            'cost' => 500,
        ])
        ->assertForbidden();
});

it('admin with shipping.update can add a method to a zone', function () {
    $admin = shippingAdminWithPermissions('shipping.update');
    $zone = shippingZone();

    $this->actingAs($admin)
        ->post(route('admin.shipping-zones.methods.store', $zone->id), [
            'method_type' => 'local_pickup',
            'title' => 'Store Pickup',
            'cost' => 0,
            'is_active' => true,
        ])
        ->assertRedirect()
        ->assertSessionHas('success');

    $this->assertDatabaseHas('shipping_zone_methods', [
        'zone_id' => $zone->id,
        'method_type' => 'local_pickup',
        'title' => 'Store Pickup',
    ]);
});

it('rejects an unknown method_type', function () {
    $admin = shippingAdminWithPermissions('shipping.update');
    $zone = shippingZone();

    $this->actingAs($admin)
        ->post(route('admin.shipping-zones.methods.store', $zone->id), [
            'method_type' => 'teleport',
            'title' => 'Instant',
            'cost' => 0,
        ])
        ->assertSessionHasErrors('method_type');
});

// ---------------------------------------------------------------------------
// Methods — update
// ---------------------------------------------------------------------------

it('admin with shipping.update can update a method', function () {
    $admin = shippingAdminWithPermissions('shipping.update');
    $zone = shippingZone();
    $method = shippingZoneMethod($zone);

    $this->actingAs($admin)
        ->patch(route('admin.shipping-zones.methods.update', ['zone' => $zone->id, 'method' => $method->id]), [
            'method_type' => 'flat_rate',
            'title' => 'Express Shipping',
            'cost' => 1200,
            'is_active' => false,
        ])
        ->assertRedirect()
        ->assertSessionHas('success');

    expect($method->refresh()->title)->toBe('Express Shipping');
    expect($method->cost)->toBe(1200);
    expect($method->is_active)->toBeFalse();
});

it('returns 404 when method does not belong to the given zone', function () {
    $admin = shippingAdminWithPermissions('shipping.update');
    $zoneA = shippingZone(['name' => 'Zone A', 'regions' => ['MY']]);
    $zoneB = shippingZone(['name' => 'Zone B', 'regions' => ['SG']]);
    $method = shippingZoneMethod($zoneB);

    $this->actingAs($admin)
        ->patch(route('admin.shipping-zones.methods.update', ['zone' => $zoneA->id, 'method' => $method->id]), [
            'method_type' => 'flat_rate',
            'title' => 'Hijacked',
            'cost' => 100,
        ])
        ->assertNotFound();
});

// ---------------------------------------------------------------------------
// Methods — destroy
// ---------------------------------------------------------------------------

it('admin without shipping.update gets 403 deleting a method', function () {
    $user = User::factory()->create();
    $zone = shippingZone();
    $method = shippingZoneMethod($zone);

    $this->actingAs($user)
        ->delete(route('admin.shipping-zones.methods.destroy', ['zone' => $zone->id, 'method' => $method->id]))
        ->assertForbidden();

    $this->assertModelExists($method);
});

it('admin with shipping.update can delete a method', function () {
    $admin = shippingAdminWithPermissions('shipping.update');
    $zone = shippingZone();
    $method = shippingZoneMethod($zone);

    $this->actingAs($admin)
        ->delete(route('admin.shipping-zones.methods.destroy', ['zone' => $zone->id, 'method' => $method->id]))
        ->assertRedirect()
        ->assertSessionHas('success');

    $this->assertModelMissing($method);
    $this->assertModelExists($zone);
});

it('accepts full state names as zone regions', function () {
    $admin = shippingAdminWithPermissions('shipping.create', 'shipping.update');
    $regions = ['MY:KUALA LUMPUR', 'MY:NEGERI SEMBILAN', 'MY:WILAYAH PERSEKUTUAN PUTRAJAYA'];

    $this->actingAs($admin)
        ->post(route('admin.shipping-zones.store'), ['name' => 'States', 'regions' => $regions])
        ->assertSessionHasNoErrors();

    $zone = ShippingZone::sole();
    expect($zone->regions)->toBe($regions);

    $this->actingAs($admin)
        ->patch(route('admin.shipping-zones.update', $zone), ['name' => 'States', 'regions' => ['MY:PULAU PINANG']])
        ->assertSessionHasNoErrors();
    $this->actingAs($admin)
        ->patch(route('admin.shipping-zones.update', $zone), ['name' => 'States', 'regions' => ['MY:<b>']])
        ->assertSessionHasErrors('regions.0');
});

<?php

declare(strict_types=1);

use App\Domain\Shipping\Models\PickupLocation;
use App\Models\Permission;
use App\Models\Role;
use App\Models\User;

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function pickupLocationAdminWithPermissions(string ...$codes): User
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

// ---------------------------------------------------------------------------
// Index
// ---------------------------------------------------------------------------

it('unauthenticated request is redirected from admin pickup locations index', function () {
    $this->get(route('admin.pickup-locations.index'))
        ->assertRedirect(route('login'));
});

it('admin without shipping.view gets 403 on pickup locations index', function () {
    $user = User::factory()->create();

    $this->actingAs($user)
        ->get(route('admin.pickup-locations.index'))
        ->assertForbidden();
});

it('admin with shipping.view can access pickup locations index', function () {
    $admin = pickupLocationAdminWithPermissions('shipping.view');
    PickupLocation::factory()->create(['name' => 'KL Branch']);

    $this->actingAs($admin)
        ->get(route('admin.pickup-locations.index'))
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->component('Admin/Shipping/Locations/Index')
            ->has('locations', 1)
        );
});

// ---------------------------------------------------------------------------
// Store
// ---------------------------------------------------------------------------

it('admin without shipping.create gets 403 creating a pickup location', function () {
    $user = User::factory()->create();

    $this->actingAs($user)
        ->post(route('admin.pickup-locations.store'), [
            'name' => 'KL Branch',
            'address_line_1' => '1 Jalan Test',
            'city' => 'Kuala Lumpur',
            'country' => 'MY',
        ])
        ->assertForbidden();

    $this->assertDatabaseMissing('pickup_locations', ['name' => 'KL Branch']);
});

it('admin with shipping.create can create a pickup location', function () {
    $admin = pickupLocationAdminWithPermissions('shipping.create');

    $this->actingAs($admin)
        ->post(route('admin.pickup-locations.store'), [
            'name' => 'KL Branch',
            'address_line_1' => '1 Jalan Test',
            'city' => 'Kuala Lumpur',
            'country' => 'MY',
            'is_active' => true,
        ])
        ->assertRedirect(route('admin.pickup-locations.index'))
        ->assertSessionHas('success');

    $this->assertDatabaseHas('pickup_locations', ['name' => 'KL Branch']);
});

it('rejects a pickup location missing required fields', function () {
    $admin = pickupLocationAdminWithPermissions('shipping.create');

    $this->actingAs($admin)
        ->post(route('admin.pickup-locations.store'), [
            'address_line_1' => '',
            'city' => '',
            'country' => '',
        ])
        ->assertSessionHasErrors(['name', 'address_line_1', 'city', 'country']);
});

it('rejects a pickup location with an invalid country code', function () {
    $admin = pickupLocationAdminWithPermissions('shipping.create');

    $this->actingAs($admin)
        ->post(route('admin.pickup-locations.store'), [
            'name' => 'KL Branch',
            'address_line_1' => '1 Jalan Test',
            'city' => 'Kuala Lumpur',
            'country' => 'MYS',
        ])
        ->assertSessionHasErrors('country');
});

// ---------------------------------------------------------------------------
// Update
// ---------------------------------------------------------------------------

it('admin without shipping.update gets 403 updating a pickup location', function () {
    $user = User::factory()->create();
    $location = PickupLocation::factory()->create();

    $this->actingAs($user)
        ->patch(route('admin.pickup-locations.update', $location->id), [
            'name' => 'Renamed',
            'address_line_1' => $location->address_line_1,
            'city' => $location->city,
            'country' => $location->country,
        ])
        ->assertForbidden();
});

it('admin with shipping.update can update a pickup location', function () {
    $admin = pickupLocationAdminWithPermissions('shipping.update');
    $location = PickupLocation::factory()->create(['name' => 'Old Name']);

    $this->actingAs($admin)
        ->patch(route('admin.pickup-locations.update', $location->id), [
            'name' => 'New Name',
            'address_line_1' => $location->address_line_1,
            'city' => $location->city,
            'country' => $location->country,
        ])
        ->assertRedirect()
        ->assertSessionHas('success');

    expect($location->refresh()->name)->toBe('New Name');
});

// ---------------------------------------------------------------------------
// Delete
// ---------------------------------------------------------------------------

it('admin without shipping.delete gets 403 deleting a pickup location', function () {
    $user = User::factory()->create();
    $location = PickupLocation::factory()->create();

    $this->actingAs($user)
        ->delete(route('admin.pickup-locations.destroy', $location->id))
        ->assertForbidden();

    $this->assertModelExists($location);
});

it('admin with shipping.delete can delete a pickup location', function () {
    $admin = pickupLocationAdminWithPermissions('shipping.delete');
    $location = PickupLocation::factory()->create();

    $this->actingAs($admin)
        ->delete(route('admin.pickup-locations.destroy', $location->id))
        ->assertRedirect(route('admin.pickup-locations.index'))
        ->assertSessionHas('success');

    $this->assertSoftDeleted('pickup_locations', ['id' => $location->id]);
});

it('soft-deleted pickup locations are excluded from the index list', function () {
    $admin = pickupLocationAdminWithPermissions('shipping.view', 'shipping.delete');
    $location = PickupLocation::factory()->create();

    $this->actingAs($admin)->delete(route('admin.pickup-locations.destroy', $location->id));

    $this->actingAs($admin)
        ->get(route('admin.pickup-locations.index'))
        ->assertOk()
        ->assertInertia(fn ($page) => $page->has('locations', 0));
});

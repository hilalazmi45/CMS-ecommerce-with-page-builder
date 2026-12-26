<?php

declare(strict_types=1);

use App\Domain\Orders\Mail\OrderConfirmedMail;
use App\Domain\Orders\Mail\OrderShippedMail;
use App\Domain\Orders\Models\Order;
use App\Domain\Orders\Models\OrderItem;
use App\Domain\Orders\Models\OrderPickup;
use App\Domain\Shipping\Models\PickupLocation;
use App\Models\Permission;
use App\Models\Role;
use App\Models\User;

/** A pickup order with one add-on, collected at a location that was deleted since. */
function pickupOrderWithAddon(User $customer): Order
{
    $order = Order::create([
        'user_id' => $customer->id,
        'status' => 'processing',
        'payment_status' => 'paid',
        'payment_method' => 'cod',
        'currency' => 'MYR',
        'subtotal' => 109900,
        'total' => 109900,
    ]);
    OrderItem::create([
        'order_id' => $order->id,
        'name' => 'Television',
        'sku' => 'TV-1',
        'quantity' => 1,
        'unit_price' => 109900,
        'subtotal' => 109900,
        'total' => 109900,
        'addon_config' => [[
            'group_id' => 1, 'option_id' => 2, 'group_name' => 'Warranty', 'option_label' => '2-Year <Extended>',
            'option_sku' => 'W2', 'price_delta' => 9900, 'linked_product_id' => null,
        ]],
        'addon_price_delta' => 9900,
    ]);
    $location = PickupLocation::create([
        'name' => 'KL Branch', 'address_line_1' => '1 Jalan Bukit Bintang', 'city' => 'Kuala Lumpur', 'country' => 'MY', 'is_active' => true,
    ]);
    OrderPickup::create(['order_id' => $order->id, 'pickup_location_id' => $location->id]);
    $location->delete();

    return $order;
}

it('staff see the add-ons and pickup location of an order', function () {
    $staff = User::factory()->create();
    $role = Role::factory()->create(['level' => 2]);
    $role->permissions()->attach(Permission::factory()->code('order.view_all')->create());
    $staff->roles()->attach($role);
    $order = pickupOrderWithAddon(User::factory()->create());

    $this->actingAs($staff)->get(route('admin.orders.show', $order))
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->where('order.items.0.addon_config.0.option_label', '2-Year <Extended>')
            ->where('order.pickup.location.name', 'KL Branch'));
});

it('customers see the add-ons and pickup location in their account, without internal ids', function () {
    $customer = User::factory()->create();
    $order = pickupOrderWithAddon($customer);

    $this->actingAs($customer)->get(route('account.orders.show', $order))
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->where('order.items.0.addons', [
                ['group_name' => 'Warranty', 'option_label' => '2-Year <Extended>', 'price_delta' => 9900],
            ])
            ->where('order.pickup.name', 'KL Branch')
            ->missing('order.pickup.id'));
});

it('order emails list the add-ons and pickup location, escaped', function (string $mailable) {
    $html = (new $mailable(pickupOrderWithAddon(User::factory()->create())))->render();

    expect($html)->toContain('Warranty: 2-Year &lt;Extended&gt;')
        ->toContain('KL Branch')
        ->toContain('1 Jalan Bukit Bintang');
})->with([[OrderConfirmedMail::class], [OrderShippedMail::class]]);

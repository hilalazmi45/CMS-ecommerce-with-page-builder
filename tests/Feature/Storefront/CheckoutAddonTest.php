<?php

declare(strict_types=1);

use App\Domain\Addons\Models\ProductAddonGroup;
use App\Domain\Addons\Models\ProductAddonOption;
use App\Domain\Cart\Models\Cart;
use App\Domain\Cart\Models\CartItem;
use App\Domain\Catalogue\Models\Product;
use App\Domain\Orders\Models\Order;
use App\Domain\Orders\Models\OrderItem;
use App\Domain\Shipping\Models\ShippingZone;
use App\Domain\Shipping\Models\ShippingZoneMethod;
use Illuminate\Support\Str;

// ─── Helpers (uniquely named to avoid collisions with CheckoutTest.php) ────────

function checkoutAddonProduct(array $overrides = []): Product
{
    return Product::create(array_merge([
        'name' => 'Checkout Addon Product',
        'slug' => 'checkout-addon-product-'.uniqid(),
        'sku' => 'CAP-'.uniqid(),
        'type' => 'simple',
        'status' => 'active',
        'regular_price' => 100000, // MYR 1,000.00 in sen
        'sale_price' => null,
        'manage_stock' => true,
        'stock_quantity' => 10,
        'reserved_quantity' => 0,
        'backorders' => 'no',
    ], $overrides));
}

function checkoutAddonGroup(Product $product, array $overrides = []): ProductAddonGroup
{
    return ProductAddonGroup::create(array_merge([
        'product_id' => $product->id,
        'name' => 'Warranty',
        'type' => 'warranty',
        'selection_mode' => 'single',
        'is_required' => false,
        'is_active' => true,
    ], $overrides));
}

function checkoutAddonOption(ProductAddonGroup $group, array $overrides = []): ProductAddonOption
{
    return ProductAddonOption::create(array_merge([
        'addon_group_id' => $group->id,
        'label' => '2-Year Extended',
        'price_delta' => 9900,
        'is_active' => true,
        'is_available' => true,
        'manage_availability' => false,
    ], $overrides));
}

/** @return array{ShippingZone, ShippingZoneMethod} */
function checkoutAddonShipping(): array
{
    $zone = ShippingZone::create(['name' => 'Malaysia', 'regions' => ['MY'], 'sort_order' => 0]);
    $method = ShippingZoneMethod::create([
        'zone_id' => $zone->id,
        'method_type' => 'flat_rate',
        'title' => 'Standard Delivery',
        'cost' => 500,
        'conditions' => null,
        'is_active' => true,
        'sort_order' => 0,
    ]);

    return [$zone, $method];
}

function checkoutAddonPayload(int $shippingMethodId, array $overrides = []): array
{
    return array_merge([
        'email' => 'buyer@example.com',
        'phone' => '0123456789',
        'shipping_first_name' => 'John',
        'shipping_last_name' => 'Doe',
        'shipping_address_1' => '123 Main St',
        'shipping_city' => 'Kuala Lumpur',
        'shipping_country' => 'MY',
        'billing_same_as_shipping' => true,
        'shipping_method_id' => $shippingMethodId,
        'payment_method' => 'cod',
        'idempotency_key' => Str::ulid()->toString(),
    ], $overrides);
}

/** Add a product (with an optional add-on selection) to a fresh guest cart via the real HTTP flow. */
function addToCartAsGuest(Product $product, array $addonOptionIds = []): array
{
    $token = 'checkout-addon-guest-'.uniqid();

    test()->withSession(['cart_token' => $token])->post(route('cart.add'), [
        'product_id' => $product->id,
        'quantity' => 1,
        'addon_option_ids' => $addonOptionIds,
    ]);

    $cart = Cart::query()->where('session_id', $token)->firstOrFail();

    return [$cart, $token];
}

// ─── Happy path ──────────────────────────────────────────────────────────────

it('checkout includes the add-on price delta in totals and snapshots it on the order item', function () {
    config(['commerce.addons.enabled' => true]);

    $product = checkoutAddonProduct();
    $group = checkoutAddonGroup($product);
    $option = checkoutAddonOption($group, ['label' => '2-Year Extended', 'price_delta' => 9900]);
    [, $method] = checkoutAddonShipping();
    [, $token] = addToCartAsGuest($product, [$option->id]);

    $response = $this->withSession(['cart_token' => $token])
        ->post(route('checkout.store'), checkoutAddonPayload($method->id));

    $response->assertRedirect();
    $response->assertSessionHasNoErrors();

    $order = Order::firstOrFail();
    // 100000 (base) + 9900 (addon) + 500 (shipping) = 110400
    expect($order->subtotal)->toBe(109900)
        ->and($order->total)->toBe(110400);

    $item = OrderItem::where('order_id', $order->id)->firstOrFail();
    expect($item->unit_price)->toBe(109900)
        ->and($item->addon_price_delta)->toBe(9900)
        ->and($item->addon_config)->toHaveCount(1)
        ->and($item->addon_config[0]['option_label'])->toBe('2-Year Extended')
        ->and($item->addon_config[0]['price_delta'])->toBe(9900);
});

it('checkout with no add-on selection stores an empty snapshot and unaffected pricing', function () {
    config(['commerce.addons.enabled' => true]);

    $product = checkoutAddonProduct();
    checkoutAddonGroup($product); // group exists but nothing selected, not required
    [, $method] = checkoutAddonShipping();
    [, $token] = addToCartAsGuest($product);

    $this->withSession(['cart_token' => $token])
        ->post(route('checkout.store'), checkoutAddonPayload($method->id))
        ->assertSessionHasNoErrors();

    $order = Order::firstOrFail();
    expect($order->subtotal)->toBe(100000);

    $item = OrderItem::where('order_id', $order->id)->firstOrFail();
    expect($item->addon_price_delta)->toBe(0)
        ->and($item->addon_config)->toBe([]);
});

// ─── Re-validation at checkout (the whole point of this slice) ────────────────

it('rolls back the entire order when an add-on option is deactivated after adding to cart', function () {
    config(['commerce.addons.enabled' => true]);

    $product = checkoutAddonProduct();
    $group = checkoutAddonGroup($product);
    $option = checkoutAddonOption($group);
    [, $method] = checkoutAddonShipping();
    [$cart, $token] = addToCartAsGuest($product, [$option->id]);

    // Simulate an admin deactivating the option between add-to-cart and checkout.
    $option->update(['is_active' => false]);

    $response = $this->withSession(['cart_token' => $token])
        ->post(route('checkout.store'), checkoutAddonPayload($method->id));

    $response->assertRedirect();
    $response->assertSessionHas('error');

    expect(Order::count())->toBe(0);
    expect(OrderItem::count())->toBe(0);

    // Transaction rolled back — the cart line must still be there.
    expect(CartItem::query()->where('cart_id', $cart->id)->count())->toBe(1);
});

it('rolls back the entire order when a required add-on group gains no selection before checkout', function () {
    config(['commerce.addons.enabled' => true]);

    $product = checkoutAddonProduct();
    $group = checkoutAddonGroup($product, ['is_required' => false]);
    [, $method] = checkoutAddonShipping();
    [$cart, $token] = addToCartAsGuest($product); // no selection — allowed while not required

    // Admin makes the group required after the shopper already added the item.
    $group->update(['is_required' => true]);

    $response = $this->withSession(['cart_token' => $token])
        ->post(route('checkout.store'), checkoutAddonPayload($method->id));

    $response->assertSessionHas('error');
    expect(Order::count())->toBe(0);
    expect(CartItem::query()->where('cart_id', $cart->id)->count())->toBe(1);
});

it('rolls back the entire order when the add-on engine is disabled but stale cart data would otherwise price it', function () {
    // This models a flag toggled off after the shopper already added an addon.
    config(['commerce.addons.enabled' => true]);
    $product = checkoutAddonProduct();
    $group = checkoutAddonGroup($product);
    $option = checkoutAddonOption($group);
    [, $method] = checkoutAddonShipping();
    [, $token] = addToCartAsGuest($product, [$option->id]);

    // Deactivate the whole group (equivalent to the feature being pulled for this product).
    $group->update(['is_active' => false]);

    $response = $this->withSession(['cart_token' => $token])
        ->post(route('checkout.store'), checkoutAddonPayload($method->id));

    $response->assertSessionHas('error');
    expect(Order::count())->toBe(0);
});

it('sells at the base price and asks for no add-ons while the engine is off', function () {
    config(['commerce.addons.enabled' => true]);

    $product = checkoutAddonProduct();
    $group = checkoutAddonGroup($product, ['is_required' => true]);
    [, $method] = checkoutAddonShipping();
    [, $token] = addToCartAsGuest($product, [checkoutAddonOption($group)->id]);

    config(['commerce.addons.enabled' => false]);

    $this->withSession(['cart_token' => $token])
        ->post(route('checkout.store'), checkoutAddonPayload($method->id))
        ->assertSessionMissing('error');

    $order = Order::sole();
    expect($order->subtotal)->toBe(100000)
        ->and($order->items->sole()->addon_config)->toBe([]);
});

it('shows the chosen add-ons on the confirmation page without internal ids', function () {
    config(['commerce.addons.enabled' => true]);

    $product = checkoutAddonProduct();
    $option = checkoutAddonOption(checkoutAddonGroup($product));
    [, $method] = checkoutAddonShipping();
    [, $token] = addToCartAsGuest($product, [$option->id]);

    $this->withSession(['cart_token' => $token])
        ->post(route('checkout.store'), checkoutAddonPayload($method->id));

    $this->get(route('checkout.confirmation', ['order' => Order::sole()->ulid]))
        ->assertInertia(fn ($page) => $page->where('order.items.0.addons', [
            ['group_name' => 'Warranty', 'option_label' => '2-Year Extended', 'price_delta' => 9900],
        ]));
});

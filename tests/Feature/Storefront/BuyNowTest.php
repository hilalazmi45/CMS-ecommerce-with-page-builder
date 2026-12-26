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
use App\Models\User;
use Illuminate\Support\Str;

// ─── Helpers (uniquely named to avoid collisions with other checkout tests) ───

function buyNowProduct(array $overrides = []): Product
{
    return Product::create(array_merge([
        'name' => 'Buy Now Product',
        'slug' => 'buy-now-product-'.uniqid(),
        'sku' => 'BNP-'.uniqid(),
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

/** @return array{ShippingZone, ShippingZoneMethod} */
function buyNowShipping(): array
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

function buyNowCheckoutPayload(int $shippingMethodId, array $overrides = []): array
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
        'express' => true,
    ], $overrides);
}

// ─── Flag off ────────────────────────────────────────────────────────────────

it('returns 404 when the buy-now flag is disabled', function () {
    config(['commerce.buy_now.enabled' => false]);

    $product = buyNowProduct();

    $response = $this->post(route('buy-now.store'), [
        'product_id' => $product->id,
        'quantity' => 1,
    ]);

    $response->assertNotFound();
    expect(Cart::count())->toBe(0);
});

// ─── Happy path — isolation from the shopper's real cart ──────────────────────

it('buy now never touches the shopper standard cart', function () {
    config(['commerce.buy_now.enabled' => true]);

    $standardProduct = buyNowProduct(['name' => 'In My Cart']);
    $buyNowItem = buyNowProduct(['name' => 'Buying This Now']);
    [, $method] = buyNowShipping();

    $token = 'buy-now-guest-'.uniqid();
    $session = ['cart_token' => $token];

    // Shopper already has something in their real cart.
    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $standardProduct->id, 'quantity' => 3,
    ]);
    $standardCart = Cart::query()->where('session_id', $token)->firstOrFail();
    expect(CartItem::query()->where('cart_id', $standardCart->id)->count())->toBe(1);

    // Buy Now a different product.
    $this->withSession($session)->post(route('buy-now.store'), [
        'product_id' => $buyNowItem->id, 'quantity' => 1,
    ])->assertRedirect(route('checkout.index', ['express' => 1]));

    // The standard cart is completely unaffected.
    expect(CartItem::query()->where('cart_id', $standardCart->id)->count())->toBe(1);
    expect(CartItem::query()->where('cart_id', $standardCart->id)->first()->product_id)->toBe($standardProduct->id);

    // Checkout page now shows the express item only.
    $this->withSession($session)->get(route('checkout.index', ['express' => 1]))
        ->assertOk()
        ->assertInertia(fn ($page) => $page
            ->has('cart.items', 1)
            ->where('cart.items.0.product_id', $buyNowItem->id));

    // Completing checkout places an order for the express item only, and the
    // standard cart still has its original line afterwards.
    $this->withSession($session)->post(route('checkout.store'), buyNowCheckoutPayload($method->id));

    expect(Order::count())->toBe(1);
    expect(OrderItem::first()->product_id)->toBe($buyNowItem->id);
    expect(CartItem::query()->where('cart_id', $standardCart->id)->count())->toBe(1);
});

it('clears express session state after a successful order, returning to normal checkout afterwards', function () {
    config(['commerce.buy_now.enabled' => true]);

    $product = buyNowProduct();
    [, $method] = buyNowShipping();
    $token = 'buy-now-clears-'.uniqid();
    $session = ['cart_token' => $token];

    $this->withSession($session)->post(route('buy-now.store'), [
        'product_id' => $product->id, 'quantity' => 1,
    ]);
    $this->withSession($session)->post(route('checkout.store'), buyNowCheckoutPayload($method->id))
        ->assertSessionHasNoErrors();

    expect(Order::count())->toBe(1);

    $this->withSession($session)->get(route('checkout.index'))
        ->assertRedirect(route('cart.index'))
        ->assertSessionMissing('error');

    // Going back to the Buy Now checkout says why there is nothing to pay for.
    $this->withSession($session)->get(route('checkout.index', ['express' => 1]))
        ->assertRedirect(route('cart.index'))
        ->assertSessionHas('error');
});

// ─── Idempotency ─────────────────────────────────────────────────────────────

it('a reused idempotency key with a different buy-now item is rejected', function () {
    config(['commerce.buy_now.enabled' => true]);

    $productA = buyNowProduct(['name' => 'A']);
    $productB = buyNowProduct(['name' => 'B']);
    [, $method] = buyNowShipping();
    $token = 'buy-now-idem-'.uniqid();
    $session = ['cart_token' => $token];
    $sharedKey = Str::ulid()->toString();

    // First Buy Now + checkout for product A succeeds.
    $this->withSession($session)->post(route('buy-now.store'), ['product_id' => $productA->id, 'quantity' => 1]);
    $this->withSession($session)
        ->post(route('checkout.store'), buyNowCheckoutPayload($method->id, ['idempotency_key' => $sharedKey]))
        ->assertSessionHasNoErrors();

    expect(Order::count())->toBe(1);

    // Second Buy Now for a DIFFERENT product, reusing the SAME idempotency key.
    $this->withSession($session)->post(route('buy-now.store'), ['product_id' => $productB->id, 'quantity' => 1]);
    $response = $this->withSession($session)
        ->post(route('checkout.store'), buyNowCheckoutPayload($method->id, ['idempotency_key' => $sharedKey]));

    $response->assertSessionHas('error');
    // Still only the first order — the conflicting reuse created nothing.
    expect(Order::count())->toBe(1);
});

// ─── Validation / stock ────────────────────────────────────────────────────────

it('rejects a buy-now request for an unknown product', function () {
    config(['commerce.buy_now.enabled' => true]);

    $response = $this->post(route('buy-now.store'), ['product_id' => 999999, 'quantity' => 1]);

    $response->assertSessionHasErrors('product_id');
    expect(Cart::count())->toBe(0);
});

it('rejects a buy-now request exceeding available stock', function () {
    config(['commerce.buy_now.enabled' => true]);

    $product = buyNowProduct(['stock_quantity' => 1]);
    $token = 'buy-now-stock-'.uniqid();

    $response = $this->withSession(['cart_token' => $token])
        ->post(route('buy-now.store'), ['product_id' => $product->id, 'quantity' => 5]);

    $response->assertSessionHas('error');

    $cart = Cart::query()->where('session_id', $token)->first();
    expect($cart === null || $cart->items()->count() === 0)->toBeTrue();
});

// ─── Add-ons through the express path (full integration) ──────────────────────

it('checkout of a buy-now item with add-ons prices and snapshots them correctly', function () {
    config(['commerce.buy_now.enabled' => true, 'commerce.addons.enabled' => true]);

    $product = buyNowProduct();
    $group = ProductAddonGroup::create([
        'product_id' => $product->id,
        'name' => 'Warranty',
        'type' => 'warranty',
        'selection_mode' => 'single',
        'is_active' => true,
    ]);
    $option = ProductAddonOption::create([
        'addon_group_id' => $group->id,
        'label' => '2-Year Extended',
        'price_delta' => 9900,
        'is_active' => true,
        'is_available' => true,
    ]);
    [, $method] = buyNowShipping();
    $token = 'buy-now-addon-'.uniqid();
    $session = ['cart_token' => $token];

    $this->withSession($session)->post(route('buy-now.store'), [
        'product_id' => $product->id,
        'quantity' => 1,
        'addon_option_ids' => [$option->id],
    ])->assertRedirect(route('checkout.index', ['express' => 1]));

    $this->withSession($session)
        ->post(route('checkout.store'), buyNowCheckoutPayload($method->id))
        ->assertSessionHasNoErrors();

    $order = Order::firstOrFail();
    expect($order->subtotal)->toBe(109900);

    $item = OrderItem::where('order_id', $order->id)->firstOrFail();
    expect($item->addon_price_delta)->toBe(9900)
        ->and($item->addon_config[0]['option_label'])->toBe('2-Year Extended');
});

// ─── Leaving and resuming ─────────────────────────────────────────────────────

it('a plain checkout shows the standard cart after Buy Now was abandoned', function () {
    config(['commerce.buy_now.enabled' => true]);

    $inCart = buyNowProduct(['name' => 'In My Cart']);
    $abandoned = buyNowProduct(['name' => 'Abandoned']);
    [, $method] = buyNowShipping();
    $session = ['cart_token' => 'buy-now-abandon-'.uniqid()];

    $this->withSession($session)->post(route('cart.add'), ['product_id' => $inCart->id, 'quantity' => 1]);
    $this->withSession($session)->post(route('buy-now.store'), ['product_id' => $abandoned->id, 'quantity' => 1]);

    $this->withSession($session)->get(route('checkout.index'))
        ->assertInertia(fn ($page) => $page
            ->where('express', false)
            ->has('cart.items', 1)
            ->where('cart.items.0.product_id', $inCart->id));

    $this->withSession($session)
        ->post(route('checkout.store'), buyNowCheckoutPayload($method->id, ['express' => false]))
        ->assertSessionHasNoErrors();

    expect(OrderItem::sole()->product_id)->toBe($inCart->id);
});

it('logging in during Buy Now keeps the item, separate from the standard cart', function () {
    config(['commerce.buy_now.enabled' => true]);

    $inCart = buyNowProduct(['name' => 'In My Cart']);
    $buying = buyNowProduct(['name' => 'Buying This Now']);
    $older = buyNowProduct(['name' => 'Older Buy Now']);
    $user = User::factory()->create();

    // The user has an unfinished Buy Now from an earlier visit and no standard cart.
    $oldExpress = Cart::create(['user_id' => $user->id, 'type' => 'express']);
    CartItem::create(['cart_id' => $oldExpress->id, 'product_id' => $older->id, 'quantity' => 1]);

    $this->withSession(['cart_token' => 'buy-now-login-'.uniqid()])
        ->post(route('cart.add'), ['product_id' => $inCart->id, 'quantity' => 1]);
    $this->post(route('buy-now.store'), ['product_id' => $buying->id, 'quantity' => 1]);
    $this->post(route('login'), ['email' => $user->email, 'password' => 'password']);
    $this->assertAuthenticatedAs($user);

    $this->get(route('checkout.index', ['express' => 1]))
        ->assertInertia(fn ($page) => $page
            ->has('cart.items', 1)
            ->where('cart.items.0.product_id', $buying->id));

    $this->get(route('cart.index'))
        ->assertInertia(fn ($page) => $page
            ->has('cart.items', 1)
            ->where('cart.items.0.product_id', $inCart->id));

    expect(Cart::where('user_id', $user->id)->pluck('type')->sort()->values()->all())
        ->toBe(['express', 'standard']);
});

it('the shipping quote follows the cart being checked out', function () {
    config(['commerce.buy_now.enabled' => true]);

    $inCart = buyNowProduct(['regular_price' => 1000]);
    $buying = buyNowProduct(['regular_price' => 100000]);
    buyNowShipping();
    $session = ['cart_token' => 'buy-now-quote-'.uniqid()];

    $this->withSession($session)->post(route('cart.add'), ['product_id' => $inCart->id, 'quantity' => 1]);
    $this->withSession($session)->post(route('buy-now.store'), ['product_id' => $buying->id, 'quantity' => 1]);

    $this->withSession($session)
        ->postJson(route('checkout.shipping-methods'), ['country' => 'MY'])
        ->assertJsonPath('0.order_total', 1500);
    $this->withSession($session)
        ->postJson(route('checkout.shipping-methods'), ['country' => 'MY', 'express' => true])
        ->assertJsonPath('0.order_total', 100500);
});

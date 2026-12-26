<?php

declare(strict_types=1);

use App\Domain\Addons\Models\ProductAddonGroup;
use App\Domain\Addons\Models\ProductAddonOption;
use App\Domain\Cart\Models\Cart;
use App\Domain\Cart\Models\CartItem;
use App\Domain\Cart\Services\CartService;
use App\Domain\Catalogue\Models\Product;
use App\Models\User;

// ─── Helpers (uniquely named to avoid collisions with other test files) ───────

function makeCartAddonProduct(array $overrides = []): Product
{
    return Product::create(array_merge([
        'name' => 'Addon Cart Product',
        'slug' => 'addon-cart-product-'.uniqid(),
        'sku' => 'ACP-'.uniqid(),
        'type' => 'simple',
        'status' => 'active',
        'regular_price' => 100000, // MYR 1,000.00 in sen
        'sale_price' => null,
        'manage_stock' => false,
        'stock_quantity' => null,
        'backorders' => 'no',
    ], $overrides));
}

function makeCartAddonGroup(Product $product, array $overrides = []): ProductAddonGroup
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

function makeCartAddonOption(ProductAddonGroup $group, array $overrides = []): ProductAddonOption
{
    return ProductAddonOption::create(array_merge([
        'addon_group_id' => $group->id,
        'label' => 'No warranty',
        'price_delta' => 0,
        'is_active' => true,
        'is_available' => true,
        'manage_availability' => false,
    ], $overrides));
}

function cartAddonGuestSession(string $token): array
{
    return ['cart_token' => $token];
}

// ─── Backward compatibility (flag off, the default) ────────────────────────────

it('ignores addon_option_ids when the add-on engine is disabled', function () {
    config(['commerce.addons.enabled' => false]);

    $product = makeCartAddonProduct();
    $group = makeCartAddonGroup($product);
    $option = makeCartAddonOption($group, ['price_delta' => 9900]);
    $token = 'flag-off-'.uniqid();

    $response = $this->withSession(cartAddonGuestSession($token))
        ->post(route('cart.add'), [
            'product_id' => $product->id,
            'quantity' => 1,
            'addon_option_ids' => [$option->id],
        ]);

    $response->assertRedirect();
    $response->assertSessionHas('success');

    $cart = Cart::query()->where('session_id', $token)->firstOrFail();
    $item = CartItem::query()->where('cart_id', $cart->id)->firstOrFail();

    expect($item->addon_fingerprint)->toBe('')
        ->and($item->addon_config)->toBe([])
        ->and($item->addon_price_delta)->toBe(0);

    $summary = app(CartService::class)->summarize($cart);
    expect($summary['items'][0]['unit_price'])->toBe(100000); // base price only
});

it('a product with no add-on groups behaves exactly as before, flag on or off', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $token = 'no-addons-'.uniqid();

    $this->withSession(cartAddonGuestSession($token))
        ->post(route('cart.add'), ['product_id' => $product->id, 'quantity' => 1])
        ->assertSessionHas('success');

    $cart = Cart::query()->where('session_id', $token)->firstOrFail();
    $item = CartItem::query()->where('cart_id', $cart->id)->firstOrFail();

    expect($item->addon_fingerprint)->toBe('')
        ->and($item->addon_price_delta)->toBe(0);
});

// ─── Flag on — happy path ───────────────────────────────────────────────────

it('adds the selected add-on price delta to the cart line total', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $group = makeCartAddonGroup($product);
    $option = makeCartAddonOption($group, ['label' => '2-Year Extended', 'price_delta' => 9900]);
    $token = 'priced-'.uniqid();

    $this->withSession(cartAddonGuestSession($token))
        ->post(route('cart.add'), [
            'product_id' => $product->id,
            'quantity' => 1,
            'addon_option_ids' => [$option->id],
        ])
        ->assertSessionHas('success');

    $cart = Cart::query()->where('session_id', $token)->firstOrFail();
    $summary = app(CartService::class)->summarize($cart);

    expect($summary['items'][0]['unit_price'])->toBe(109900) // 100000 + 9900
        ->and($summary['items'][0]['addons'])->toHaveCount(1)
        ->and($summary['items'][0]['addons'][0]['option_label'])->toBe('2-Year Extended')
        ->and($summary['items'][0]['addons'][0]['price_delta'])->toBe(9900);
});

// ─── Dedup / merge semantics ─────────────────────────────────────────────────

it('adding the same product with the same add-on selection twice merges into one line', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $group = makeCartAddonGroup($product);
    $option = makeCartAddonOption($group, ['price_delta' => 5000]);
    $token = 'same-config-'.uniqid();
    $session = cartAddonGuestSession($token);

    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 1, 'addon_option_ids' => [$option->id],
    ]);
    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 2, 'addon_option_ids' => [$option->id],
    ]);

    $cart = Cart::query()->where('session_id', $token)->firstOrFail();
    $items = CartItem::query()->where('cart_id', $cart->id)->get();

    expect($items)->toHaveCount(1)
        ->and($items[0]->quantity)->toBe(3);
});

it('the same product with a different add-on selection creates a separate line', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $group = makeCartAddonGroup($product);
    $optionA = makeCartAddonOption($group, ['label' => 'No warranty', 'price_delta' => 0]);
    $optionB = makeCartAddonOption($group, ['label' => '2-Year Extended', 'price_delta' => 9900]);
    $token = 'diff-config-'.uniqid();
    $session = cartAddonGuestSession($token);

    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 1, 'addon_option_ids' => [$optionA->id],
    ]);
    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 1, 'addon_option_ids' => [$optionB->id],
    ]);

    $cart = Cart::query()->where('session_id', $token)->firstOrFail();
    expect(CartItem::query()->where('cart_id', $cart->id)->count())->toBe(2);
});

it('the same product with vs without add-ons creates separate lines', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $group = makeCartAddonGroup($product);
    $option = makeCartAddonOption($group, ['price_delta' => 9900]);
    $token = 'with-without-'.uniqid();
    $session = cartAddonGuestSession($token);

    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 1,
    ]);
    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 1, 'addon_option_ids' => [$option->id],
    ]);

    $cart = Cart::query()->where('session_id', $token)->firstOrFail();
    $items = CartItem::query()->where('cart_id', $cart->id)->get();

    expect($items)->toHaveCount(2)
        ->and($items->pluck('addon_fingerprint')->unique())->toHaveCount(2);
});

// ─── Validation / tampering ──────────────────────────────────────────────────

it('rejects an add-on option id belonging to a different product and creates no cart line', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $otherProduct = makeCartAddonProduct();
    $otherGroup = makeCartAddonGroup($otherProduct);
    $foreignOption = makeCartAddonOption($otherGroup);
    $token = 'tampered-'.uniqid();

    $response = $this->withSession(cartAddonGuestSession($token))
        ->post(route('cart.add'), [
            'product_id' => $product->id,
            'quantity' => 1,
            'addon_option_ids' => [$foreignOption->id],
        ]);

    $response->assertRedirect();
    $response->assertSessionHas('error');
    $this->assertDatabaseMissing('cart_items', ['product_id' => $product->id]);
});

it('rejects two selections in a single-selection-mode group', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $group = makeCartAddonGroup($product, ['selection_mode' => 'single']);
    $a = makeCartAddonOption($group, ['label' => 'A']);
    $b = makeCartAddonOption($group, ['label' => 'B']);
    $token = 'too-many-'.uniqid();

    $response = $this->withSession(cartAddonGuestSession($token))
        ->post(route('cart.add'), [
            'product_id' => $product->id,
            'quantity' => 1,
            'addon_option_ids' => [$a->id, $b->id],
        ]);

    $response->assertSessionHas('error');
    $this->assertDatabaseMissing('cart_items', ['product_id' => $product->id]);
});

// ─── Merge on login ──────────────────────────────────────────────────────────

it('merging on login preserves distinct add-on-configured lines as separate rows', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $group = makeCartAddonGroup($product);
    $optionA = makeCartAddonOption($group, ['label' => 'No warranty', 'price_delta' => 0]);
    $optionB = makeCartAddonOption($group, ['label' => '2-Year Extended', 'price_delta' => 9900]);

    $user = User::factory()->create();
    $guestToken = 'merge-addon-'.uniqid();

    $session = cartAddonGuestSession($guestToken);
    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 1, 'addon_option_ids' => [$optionA->id],
    ]);
    $this->withSession($session)->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 1, 'addon_option_ids' => [$optionB->id],
    ]);

    $this->withSession(['cart_token' => $guestToken])
        ->post(route('login'), ['email' => $user->email, 'password' => 'password']);

    $userCart = Cart::query()->where('user_id', $user->id)->firstOrFail();
    $items = CartItem::query()->where('cart_id', $userCart->id)->get();

    expect($items)->toHaveCount(2)
        ->and($items->pluck('addon_fingerprint')->unique())->toHaveCount(2);
});

it('merging on login merges identical add-on-configured lines by summing quantity', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $group = makeCartAddonGroup($product);
    $option = makeCartAddonOption($group, ['price_delta' => 9900]);

    $user = User::factory()->create();
    $userCart = Cart::create(['user_id' => $user->id]);

    // Pre-existing item in the user's cart with the SAME add-on configuration.
    $existingConfig = [[
        'group_id' => $group->id,
        'option_id' => $option->id,
        'group_name' => $group->name,
        'option_label' => $option->label,
        'option_sku' => $option->sku,
        'price_delta' => $option->price_delta,
        'linked_product_id' => null,
    ]];
    $fingerprint = hash('sha256', (string) $option->id);
    CartItem::create([
        'cart_id' => $userCart->id,
        'product_id' => $product->id,
        'variation_id' => null,
        'quantity' => 2,
        'addon_config' => $existingConfig,
        'addon_fingerprint' => $fingerprint,
        'addon_price_delta' => $option->price_delta,
    ]);

    $guestToken = 'merge-same-addon-'.uniqid();
    $this->withSession(cartAddonGuestSession($guestToken))->post(route('cart.add'), [
        'product_id' => $product->id, 'quantity' => 3, 'addon_option_ids' => [$option->id],
    ]);

    $this->withSession(['cart_token' => $guestToken])
        ->post(route('login'), ['email' => $user->email, 'password' => 'password']);

    $userCart->refresh();
    $items = CartItem::query()->where('cart_id', $userCart->id)->get();

    expect($items)->toHaveCount(1)
        ->and($items[0]->quantity)->toBe(5); // 2 + 3
});

// ─── Required groups and current prices ──────────────────────────────────────

it('refuses to add a product while a required add-on group has no selection', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    makeCartAddonOption(makeCartAddonGroup($product, ['is_required' => true]));

    $this->withSession(cartAddonGuestSession('required-'.uniqid()))
        ->post(route('cart.add'), ['product_id' => $product->id, 'quantity' => 1])
        ->assertSessionHas('error', 'Please select an option for "Warranty".');

    $this->assertDatabaseMissing('cart_items', ['product_id' => $product->id]);
});

it('the cart shows the current add-on price, and none once the engine is off', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeCartAddonProduct();
    $option = makeCartAddonOption(makeCartAddonGroup($product), ['label' => 'Extended', 'price_delta' => 9900]);
    $token = 'repriced-'.uniqid();

    $this->withSession(cartAddonGuestSession($token))
        ->post(route('cart.add'), ['product_id' => $product->id, 'quantity' => 2, 'addon_option_ids' => [$option->id]]);
    $cart = Cart::query()->where('session_id', $token)->firstOrFail();

    $option->update(['price_delta' => 50000]);
    $summary = app(CartService::class)->summarize($cart);

    expect($summary['totals']['subtotal'])->toBe(300000)
        ->and($summary['items'][0]['unit_price'])->toBe(150000)
        ->and($summary['items'][0]['addons'][0]['price_delta'])->toBe(50000);

    config(['commerce.addons.enabled' => false]);
    $summary = app(CartService::class)->summarize($cart);

    expect($summary['totals']['subtotal'])->toBe(200000)
        ->and($summary['items'][0]['addons'])->toBe([]);
});

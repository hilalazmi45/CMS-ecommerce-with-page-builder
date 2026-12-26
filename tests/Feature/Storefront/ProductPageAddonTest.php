<?php

declare(strict_types=1);

use App\Domain\Addons\Models\ProductAddonGroup;
use App\Domain\Addons\Models\ProductAddonOption;
use App\Domain\Catalogue\Models\Product;

// ─── Helpers (uniquely named to avoid collisions with other test files) ───────

function makeProductPageAddonProduct(array $overrides = []): Product
{
    return Product::create(array_merge([
        'name' => 'Addon PDP Product',
        'slug' => 'addon-pdp-product-'.uniqid(),
        'sku' => 'APP-'.uniqid(),
        'type' => 'simple',
        'status' => 'active',
        'regular_price' => 50000,
        'sale_price' => null,
        'manage_stock' => false,
        'stock_quantity' => null,
        'backorders' => 'no',
    ], $overrides));
}

function makeProductPageAddonGroup(Product $product, array $overrides = []): ProductAddonGroup
{
    return ProductAddonGroup::create(array_merge([
        'product_id' => $product->id,
        'name' => 'Warranty',
        'type' => 'warranty',
        'selection_mode' => 'single',
        'is_required' => false,
        'min_selections' => null,
        'max_selections' => null,
        'is_active' => true,
    ], $overrides));
}

function makeProductPageAddonOption(ProductAddonGroup $group, array $overrides = []): ProductAddonOption
{
    return ProductAddonOption::create(array_merge([
        'addon_group_id' => $group->id,
        'label' => 'No warranty',
        'price_delta' => 0,
        'is_default' => true,
        'is_active' => true,
        'is_available' => true,
        'manage_availability' => false,
    ], $overrides));
}

// ─── addonGroups prop contract ──────────────────────────────────────────────

it('exposes an empty addonGroups array when the add-on engine is disabled, even if groups exist', function () {
    config(['commerce.addons.enabled' => false]);

    $product = makeProductPageAddonProduct();
    $group = makeProductPageAddonGroup($product);
    makeProductPageAddonOption($group);

    $response = $this->get(route('storefront.product', ['product' => $product->slug]));

    $response->assertOk();
    $response->assertInertia(function ($page) {
        $page->where('addonGroups', []);
    });
});

it('exposes an empty addonGroups array when the engine is enabled but the product has no groups', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeProductPageAddonProduct();

    $response = $this->get(route('storefront.product', ['product' => $product->slug]));

    $response->assertOk();
    $response->assertInertia(function ($page) {
        $page->where('addonGroups', []);
    });
});

it('exposes active groups and options with the shape the PDP add-on selector expects', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeProductPageAddonProduct();
    $group = makeProductPageAddonGroup($product, [
        'name' => 'Extended Warranty',
        'selection_mode' => 'single',
        'is_required' => true,
        'max_selections' => 1,
    ]);
    $free = makeProductPageAddonOption($group, ['label' => 'No warranty', 'price_delta' => 0, 'is_default' => true]);
    $paid = makeProductPageAddonOption($group, ['label' => '2-Year Extended', 'price_delta' => 9900, 'is_default' => false]);

    $response = $this->get(route('storefront.product', ['product' => $product->slug]));

    $response->assertOk();
    $response->assertInertia(function ($page) use ($group, $free, $paid) {
        $page->has('addonGroups', 1)
            ->where('addonGroups.0.id', $group->id)
            ->where('addonGroups.0.name', 'Extended Warranty')
            ->where('addonGroups.0.selection_mode', 'single')
            ->where('addonGroups.0.is_required', true)
            ->where('addonGroups.0.max_selections', 1)
            ->has('addonGroups.0.options', 2)
            ->where('addonGroups.0.options.0.id', $free->id)
            ->where('addonGroups.0.options.0.is_default', true)
            ->where('addonGroups.0.options.1.id', $paid->id)
            ->where('addonGroups.0.options.1.price_delta', 9900);
    });
});

it('excludes inactive groups and unavailable options', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeProductPageAddonProduct();
    $activeGroup = makeProductPageAddonGroup($product, ['name' => 'Active Group']);
    makeProductPageAddonOption($activeGroup, ['label' => 'Visible', 'is_available' => true]);
    makeProductPageAddonOption($activeGroup, [
        'label' => 'Hidden (unavailable)',
        'manage_availability' => true,
        'is_available' => false,
    ]);

    $inactiveGroup = makeProductPageAddonGroup($product, ['name' => 'Inactive Group', 'is_active' => false]);
    makeProductPageAddonOption($inactiveGroup);

    $response = $this->get(route('storefront.product', ['product' => $product->slug]));

    $response->assertOk();
    $response->assertInertia(function ($page) {
        $page->has('addonGroups', 1)
            ->where('addonGroups.0.name', 'Active Group')
            ->has('addonGroups.0.options', 1)
            ->where('addonGroups.0.options.0.label', 'Visible');
    });
});

// ─── commerce.buyNowEnabled shared prop ─────────────────────────────────────

it('shares commerce.buyNowEnabled mirroring the config flag', function () {
    config(['commerce.buy_now.enabled' => false]);
    $product = makeProductPageAddonProduct();

    $this->get(route('storefront.product', ['product' => $product->slug]))
        ->assertInertia(fn ($page) => $page->where('commerce.buyNowEnabled', false));

    config(['commerce.buy_now.enabled' => true]);

    $this->get(route('storefront.product', ['product' => $product->slug]))
        ->assertInertia(fn ($page) => $page->where('commerce.buyNowEnabled', true));
});

it('hides an option whose linked product is no longer sold', function () {
    config(['commerce.addons.enabled' => true]);

    $product = makeProductPageAddonProduct();
    $group = makeProductPageAddonGroup($product);
    $gone = makeProductPageAddonProduct();
    $gone->update(['status' => 'draft']);
    makeProductPageAddonOption($group, ['label' => 'Gone', 'linked_product_id' => $gone->id]);
    makeProductPageAddonOption($group, ['label' => 'Sold', 'linked_product_id' => makeProductPageAddonProduct()->id]);
    makeProductPageAddonOption($group, ['label' => 'Plain']);

    $this->get(route('storefront.product', ['product' => $product->slug]))
        ->assertInertia(fn ($page) => $page
            ->has('addonGroups.0.options', 2)
            ->where('addonGroups.0.options.0.label', 'Sold')
            ->where('addonGroups.0.options.1.label', 'Plain'));
});

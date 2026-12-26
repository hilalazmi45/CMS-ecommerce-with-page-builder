<?php

declare(strict_types=1);

use App\Domain\Addons\Exceptions\AddonValidationException;
use App\Domain\Addons\Models\ProductAddonGroup;
use App\Domain\Addons\Models\ProductAddonOption;
use App\Domain\Addons\Services\AddonConfigurationValidator;
use App\Domain\Catalogue\Models\Product;

function makeAddonProduct(): Product
{
    return Product::create([
        'name' => 'Validator Test Product '.uniqid(),
        'slug' => 'validator-test-'.uniqid(),
        'type' => 'simple',
        'status' => 'active',
        'manage_stock' => false,
        'stock_quantity' => null,
        'backorders' => 'no',
    ]);
}

function makeAddonGroup(Product $product, array $overrides = []): ProductAddonGroup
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

function makeAddonOption(ProductAddonGroup $group, array $overrides = []): ProductAddonOption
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

// ---------------------------------------------------------------------------
// Happy path
// ---------------------------------------------------------------------------

test('a valid single selection builds a snapshotted configuration', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product);
    $option = makeAddonOption($group, ['label' => '2-Year Extended', 'sku' => 'WARR-2Y', 'price_delta' => 9900]);

    $config = (new AddonConfigurationValidator)->validateAndBuild($product, [$option->id]);

    expect($config->isEmpty())->toBeFalse()
        ->and($config->totalPriceDelta())->toBe(9900);

    $selection = $config->selections[0];
    expect($selection->optionId)->toBe($option->id)
        ->and($selection->groupName)->toBe('Warranty')
        ->and($selection->optionLabel)->toBe('2-Year Extended')
        ->and($selection->optionSku)->toBe('WARR-2Y')
        ->and($selection->priceDelta)->toBe(9900);
});

test('no selection is valid when no group is required', function () {
    $product = makeAddonProduct();
    makeAddonGroup($product);

    $config = (new AddonConfigurationValidator)->validateAndBuild($product, []);

    expect($config->isEmpty())->toBeTrue();
});

test('duplicate option ids are treated as a single selection', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product);
    $option = makeAddonOption($group);

    $config = (new AddonConfigurationValidator)->validateAndBuild($product, [$option->id, $option->id]);

    expect($config->selections)->toHaveCount(1);
});

// ---------------------------------------------------------------------------
// Ownership / existence
// ---------------------------------------------------------------------------

test('an option id belonging to a different product is rejected', function () {
    $productA = makeAddonProduct();
    $productB = makeAddonProduct();
    $groupB = makeAddonGroup($productB);
    $foreignOption = makeAddonOption($groupB);

    (new AddonConfigurationValidator)->validateAndBuild($productA, [$foreignOption->id]);
})->throws(AddonValidationException::class);

test('a non-existent option id is rejected', function () {
    $product = makeAddonProduct();

    (new AddonConfigurationValidator)->validateAndBuild($product, [999999]);
})->throws(AddonValidationException::class);

test('an inactive option is treated as unknown', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product);
    $option = makeAddonOption($group, ['is_active' => false]);

    (new AddonConfigurationValidator)->validateAndBuild($product, [$option->id]);
})->throws(AddonValidationException::class);

// ---------------------------------------------------------------------------
// Availability
// ---------------------------------------------------------------------------

test('an unavailable option with managed availability is rejected', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product);
    $option = makeAddonOption($group, ['manage_availability' => true, 'is_available' => false]);

    (new AddonConfigurationValidator)->validateAndBuild($product, [$option->id]);
})->throws(AddonValidationException::class);

test('an unavailable option without managed availability is still selectable', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product);
    // is_available=false but manage_availability=false — availability is not enforced.
    $option = makeAddonOption($group, ['manage_availability' => false, 'is_available' => false]);

    $config = (new AddonConfigurationValidator)->validateAndBuild($product, [$option->id]);

    expect($config->selections)->toHaveCount(1);
});

// ---------------------------------------------------------------------------
// Selection-mode rules
// ---------------------------------------------------------------------------

test('selecting two options in a single-selection group is rejected', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product, ['selection_mode' => 'single']);
    $a = makeAddonOption($group, ['label' => 'A']);
    $b = makeAddonOption($group, ['label' => 'B']);

    (new AddonConfigurationValidator)->validateAndBuild($product, [$a->id, $b->id]);
})->throws(AddonValidationException::class);

test('a required group with no selection is rejected', function () {
    $product = makeAddonProduct();
    makeAddonGroup($product, ['is_required' => true]);

    (new AddonConfigurationValidator)->validateAndBuild($product, []);
})->throws(AddonValidationException::class);

test('a multiple-selection group enforces min_selections', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product, ['selection_mode' => 'multiple', 'min_selections' => 2]);
    $a = makeAddonOption($group, ['label' => 'A']);
    makeAddonOption($group, ['label' => 'B']);

    (new AddonConfigurationValidator)->validateAndBuild($product, [$a->id]);
})->throws(AddonValidationException::class);

test('a multiple-selection group enforces max_selections', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product, ['selection_mode' => 'multiple', 'max_selections' => 1]);
    $a = makeAddonOption($group, ['label' => 'A']);
    $b = makeAddonOption($group, ['label' => 'B']);

    (new AddonConfigurationValidator)->validateAndBuild($product, [$a->id, $b->id]);
})->throws(AddonValidationException::class);

test('a multiple-selection group within min/max bounds succeeds', function () {
    $product = makeAddonProduct();
    $group = makeAddonGroup($product, ['selection_mode' => 'multiple', 'min_selections' => 1, 'max_selections' => 2]);
    $a = makeAddonOption($group, ['label' => 'A']);
    $b = makeAddonOption($group, ['label' => 'B']);

    $config = (new AddonConfigurationValidator)->validateAndBuild($product, [$a->id, $b->id]);

    expect($config->selections)->toHaveCount(2);
});

// ---------------------------------------------------------------------------
// Linked product
// ---------------------------------------------------------------------------

test('a bundle option whose linked product is inactive is refused', function () {
    $product = makeAddonProduct();
    $linked = makeAddonProduct();
    $linked->update(['status' => 'draft']);

    $group = makeAddonGroup($product, ['type' => 'bundle', 'selection_mode' => 'single']);
    $option = makeAddonOption($group, ['label' => 'Bundle', 'linked_product_id' => $linked->id]);

    expect(fn () => (new AddonConfigurationValidator)->validateAndBuild($product, [$option->id]))
        ->toThrow(AddonValidationException::class, 'currently unavailable');
});

test('option ids submitted as strings are accepted', function () {
    $product = makeAddonProduct();
    $option = makeAddonOption(makeAddonGroup($product), ['label' => 'Extended']);

    $config = (new AddonConfigurationValidator)->validateAndBuild($product, [(string) $option->id]);

    expect($config->selections[0]->optionId)->toBe($option->id);
});

test('a bundle option whose linked product is active is included', function () {
    $product = makeAddonProduct();
    $linked = makeAddonProduct(); // status=active by default

    $group = makeAddonGroup($product, ['type' => 'bundle', 'selection_mode' => 'single']);
    $option = makeAddonOption($group, ['label' => 'Bundle', 'linked_product_id' => $linked->id]);

    $config = (new AddonConfigurationValidator)->validateAndBuild($product, [$option->id]);

    expect($config->selections)->toHaveCount(1)
        ->and($config->selections[0]->linkedProductId)->toBe($linked->id);
});

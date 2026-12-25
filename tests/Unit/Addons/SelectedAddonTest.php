<?php

declare(strict_types=1);

use App\Domain\Addons\ValueObjects\SelectedAddon;

function makeSelectedAddon(array $overrides = []): SelectedAddon
{
    return SelectedAddon::fromArray(array_merge([
        'group_id' => 1,
        'option_id' => 10,
        'group_name' => 'Warranty',
        'option_label' => '2-Year Extended',
        'option_sku' => 'WARR-2Y',
        'price_delta' => 9900,
        'linked_product_id' => null,
    ], $overrides));
}

it('round-trips through toArray/fromArray', function () {
    $addon = makeSelectedAddon();
    $restored = SelectedAddon::fromArray($addon->toArray());

    expect($restored)->toEqual($addon);
});

it('preserves a null optional sku and linked product id', function () {
    $addon = makeSelectedAddon(['option_sku' => null, 'linked_product_id' => null]);

    expect($addon->optionSku)->toBeNull()
        ->and($addon->linkedProductId)->toBeNull();
});

it('preserves a negative price delta', function () {
    $addon = makeSelectedAddon(['price_delta' => -500]);

    expect($addon->priceDelta)->toBe(-500);
});

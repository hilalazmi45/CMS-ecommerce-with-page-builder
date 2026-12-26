<?php

declare(strict_types=1);

use App\Domain\Addons\Services\AddonPricingService;
use App\Domain\Addons\ValueObjects\AddonConfiguration;
use App\Domain\Addons\ValueObjects\SelectedAddon;
use App\Domain\Pricing\ValueObjects\Money;

function pricedSelectedAddon(int $priceDelta): SelectedAddon
{
    return new SelectedAddon(
        groupId: 1,
        optionId: 1,
        groupName: 'Warranty',
        optionLabel: 'Extended',
        optionSku: null,
        priceDelta: $priceDelta,
        linkedProductId: null,
    );
}

it('returns the base price unchanged for an empty configuration', function () {
    $service = new AddonPricingService;
    $base = Money::of(259900, 'MYR');

    $result = $service->unitPriceWithAddons($base, AddonConfiguration::empty());

    expect($result->equals($base))->toBeTrue();
});

it('adds a positive price delta to the base price', function () {
    $service = new AddonPricingService;
    $base = Money::of(259900, 'MYR');
    $config = new AddonConfiguration([pricedSelectedAddon(9900)]);

    $result = $service->unitPriceWithAddons($base, $config);

    expect($result->minor)->toBe(269800)->and($result->currency)->toBe('MYR');
});

it('applies a negative price delta as a discount', function () {
    $service = new AddonPricingService;
    $base = Money::of(10000, 'MYR');
    $config = new AddonConfiguration([pricedSelectedAddon(-2500)]);

    $result = $service->unitPriceWithAddons($base, $config);

    expect($result->minor)->toBe(7500);
});

it('clamps the result at zero when deltas would push it negative', function () {
    $service = new AddonPricingService;
    $base = Money::of(1000, 'MYR');
    $config = new AddonConfiguration([pricedSelectedAddon(-5000)]);

    $result = $service->unitPriceWithAddons($base, $config);

    expect($result->minor)->toBe(0)->and($result->isZero())->toBeTrue();
});

it('sums multiple selections before adding to the base price', function () {
    $service = new AddonPricingService;
    $base = Money::of(50000, 'MYR');
    $config = new AddonConfiguration([pricedSelectedAddon(1000), pricedSelectedAddon(500)]);

    $result = $service->unitPriceWithAddons($base, $config);

    expect($result->minor)->toBe(51500);
});

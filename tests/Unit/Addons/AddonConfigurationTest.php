<?php

declare(strict_types=1);

use App\Domain\Addons\ValueObjects\AddonConfiguration;
use App\Domain\Addons\ValueObjects\SelectedAddon;

function testSelectedAddon(int $optionId, int $priceDelta = 0, int $groupId = 1): SelectedAddon
{
    return new SelectedAddon(
        groupId: $groupId,
        optionId: $optionId,
        groupName: 'Group '.$groupId,
        optionLabel: 'Option '.$optionId,
        optionSku: null,
        priceDelta: $priceDelta,
        linkedProductId: null,
    );
}

it('an empty configuration has no total and an empty-string fingerprint', function () {
    $config = AddonConfiguration::empty();

    expect($config->isEmpty())->toBeTrue()
        ->and($config->totalPriceDelta())->toBe(0)
        ->and($config->fingerprint())->toBe('');
});

it('sums price deltas across all selections, including negative ones', function () {
    $config = new AddonConfiguration([
        testSelectedAddon(1, 9900),
        testSelectedAddon(2, -500),
        testSelectedAddon(3, 200),
    ]);

    expect($config->totalPriceDelta())->toBe(9600);
});

it('produces the same fingerprint regardless of selection order', function () {
    $a = new AddonConfiguration([testSelectedAddon(1), testSelectedAddon(2), testSelectedAddon(3)]);
    $b = new AddonConfiguration([testSelectedAddon(3), testSelectedAddon(1), testSelectedAddon(2)]);

    expect($a->fingerprint())->toBe($b->fingerprint())
        ->and($a->fingerprint())->not()->toBe('');
});

it('produces a different fingerprint for a different set of options', function () {
    $a = new AddonConfiguration([testSelectedAddon(1), testSelectedAddon(2)]);
    $b = new AddonConfiguration([testSelectedAddon(1), testSelectedAddon(3)]);

    expect($a->fingerprint())->not()->toBe($b->fingerprint());
});

it('round-trips through toSnapshot/fromSnapshot', function () {
    $config = new AddonConfiguration([testSelectedAddon(1, 100), testSelectedAddon(2, -50)]);
    $restored = AddonConfiguration::fromSnapshot($config->toSnapshot());

    expect($restored->fingerprint())->toBe($config->fingerprint())
        ->and($restored->totalPriceDelta())->toBe($config->totalPriceDelta());
});

it('rehydrates a null or empty snapshot as an empty configuration', function () {
    expect(AddonConfiguration::fromSnapshot(null)->isEmpty())->toBeTrue()
        ->and(AddonConfiguration::fromSnapshot([])->isEmpty())->toBeTrue();
});

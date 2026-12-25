<?php

declare(strict_types=1);

namespace App\Domain\Addons\Services;

use App\Domain\Addons\ValueObjects\AddonConfiguration;
use App\Domain\Pricing\ValueObjects\Money;

/**
 * Pure add-on price math: adds the sum of a validated configuration's
 * price_delta values to a base unit price. The result never goes below zero
 * even if a discount-style (negative) delta would otherwise take it there.
 */
class AddonPricingService
{
    public function unitPriceWithAddons(Money $baseUnitPrice, AddonConfiguration $config): Money
    {
        $delta = Money::of($config->totalPriceDelta(), $baseUnitPrice->currency);
        $combined = $baseUnitPrice->add($delta);

        return $combined->isNegative() ? Money::zero($baseUnitPrice->currency) : $combined;
    }
}

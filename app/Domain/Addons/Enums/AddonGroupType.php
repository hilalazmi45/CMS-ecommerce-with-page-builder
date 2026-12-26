<?php

declare(strict_types=1);

namespace App\Domain\Addons\Enums;

/**
 * Category of a product add-on group, used to group related UI treatment
 * (e.g. warranty options vs. bundled accessories) on the storefront.
 * `product_addon_groups.type` stores the string value.
 */
enum AddonGroupType: string
{
    case Warranty = 'warranty';
    case Bundle = 'bundle';
    case Extra = 'extra';
}

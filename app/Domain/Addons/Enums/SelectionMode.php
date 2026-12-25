<?php

declare(strict_types=1);

namespace App\Domain\Addons\Enums;

/**
 * How many options a shopper may pick within a single add-on group.
 * `product_addon_groups.selection_mode` stores the string value.
 */
enum SelectionMode: string
{
    case Single = 'single';
    case Multiple = 'multiple';
}

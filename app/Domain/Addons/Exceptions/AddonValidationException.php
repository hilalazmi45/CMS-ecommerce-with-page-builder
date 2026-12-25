<?php

declare(strict_types=1);

namespace App\Domain\Addons\Exceptions;

use RuntimeException;

/**
 * Thrown when a submitted add-on selection fails server-side validation: an
 * option that doesn't exist or doesn't belong to the product, a violated
 * single/multiple selection rule, or an unmet required group.
 */
class AddonValidationException extends RuntimeException
{
    public static function unknownOption(int $optionId): self
    {
        return new self("Add-on option {$optionId} does not exist or is not available for this product.");
    }

    public static function optionUnavailable(int $optionId): self
    {
        return new self("Add-on option {$optionId} is currently unavailable.");
    }

    public static function tooManySelections(string $groupName): self
    {
        return new self("Only one option may be selected for \"{$groupName}\".");
    }

    public static function belowMinSelections(string $groupName, int $min): self
    {
        return new self("At least {$min} option(s) must be selected for \"{$groupName}\".");
    }

    public static function aboveMaxSelections(string $groupName, int $max): self
    {
        return new self("At most {$max} option(s) may be selected for \"{$groupName}\".");
    }

    public static function requiredGroupMissing(string $groupName): self
    {
        return new self("Please select an option for \"{$groupName}\".");
    }
}

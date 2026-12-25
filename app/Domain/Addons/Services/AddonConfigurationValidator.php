<?php

declare(strict_types=1);

namespace App\Domain\Addons\Services;

use App\Domain\Addons\Exceptions\AddonValidationException;
use App\Domain\Addons\Models\ProductAddonGroup;
use App\Domain\Addons\Models\ProductAddonOption;
use App\Domain\Addons\ValueObjects\AddonConfiguration;
use App\Domain\Addons\ValueObjects\SelectedAddon;
use App\Domain\Catalogue\Models\Product;

/**
 * Server-side validation and snapshot-building for a shopper's submitted
 * add-on option ids. Never trusts client-supplied labels or prices — every
 * SelectedAddon in the returned configuration is built from the current
 * database row (CLAUDE.md §9.2/§9.10).
 */
class AddonConfigurationValidator
{
    /**
     * @param  list<int>  $optionIds  Submitted add-on option ids.
     *
     * @throws AddonValidationException
     */
    public function validateAndBuild(Product $product, array $optionIds): AddonConfiguration
    {
        $groups = $product->addonGroups()
            ->where('is_active', true)
            ->with(['options' => fn ($q) => $q->where('is_active', true)])
            ->get();

        /** @var array<int, array{0: ProductAddonGroup, 1: ProductAddonOption}> $byOptionId */
        $byOptionId = [];
        foreach ($groups as $group) {
            foreach ($group->options as $option) {
                $byOptionId[$option->id] = [$group, $option];
            }
        }

        /** @var array<int, list<ProductAddonOption>> $selectedByGroup */
        $selectedByGroup = [];
        $selections = [];

        foreach (array_unique($optionIds) as $optionId) {
            if (! isset($byOptionId[$optionId])) {
                throw AddonValidationException::unknownOption($optionId);
            }

            [$group, $option] = $byOptionId[$optionId];

            if ($option->manage_availability && ! $option->is_available) {
                throw AddonValidationException::optionUnavailable($optionId);
            }

            // A bundle option whose linked product is no longer active is
            // silently dropped rather than blocking the whole selection.
            if ($option->linked_product_id !== null) {
                $linked = $option->linkedProduct;
                if ($linked === null || $linked->status !== 'active') {
                    continue;
                }
            }

            $selectedByGroup[$group->id][] = $option;

            $selections[] = new SelectedAddon(
                groupId: $group->id,
                optionId: $option->id,
                groupName: $group->name,
                optionLabel: $option->label,
                optionSku: $option->sku,
                priceDelta: $option->price_delta,
                linkedProductId: $option->linked_product_id,
            );
        }

        foreach ($groups as $group) {
            $count = count($selectedByGroup[$group->id] ?? []);

            if ($group->selection_mode === 'single' && $count > 1) {
                throw AddonValidationException::tooManySelections($group->name);
            }

            if ($group->selection_mode === 'multiple') {
                if ($group->min_selections !== null && $count < $group->min_selections) {
                    throw AddonValidationException::belowMinSelections($group->name, $group->min_selections);
                }
                if ($group->max_selections !== null && $count > $group->max_selections) {
                    throw AddonValidationException::aboveMaxSelections($group->name, $group->max_selections);
                }
            }

            if ($group->is_required && $count === 0) {
                throw AddonValidationException::requiredGroupMissing($group->name);
            }
        }

        return new AddonConfiguration($selections);
    }
}

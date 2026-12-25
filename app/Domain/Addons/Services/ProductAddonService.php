<?php

declare(strict_types=1);

namespace App\Domain\Addons\Services;

use App\Domain\Addons\Models\ProductAddonGroup;
use App\Domain\Addons\Models\ProductAddonOption;
use App\Domain\Catalogue\Models\Product;

/**
 * Admin-side sync of a product's add-on groups/options from form input.
 *
 * Mirrors ProductService::syncVariations(): each group/option row may carry
 * an existing `ulid` for update; rows without one (or with one not belonging
 * to this product/group) are created fresh. Any existing row not present in
 * the submitted input is deleted — which, because both models use
 * SoftDeletes, is a soft delete that preserves rows still referenced by
 * historical cart/order snapshots.
 *
 * `syncGroups()` does not open its own transaction — callers (ProductService)
 * invoke it from within their own product-save transaction so the product
 * and its add-on configuration are saved atomically.
 */
class ProductAddonService
{
    /**
     * @param  array<int, array<string, mixed>>  $input
     */
    public function syncGroups(Product $product, array $input): void
    {
        $existingByUlid = $product->addonGroups()->withTrashed()->pluck('id', 'ulid')->all();
        $seenIds = [];

        foreach ($input as $i => $row) {
            $ulid = $row['ulid'] ?? null;
            $groupData = $this->normaliseGroupData($row, $i);
            $group = null;

            if ($ulid && isset($existingByUlid[$ulid])) {
                $group = ProductAddonGroup::withTrashed()->find($existingByUlid[$ulid]);
                if ($group) {
                    if ($group->trashed()) {
                        $group->restore();
                    }
                    $group->update($groupData);
                }
            } else {
                $group = $product->addonGroups()->create($groupData);
            }

            if ($group) {
                $seenIds[] = $group->id;
                $this->syncOptions($group, $row['options'] ?? []);
            }
        }

        if ($seenIds) {
            $product->addonGroups()->whereNotIn('id', $seenIds)->delete();
        } else {
            $product->addonGroups()->delete();
        }
    }

    /**
     * @param  array<int, array<string, mixed>>  $input
     */
    private function syncOptions(ProductAddonGroup $group, array $input): void
    {
        $existingByUlid = $group->options()->withTrashed()->pluck('id', 'ulid')->all();
        $seenIds = [];

        foreach ($input as $i => $row) {
            $ulid = $row['ulid'] ?? null;
            $optionData = $this->normaliseOptionData($row, $i);
            $option = null;

            if ($ulid && isset($existingByUlid[$ulid])) {
                $option = ProductAddonOption::withTrashed()->find($existingByUlid[$ulid]);
                if ($option) {
                    if ($option->trashed()) {
                        $option->restore();
                    }
                    $option->update($optionData);
                }
            } else {
                $option = $group->options()->create($optionData);
            }

            if ($option) {
                $seenIds[] = $option->id;
            }
        }

        if ($seenIds) {
            $group->options()->whereNotIn('id', $seenIds)->delete();
        } else {
            $group->options()->delete();
        }
    }

    /**
     * @param  array<string, mixed>  $row
     * @return array<string, mixed>
     */
    private function normaliseGroupData(array $row, int $index): array
    {
        return [
            'name' => (string) $row['name'],
            'type' => (string) ($row['type'] ?? 'extra'),
            'selection_mode' => (string) ($row['selection_mode'] ?? 'single'),
            'is_required' => (bool) ($row['is_required'] ?? false),
            'min_selections' => (isset($row['min_selections']) && $row['min_selections'] !== '')
                ? (int) $row['min_selections']
                : null,
            'max_selections' => (isset($row['max_selections']) && $row['max_selections'] !== '')
                ? (int) $row['max_selections']
                : null,
            'sort_order' => $index,
            'is_active' => (bool) ($row['is_active'] ?? true),
        ];
    }

    /**
     * @param  array<string, mixed>  $row
     * @return array<string, mixed>
     */
    private function normaliseOptionData(array $row, int $index): array
    {
        return [
            'label' => (string) $row['label'],
            'sku' => (isset($row['sku']) && $row['sku'] !== '') ? (string) $row['sku'] : null,
            'price_delta' => (int) ($row['price_delta'] ?? 0),
            'linked_product_id' => (isset($row['linked_product_id']) && $row['linked_product_id'] !== '')
                ? (int) $row['linked_product_id']
                : null,
            'is_default' => (bool) ($row['is_default'] ?? false),
            'manage_availability' => (bool) ($row['manage_availability'] ?? false),
            'is_available' => (bool) ($row['is_available'] ?? true),
            'sort_order' => $index,
            'is_active' => (bool) ($row['is_active'] ?? true),
        ];
    }
}

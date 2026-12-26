/**
 * Pure helpers for product add-on group selection logic (warranty/bundle
 * options). These mirror the server-side selection_mode/min/max rules in
 * AddonConfigurationValidator closely enough to prevent obviously invalid
 * clicks in the UI — the server remains authoritative and re-validates every
 * submission from scratch (CLAUDE.md §9.2/§9.10).
 *
 * Framework-free and side-effect-free so they are easy to unit-test and safe
 * to call during SSR.
 */

import type { StorefrontAddonGroup } from '../render/StorefrontContext';

/** Option ids pre-selected by default (group.options[].is_default). */
export function defaultAddonSelection(groups: StorefrontAddonGroup[]): number[] {
    const ids: number[] = [];
    for (const group of groups) {
        for (const option of group.options) {
            if (option.is_default) ids.push(option.id);
        }
    }
    return ids;
}

function groupContaining(groups: StorefrontAddonGroup[], optionId: number): StorefrontAddonGroup | undefined {
    return groups.find((g) => g.options.some((o) => o.id === optionId));
}

/**
 * Toggle a single option id, applying the group's selection_mode:
 * - 'single'   → radio behaviour: selecting one clears any other selection in
 *                the same group; a required group cannot be cleared to zero.
 * - 'multiple' → checkbox behaviour, bounded by max_selections when set.
 *
 * Returns `selected` unchanged (same reference) when the toggle is a no-op,
 * so callers can skip a re-render.
 */
export function toggleAddonSelection(
    groups: StorefrontAddonGroup[],
    selected: number[],
    optionId: number,
): number[] {
    const group = groupContaining(groups, optionId);
    if (!group) return selected;

    const groupOptionIds = new Set(group.options.map((o) => o.id));
    const withoutGroup = selected.filter((id) => !groupOptionIds.has(id));
    const isSelected = selected.includes(optionId);

    if (group.selection_mode === 'single') {
        if (isSelected) {
            return group.is_required ? selected : withoutGroup;
        }
        return [...withoutGroup, optionId];
    }

    if (isSelected) {
        return selected.filter((id) => id !== optionId);
    }

    const currentCount = selected.length - withoutGroup.length;
    if (group.max_selections !== null && currentCount >= group.max_selections) {
        return selected;
    }

    return [...selected, optionId];
}

/** Message for the first group that still needs a selection, or null when the choice is complete. */
export function missingAddonMessage(groups: StorefrontAddonGroup[], selected: number[]): string | null {
    for (const group of groups) {
        const min = Math.max(
            group.is_required ? 1 : 0,
            group.selection_mode === 'multiple' ? (group.min_selections ?? 0) : 0,
        );
        const count = group.options.filter((o) => selected.includes(o.id)).length;
        if (count < min) {
            return min === 1
                ? `Please select an option for "${group.name}".`
                : `Please select at least ${min} options for "${group.name}".`;
        }
    }
    return null;
}

/** Sum of price_delta for every currently selected option, in integer minor units. */
export function calculateAddonsTotal(groups: StorefrontAddonGroup[], selected: number[]): number {
    if (selected.length === 0) return 0;

    const selectedSet = new Set(selected);
    let total = 0;
    for (const group of groups) {
        for (const option of group.options) {
            if (selectedSet.has(option.id)) total += option.price_delta;
        }
    }
    return total;
}

/** True when a 'multiple' group has reached its max_selections and cannot accept another pick. */
export function isAddonGroupFull(group: StorefrontAddonGroup, selected: number[]): boolean {
    if (group.selection_mode !== 'multiple' || group.max_selections === null) return false;
    const count = group.options.filter((o) => selected.includes(o.id)).length;
    return count >= group.max_selections;
}

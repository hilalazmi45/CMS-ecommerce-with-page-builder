import { describe, expect, it } from 'vitest';
import {
    calculateAddonsTotal,
    defaultAddonSelection,
    isAddonGroupFull,
    missingAddonMessage,
    toggleAddonSelection,
} from './addonHelpers';
import type { StorefrontAddonGroup } from '../render/StorefrontContext';

// ─── Fixtures ────────────────────────────────────────────────────────────────

function makeGroup(overrides: Partial<StorefrontAddonGroup> = {}): StorefrontAddonGroup {
    return {
        id: 1,
        name: 'Warranty',
        type: 'warranty',
        selection_mode: 'single',
        is_required: false,
        min_selections: null,
        max_selections: null,
        options: [],
        ...overrides,
    };
}

const WARRANTY = makeGroup({
    id: 1,
    name: 'Warranty',
    selection_mode: 'single',
    is_required: true,
    options: [
        { id: 1, label: 'No warranty', price_delta: 0, is_default: true },
        { id: 2, label: '2-Year Extended', price_delta: 9900, is_default: false },
    ],
});

const ACCESSORIES = makeGroup({
    id: 2,
    name: 'Accessories',
    selection_mode: 'multiple',
    is_required: false,
    max_selections: 2,
    options: [
        { id: 10, label: 'Case', price_delta: 2000, is_default: false },
        { id: 11, label: 'Screen protector', price_delta: 1000, is_default: false },
        { id: 12, label: 'Charger', price_delta: 5000, is_default: false },
    ],
});

const GROUPS = [WARRANTY, ACCESSORIES];

// ─── defaultAddonSelection ───────────────────────────────────────────────────

describe('defaultAddonSelection', () => {
    it('returns an empty array when no groups have a default option', () => {
        expect(defaultAddonSelection([ACCESSORIES])).toEqual([]);
    });

    it('collects the default option id from every group', () => {
        expect(defaultAddonSelection(GROUPS)).toEqual([1]);
    });
});

// ─── toggleAddonSelection — single mode ──────────────────────────────────────

describe('toggleAddonSelection — single selection_mode', () => {
    it('selecting a new option replaces any prior selection in the same group', () => {
        const next = toggleAddonSelection(GROUPS, [1], 2);
        expect(next).toEqual([2]);
    });

    it('preserves selections from other groups untouched', () => {
        const next = toggleAddonSelection(GROUPS, [1, 10], 2);
        expect(next.sort((a, b) => a - b)).toEqual([2, 10]);
    });

    it('does not clear a required group down to zero selections', () => {
        const next = toggleAddonSelection(GROUPS, [1], 1);
        expect(next).toEqual([1]);
    });

    it('clears a non-required single group when its selected option is toggled again', () => {
        const optionalGroup = makeGroup({
            id: 3,
            selection_mode: 'single',
            is_required: false,
            options: [{ id: 20, label: 'Gift wrap', price_delta: 500, is_default: false }],
        });
        const next = toggleAddonSelection([optionalGroup], [20], 20);
        expect(next).toEqual([]);
    });

    it('returns the input unchanged for an unknown option id', () => {
        const selected = [1];
        expect(toggleAddonSelection(GROUPS, selected, 999)).toBe(selected);
    });
});

// ─── toggleAddonSelection — multiple mode ────────────────────────────────────

describe('toggleAddonSelection — multiple selection_mode', () => {
    it('adds an option when under the max', () => {
        expect(toggleAddonSelection(GROUPS, [], 10)).toEqual([10]);
    });

    it('removes an already-selected option', () => {
        expect(toggleAddonSelection(GROUPS, [10, 11], 10)).toEqual([11]);
    });

    it('refuses to add beyond max_selections', () => {
        const selected = [10, 11];
        expect(toggleAddonSelection(GROUPS, selected, 12)).toBe(selected);
    });

    it('allows removing one at the max and then adding a different one', () => {
        const afterRemove = toggleAddonSelection(GROUPS, [10, 11], 10);
        const afterAdd = toggleAddonSelection(GROUPS, afterRemove, 12);
        expect(afterAdd.sort((a, b) => a - b)).toEqual([11, 12]);
    });
});

// ─── calculateAddonsTotal ─────────────────────────────────────────────────────

describe('calculateAddonsTotal', () => {
    it('returns 0 for no selections', () => {
        expect(calculateAddonsTotal(GROUPS, [])).toBe(0);
    });

    it('sums price_delta across groups', () => {
        expect(calculateAddonsTotal(GROUPS, [2, 10, 11])).toBe(9900 + 2000 + 1000);
    });

    it('ignores ids that do not match any option', () => {
        expect(calculateAddonsTotal(GROUPS, [999])).toBe(0);
    });
});

// ─── isAddonGroupFull ─────────────────────────────────────────────────────────

describe('isAddonGroupFull', () => {
    it('is never full for single-mode groups', () => {
        expect(isAddonGroupFull(WARRANTY, [1, 2])).toBe(false);
    });

    it('is never full when max_selections is null', () => {
        const unbounded = makeGroup({ selection_mode: 'multiple', max_selections: null, options: ACCESSORIES.options });
        expect(isAddonGroupFull(unbounded, [10, 11, 12])).toBe(false);
    });

    it('is full once the selected count reaches max_selections', () => {
        expect(isAddonGroupFull(ACCESSORIES, [10, 11])).toBe(true);
        expect(isAddonGroupFull(ACCESSORIES, [10])).toBe(false);
    });
});

// ─── missingAddonMessage ─────────────────────────────────────────────────────

describe('missingAddonMessage', () => {
    it('names a required group without a selection', () => {
        expect(missingAddonMessage(GROUPS, [])).toBe('Please select an option for "Warranty".');
        expect(missingAddonMessage(GROUPS, [2])).toBeNull();
    });

    it('applies min_selections to multiple groups only', () => {
        const pickTwo = makeGroup({ ...ACCESSORIES, min_selections: 2 });
        expect(missingAddonMessage([pickTwo], [10])).toBe('Please select at least 2 options for "Accessories".');
        expect(missingAddonMessage([pickTwo], [10, 11])).toBeNull();
        expect(missingAddonMessage([makeGroup({ min_selections: 2 })], [])).toBeNull();
    });
});

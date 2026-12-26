import { describe, expect, it } from 'vitest';
import { errorsFor } from './formErrors';

describe('errorsFor', () => {
    it('collects a field and its nested rows, but no other field', () => {
        const errors = { regions: 'A', 'regions.1': 'B', regions_note: 'C', name: 'D' };
        expect(errorsFor(errors, 'regions')).toEqual(['A', 'B']);
        expect(errorsFor({}, 'regions')).toEqual([]);
    });
});

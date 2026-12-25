import { describe, expect, it } from 'vitest';
import {
    buildEmailShareUrl,
    buildWhatsAppShareUrl,
    calculateInstallmentMonthly,
    calculateSaveAmount,
    calculateScoinReward,
} from './pdpCalculators';

describe('calculateInstallmentMonthly', () => {
    it('divides the price by the tenure, rounding up', () => {
        expect(calculateInstallmentMonthly(259900, 36)).toBe(Math.ceil(259900 / 36));
    });

    it('returns the full price when tenure is zero or negative', () => {
        expect(calculateInstallmentMonthly(10000, 0)).toBe(10000);
        expect(calculateInstallmentMonthly(10000, -5)).toBe(10000);
    });

    it('never understates the true monthly payment (rounds up, not down)', () => {
        // 100 / 3 = 33.33 — rounding down would understate the payment.
        expect(calculateInstallmentMonthly(100, 3)).toBe(34);
    });
});

describe('calculateScoinReward', () => {
    it('computes a percentage of the price in minor units', () => {
        // 6% of RM2,599.00 (259900 sen) = 15594 sen = RM155.94
        expect(calculateScoinReward(259900, 6)).toBe(15594);
    });

    it('returns 0 for a zero or negative rate', () => {
        expect(calculateScoinReward(100000, 0)).toBe(0);
        expect(calculateScoinReward(100000, -1)).toBe(0);
    });

    it('floors fractional sen', () => {
        expect(calculateScoinReward(101, 50)).toBe(50); // 50.5 -> 50
    });
});

describe('calculateSaveAmount', () => {
    it('returns the difference between regular and effective price', () => {
        expect(calculateSaveAmount(259900, 279900)).toBe(20000);
    });

    it('returns 0 when there is no regular price', () => {
        expect(calculateSaveAmount(259900, null)).toBe(0);
    });

    it('never returns a negative amount', () => {
        expect(calculateSaveAmount(300000, 259900)).toBe(0);
    });
});

describe('buildWhatsAppShareUrl', () => {
    it('URL-encodes the message and url together', () => {
        const result = buildWhatsAppShareUrl('https://example.com/p/1', 'Check this out');
        expect(result).toBe('https://wa.me/?text=Check%20this%20out%20https%3A%2F%2Fexample.com%2Fp%2F1');
    });
});

describe('buildEmailShareUrl', () => {
    it('URL-encodes subject and body', () => {
        const result = buildEmailShareUrl('Cool product', 'Look at this', 'https://example.com/p/1');
        expect(result).toBe(
            'mailto:?subject=Cool%20product&body=Look%20at%20this%20https%3A%2F%2Fexample.com%2Fp%2F1',
        );
    });
});

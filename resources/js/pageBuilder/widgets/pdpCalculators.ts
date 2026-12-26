/**
 * Pure calculators for Product Detail Page display values (installment,
 * S-Coin reward, savings amount, share links).
 *
 * These are CMS-configured, DISPLAY-ONLY estimates — not authoritative
 * payment or loyalty logic. All money values are integer minor units.
 *
 * Framework-free and side-effect-free so they are easy to unit-test and safe
 * to call during SSR.
 */

/**
 * Estimated monthly installment amount in minor units, rounded up so the
 * displayed "from RMx/month" figure never understates the true payment.
 * Returns the full price when tenureMonths is not a positive number.
 */
export function calculateInstallmentMonthly(priceMinor: number, tenureMonths: number): number {
    if (!Number.isFinite(tenureMonths) || tenureMonths <= 0) return priceMinor;
    return Math.ceil(priceMinor / tenureMonths);
}

/**
 * Estimated S-Coin cashback reward in minor units for a given percentage
 * rate (e.g. ratePercent = 6 means 6% of the price).
 */
export function calculateScoinReward(priceMinor: number, ratePercent: number): number {
    if (!Number.isFinite(ratePercent) || ratePercent <= 0) return 0;
    return Math.max(0, Math.floor((priceMinor * ratePercent) / 100));
}

/**
 * Amount saved in minor units when the effective price is below the regular
 * price. Returns 0 when there is no regular price or no discount.
 */
export function calculateSaveAmount(effectiveMinor: number, regularMinor: number | null): number {
    if (regularMinor === null) return 0;
    return Math.max(0, regularMinor - effectiveMinor);
}

/** Builds a `wa.me` share link with the message and URL pre-filled. */
export function buildWhatsAppShareUrl(url: string, message: string): string {
    return `https://wa.me/?text=${encodeURIComponent(`${message} ${url}`.trim())}`;
}

/** Builds a `mailto:` share link with subject/body pre-filled. */
export function buildEmailShareUrl(subject: string, message: string, url: string): string {
    const body = `${message} ${url}`.trim();
    return `mailto:?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`;
}

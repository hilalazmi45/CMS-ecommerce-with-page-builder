import { formatMoney } from '@/utils/money';
import type { CartItemAddon } from '@/types';

/** The add-ons chosen for one cart or order line; their prices are already in the unit price. */
export default function AddonLines({ addons, currency }: { addons: CartItemAddon[]; currency: string }) {
    if (addons.length === 0) return null;

    return (
        <ul aria-label="Add-ons" className="mt-0.5 space-y-0.5 text-xs text-gray-500">
            {addons.map((addon, index) => (
                <li key={index}>
                    {addon.group_name}: {addon.option_label}
                    {addon.price_delta !== 0 &&
                        ` (${addon.price_delta > 0 ? '+' : '−'}${formatMoney(Math.abs(addon.price_delta), currency)})`}
                </li>
            ))}
        </ul>
    );
}

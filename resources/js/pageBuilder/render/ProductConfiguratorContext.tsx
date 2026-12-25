/**
 * ProductConfiguratorContext — shared variant/quantity/add-on selection state
 * for the Product Detail Page.
 *
 * `product-gallery` and `product-summary` are separate sibling widgets placed
 * side-by-side by the page builder, so neither is an ancestor of the other.
 * Selecting a colour in the summary must still drive the gallery's active
 * image (and the summary's own price/SKU/stock/installment/S-Coin display).
 * This provider lifts that selection state above `PageRenderer` so every
 * commerce widget in the schema tree can read and update it.
 *
 * Mounted in `Pages/Storefront/Product.tsx` inside `StorefrontDataProvider`
 * (so it can read `useStorefront().currentProduct`) and outside
 * `PageRenderer` (so all widgets are descendants).
 *
 * SSR-safe: only `useState`/`useMemo`/`useCallback` at render time, no browser
 * APIs. When no provider is mounted (e.g. the admin builder editor, which
 * renders widgets without `Product.tsx`), `useProductConfigurator()` returns
 * safe, inert defaults (`ready: false`, no-op setters) so widgets degrade to
 * placeholder rendering — the same pattern as `useStorefront()`.
 */

import { createContext, useCallback, useContext, useMemo, useState } from 'react';
import type { Dispatch, ReactNode, SetStateAction } from 'react';
import { useStorefront } from './StorefrontContext';
import type { StorefrontAddonGroup, StorefrontVariation } from './StorefrontContext';
import { findMatchingVariation, resolveVariationPrice } from '../widgets/variationHelpers';
import { calculateAddonsTotal, defaultAddonSelection, toggleAddonSelection } from '../widgets/addonHelpers';

// ─── Context value shape ──────────────────────────────────────────────────────

export interface AddToCartPayload {
    product_id: number;
    quantity: number;
    variation_id: number | null;
    /** Selected add-on option ids, matching AddToCartRequest's `addon_option_ids`. */
    addon_option_ids: number[];
}

export interface ProductConfiguratorValue {
    /** Selected attribute values, e.g. { Color: 'Blue', Storage: '256GB' }. */
    selectedAttributes: Record<string, string>;
    setAttribute: (name: string, value: string) => void;

    quantity: number;
    setQuantity: Dispatch<SetStateAction<number>>;

    /** True when the current product has variations to select from. */
    isVariable: boolean;
    /** Null until every attribute has a selection that matches a real variation. */
    matchedVariation: StorefrontVariation | null;

    /** Effective price in integer minor units (sale price when on sale). */
    effectiveMinor: number;
    /** Original price in minor units; present only when on sale. */
    regularMinor: number | null;
    /** SKU of the matched variation, falling back to the base product SKU. */
    sku: string | null;
    stockStatus: string;
    inStock: boolean;
    /** Variation-specific image, when the matched variation has one. */
    activeImageUrl: string | null;

    /** Add-on groups (warranty/bundle options) for the current product; empty when the engine is disabled. */
    addonGroups: StorefrontAddonGroup[];
    /** Currently selected add-on option ids. */
    selectedAddOns: number[];
    toggleAddOn: (id: number) => void;
    /** Sum of selected add-ons' price_delta, in integer minor units. Already folded into `effectiveMinor`. */
    addonsTotalMinor: number;

    /** Builds the payload for cart/wishlist/buy-now requests. */
    addToCartPayload: () => AddToCartPayload;

    /** False when there is no current product (e.g. inside the admin editor). */
    ready: boolean;
}

const defaultValue: ProductConfiguratorValue = {
    selectedAttributes: {},
    setAttribute: () => undefined,
    quantity: 1,
    setQuantity: () => undefined,
    isVariable: false,
    matchedVariation: null,
    effectiveMinor: 0,
    regularMinor: null,
    sku: null,
    stockStatus: 'outofstock',
    inStock: false,
    activeImageUrl: null,
    addonGroups: [],
    selectedAddOns: [],
    toggleAddOn: () => undefined,
    addonsTotalMinor: 0,
    addToCartPayload: () => ({ product_id: 0, quantity: 1, variation_id: null, addon_option_ids: [] }),
    ready: false,
};

const ProductConfiguratorContext = createContext<ProductConfiguratorValue>(defaultValue);

// ─── Provider ────────────────────────────────────────────────────────────────

export function ProductConfiguratorProvider({
    children,
    addonGroups = [],
}: {
    children: ReactNode;
    /** Add-on groups for the current product, from ProductController's `addonGroups` prop. */
    addonGroups?: StorefrontAddonGroup[];
}) {
    const { currentProduct } = useStorefront();
    const variations = currentProduct?.variations ?? [];
    const isVariable = currentProduct?.type === 'variable' && variations.length > 0;

    const [selectedAttributes, setSelectedAttributes] = useState<Record<string, string>>({});
    const [quantity, setQuantity] = useState(1);
    const [selectedAddOns, setSelectedAddOns] = useState<number[]>(() => defaultAddonSelection(addonGroups));

    const setAttribute = useCallback((name: string, value: string) => {
        setSelectedAttributes((prev) => ({ ...prev, [name]: value }));
    }, []);

    const toggleAddOn = useCallback((id: number) => {
        setSelectedAddOns((prev) => toggleAddonSelection(addonGroups, prev, id));
    }, [addonGroups]);

    const addonsTotalMinor = useMemo(
        () => calculateAddonsTotal(addonGroups, selectedAddOns),
        [addonGroups, selectedAddOns],
    );

    const matchedVariation: StorefrontVariation | null = useMemo(
        () => (isVariable ? findMatchingVariation(variations, selectedAttributes) : null),
        [isVariable, variations, selectedAttributes],
    );

    const effectiveMinor = useMemo(() => {
        const base = matchedVariation
            ? resolveVariationPrice(matchedVariation)
            : (currentProduct?.sale_price ?? currentProduct?.regular_price ?? 0);
        return Math.max(0, base + addonsTotalMinor);
    }, [matchedVariation, currentProduct, addonsTotalMinor]);

    const regularMinor: number | null = useMemo(() => {
        if (matchedVariation) {
            return matchedVariation.sale_price !== null ? matchedVariation.regular_price : null;
        }
        if (!currentProduct) return null;
        return currentProduct.sale_price !== null && currentProduct.sale_price !== undefined
            ? (currentProduct.regular_price ?? null)
            : null;
    }, [matchedVariation, currentProduct]);

    const sku = matchedVariation?.sku ?? currentProduct?.sku ?? null;
    const stockStatus = matchedVariation ? matchedVariation.stock_status : (currentProduct?.stock_status ?? 'outofstock');
    const inStock = stockStatus === 'instock';
    const activeImageUrl = matchedVariation?.image_url ?? null;

    const addToCartPayload = useCallback(
        (): AddToCartPayload => ({
            product_id: currentProduct?.id ?? 0,
            quantity,
            variation_id: matchedVariation?.id ?? null,
            addon_option_ids: selectedAddOns,
        }),
        [currentProduct, quantity, matchedVariation, selectedAddOns],
    );

    const value: ProductConfiguratorValue = {
        selectedAttributes,
        setAttribute,
        quantity,
        setQuantity,
        isVariable,
        matchedVariation,
        effectiveMinor,
        regularMinor,
        sku,
        stockStatus,
        inStock,
        activeImageUrl,
        addonGroups,
        selectedAddOns,
        toggleAddOn,
        addonsTotalMinor,
        addToCartPayload,
        ready: currentProduct !== undefined,
    };

    return (
        <ProductConfiguratorContext.Provider value={value}>
            {children}
        </ProductConfiguratorContext.Provider>
    );
}

// ─── Hook ────────────────────────────────────────────────────────────────────

/**
 * Access the shared product configuration state from any widget.
 *
 * Safe to call without a provider — returns inert defaults (`ready: false`)
 * when used in the admin editor where no `ProductConfiguratorProvider` is
 * mounted.
 */
export function useProductConfigurator(): ProductConfiguratorValue {
    return useContext(ProductConfiguratorContext);
}

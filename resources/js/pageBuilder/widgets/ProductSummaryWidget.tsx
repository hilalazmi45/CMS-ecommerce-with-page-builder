import { useEffect, useState } from 'react';
import { router, usePage } from '@inertiajs/react';
import { registerWidget } from '../registry';
import type {
    WidgetDefinition,
    WidgetEditorProps,
    WidgetPreviewProps,
    WidgetSettingsPanelProps,
} from '../types';
import { useStorefront } from '../render/StorefrontContext';
import type { StorefrontAddonGroup, StorefrontProduct, StorefrontVariation } from '../render/StorefrontContext';
import { useProductConfigurator } from '../render/ProductConfiguratorContext';
import {
    deriveAttributes,
    isColorAttribute,
    isValidCssColor,
} from './variationHelpers';
import { isAddonGroupFull, missingAddonMessage } from './addonHelpers';
import {
    buildEmailShareUrl,
    buildWhatsAppShareUrl,
    calculateInstallmentMonthly,
    calculateSaveAmount,
    calculateScoinReward,
} from './pdpCalculators';
import { formatMoney } from '@/utils/money';
import { getCompareIds, onCompareChange, toggleCompare } from '@/utils/compare';
import { useCtaBarVisibility } from '@/hooks/useCtaBarVisibility';
import type { PageProps } from '@/types';

// ─── Settings shape (all CMS-configurable via the SettingsPanel) ─────────────

interface InstallmentSettings {
    enabled: boolean;
    tenureMonths: number;
    interestLabel: string;
    provider: string;
    banks: string[];
    minAmountMinor: number;
    infoUrl: string;
}

interface ScoinSettings {
    enabled: boolean;
    /** Percentage of the price, e.g. 6 means 6%. */
    rate: number;
    label: string;
}

interface BadgeSetting {
    text: string;
    bgColor: string;
    textColor: string;
}

interface ShareEarnSettings {
    enabled: boolean;
    label: string;
    /** Optional override; empty = use the current page URL. */
    shareUrl: string;
    message: string;
}

interface SummarySettings {
    installment: InstallmentSettings;
    scoin: ScoinSettings;
    badges: BadgeSetting[];
    showSku: boolean;
    showWishlist: boolean;
    showCompare: boolean;
    showShareEarn: boolean;
    shareEarn: ShareEarnSettings;
    ratingLinkTarget: string;
    buyNow: { enabled: boolean; label: string };
    buyNowUrl: string;
    addToCartLabel: string;
    tncUrl: string;
}

const DEFAULT_SETTINGS: SummarySettings = {
    installment: {
        enabled: true,
        tenureMonths: 36,
        interestLabel: '0% Interest',
        provider: '',
        banks: [],
        minAmountMinor: 0,
        infoUrl: '',
    },
    scoin: {
        enabled: true,
        rate: 1,
        label: 'S-Coin',
    },
    badges: [],
    showSku: true,
    showWishlist: true,
    showCompare: true,
    showShareEarn: true,
    shareEarn: {
        enabled: true,
        label: 'Share & Earn',
        shareUrl: '',
        message: 'Check out this product:',
    },
    ratingLinkTarget: '#reviews-heading',
    buyNow: { enabled: false, label: 'Buy Now' },
    buyNowUrl: '',
    addToCartLabel: 'Add to Cart',
    tncUrl: '',
};

function readSettings(raw: Record<string, unknown>): SummarySettings {
    const installment = (raw.installment as Partial<InstallmentSettings> | undefined) ?? {};
    const scoin = (raw.scoin as Partial<ScoinSettings> | undefined) ?? {};
    const shareEarn = (raw.shareEarn as Partial<ShareEarnSettings> | undefined) ?? {};
    const buyNow = (raw.buyNow as Partial<SummarySettings['buyNow']> | undefined) ?? {};

    return {
        installment: { ...DEFAULT_SETTINGS.installment, ...installment },
        scoin: { ...DEFAULT_SETTINGS.scoin, ...scoin },
        badges: Array.isArray(raw.badges) ? (raw.badges as BadgeSetting[]) : DEFAULT_SETTINGS.badges,
        showSku: typeof raw.showSku === 'boolean' ? raw.showSku : DEFAULT_SETTINGS.showSku,
        showWishlist: typeof raw.showWishlist === 'boolean' ? raw.showWishlist : DEFAULT_SETTINGS.showWishlist,
        showCompare: typeof raw.showCompare === 'boolean' ? raw.showCompare : DEFAULT_SETTINGS.showCompare,
        showShareEarn: typeof raw.showShareEarn === 'boolean' ? raw.showShareEarn : DEFAULT_SETTINGS.showShareEarn,
        shareEarn: { ...DEFAULT_SETTINGS.shareEarn, ...shareEarn },
        ratingLinkTarget: (raw.ratingLinkTarget as string) || DEFAULT_SETTINGS.ratingLinkTarget,
        buyNow: { ...DEFAULT_SETTINGS.buyNow, ...buyNow },
        buyNowUrl: (raw.buyNowUrl as string) ?? DEFAULT_SETTINGS.buyNowUrl,
        addToCartLabel: (raw.addToCartLabel as string) || DEFAULT_SETTINGS.addToCartLabel,
        tncUrl: (raw.tncUrl as string) ?? DEFAULT_SETTINGS.tncUrl,
    };
}

// ─── Sub-components ──────────────────────────────────────────────────────────

function StarRating({ rating }: { rating: number }) {
    return (
        <div className="flex items-center gap-1">
            {[1, 2, 3, 4, 5].map((star) => (
                <span
                    key={star}
                    className={`text-base ${star <= Math.round(rating) ? 'text-amber-400' : 'text-gray-200'}`}
                >
                    ★
                </span>
            ))}
        </div>
    );
}

// ─── Color swatch button ─────────────────────────────────────────────────────

interface SwatchButtonProps {
    value: string;
    isSelected: boolean;
    onSelect: () => void;
}

function ColorSwatch({ value, isSelected, onSelect }: SwatchButtonProps) {
    const isColor = isValidCssColor(value);

    return (
        <button
            type="button"
            aria-pressed={isSelected}
            aria-label={value}
            onClick={onSelect}
            title={value}
            className={[
                'h-8 w-8 rounded-full border-2 transition-all focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:ring-offset-1',
                isSelected ? 'border-blue-600 scale-110 shadow-md' : 'border-gray-300 hover:border-gray-400',
            ].join(' ')}
            style={isColor ? { backgroundColor: value } : undefined}
        >
            {!isColor && (
                <span className="flex h-full w-full items-center justify-center text-xs font-semibold leading-none text-gray-700">
                    {value.slice(0, 2).toUpperCase()}
                </span>
            )}
        </button>
    );
}

function ChipButton({ value, isSelected, onSelect }: SwatchButtonProps) {
    return (
        <button
            type="button"
            aria-pressed={isSelected}
            onClick={onSelect}
            className={[
                'rounded border px-3 py-1 text-sm font-medium transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500',
                isSelected
                    ? 'border-blue-600 bg-blue-50 text-blue-700'
                    : 'border-gray-300 bg-white text-gray-700 hover:border-blue-400',
            ].join(' ')}
        >
            {value}
        </button>
    );
}

// ─── Variation attribute selector ────────────────────────────────────────────

interface AttributeSelectorProps {
    variations: StorefrontVariation[];
    selected: Record<string, string>;
    onChange: (attr: string, value: string) => void;
}

function AttributeSelector({ variations, selected, onChange }: AttributeSelectorProps) {
    const attributes = deriveAttributes(variations);
    if (attributes.length === 0) return null;

    return (
        <div className="space-y-4">
            {attributes.map((attr) => {
                const isColor = isColorAttribute(attr.name);
                const currentVal = selected[attr.name] ?? '';

                return (
                    <fieldset key={attr.name} className="space-y-2">
                        <legend className="text-sm font-semibold text-gray-700">
                            {attr.name}
                            {currentVal && (
                                <span className="ml-1 font-normal text-gray-500">: {currentVal}</span>
                            )}
                        </legend>

                        {isColor ? (
                            /* Color swatches */
                            <div className="flex flex-wrap gap-2" role="group" aria-label={`Select ${attr.name}`}>
                                {attr.values.map((val) => (
                                    <ColorSwatch
                                        key={val}
                                        value={val}
                                        isSelected={currentVal === val}
                                        onSelect={() => { onChange(attr.name, val); }}
                                    />
                                ))}
                            </div>
                        ) : (
                            /* Chips for non-color attributes (storage, model, etc.) */
                            <div className="flex flex-wrap gap-2" role="group" aria-label={`Select ${attr.name}`}>
                                {attr.values.map((val) => (
                                    <ChipButton
                                        key={val}
                                        value={val}
                                        isSelected={currentVal === val}
                                        onSelect={() => { onChange(attr.name, val); }}
                                    />
                                ))}
                            </div>
                        )}
                    </fieldset>
                );
            })}
        </div>
    );
}

// ─── Add-on group selector (warranty / bundle options) ───────────────────────

interface AddonGroupSelectorProps {
    groups: StorefrontAddonGroup[];
    selected: number[];
    onToggle: (id: number) => void;
    currency: string;
}

function AddonGroupSelector({ groups, selected, onToggle, currency }: AddonGroupSelectorProps) {
    if (groups.length === 0) return null;

    return (
        <div className="space-y-4">
            {groups.map((group) => {
                const groupFull = isAddonGroupFull(group, selected);

                return (
                    <fieldset key={group.id} className="space-y-2">
                        <legend className="text-sm font-semibold text-gray-700">
                            {group.name}
                            {group.is_required && (
                                <span className="ml-1 text-xs font-normal text-red-500">(Required)</span>
                            )}
                        </legend>
                        <div className="flex flex-wrap gap-2" role="group" aria-label={`Select ${group.name}`}>
                            {group.options.map((option) => {
                                const isSelected = selected.includes(option.id);
                                const disabled = !isSelected && groupFull;

                                return (
                                    <button
                                        key={option.id}
                                        type="button"
                                        aria-pressed={isSelected}
                                        disabled={disabled}
                                        onClick={() => onToggle(option.id)}
                                        className={[
                                            'rounded border px-3 py-1.5 text-sm font-medium transition-colors focus:outline-none focus-visible:ring-2 focus-visible:ring-blue-500',
                                            isSelected
                                                ? 'border-blue-600 bg-blue-50 text-blue-700'
                                                : 'border-gray-300 bg-white text-gray-700 hover:border-blue-400',
                                            disabled ? 'cursor-not-allowed opacity-50 hover:border-gray-300' : '',
                                        ].join(' ')}
                                    >
                                        {option.label}
                                        {option.price_delta !== 0 && (
                                            <span className={isSelected ? 'ml-1.5 text-blue-500' : 'ml-1.5 text-gray-400'}>
                                                {option.price_delta > 0 ? '+' : '−'}
                                                {formatMoney(Math.abs(option.price_delta), currency)}
                                            </span>
                                        )}
                                    </button>
                                );
                            })}
                        </div>
                    </fieldset>
                );
            })}
        </div>
    );
}

// ─── Price block ─────────────────────────────────────────────────────────────

interface PriceBlockProps {
    /** Effective price in integer minor units. */
    effective: number;
    /** Original regular price in minor units; present only when on sale. */
    regular: number | null;
    currency?: string;
}

function PriceBlock({ effective, regular, currency = 'MYR' }: PriceBlockProps) {
    const isOnSale = regular !== null && effective < regular;
    const saveMinor = calculateSaveAmount(effective, regular);

    return (
        <div className="flex flex-wrap items-baseline gap-2">
            <span className="text-3xl font-extrabold text-gray-900">
                {formatMoney(effective, currency)}
            </span>
            {isOnSale && regular !== null && (
                <>
                    <span className="text-lg text-gray-400 line-through">
                        {formatMoney(regular, currency)}
                    </span>
                    <span className="text-sm font-bold text-red-600">
                        Save {formatMoney(saveMinor, currency)}
                    </span>
                </>
            )}
        </div>
    );
}

// ─── Installment card ────────────────────────────────────────────────────────

function InstallmentCard({
    settings,
    effectiveMinor,
    currency,
}: {
    settings: InstallmentSettings;
    effectiveMinor: number;
    currency: string;
}) {
    if (!settings.enabled || effectiveMinor < settings.minAmountMinor) return null;

    const monthly = calculateInstallmentMonthly(effectiveMinor, settings.tenureMonths);
    const banks = settings.banks.map((b) => b.trim()).filter(Boolean);

    return (
        <div className="rounded-lg border border-rose-100 bg-rose-50 px-4 py-3">
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-sm">
                <span className="text-gray-600">From</span>
                <span className="text-lg font-bold text-red-600">{formatMoney(monthly, currency)}/month</span>
                <span className="text-gray-400" aria-hidden="true">·</span>
                <span className="font-medium text-gray-700">{settings.interestLabel}</span>
                <span className="text-gray-400" aria-hidden="true">·</span>
                <span className="text-gray-700">Up to {settings.tenureMonths} Months</span>
                {settings.infoUrl && (
                    <a
                        href={settings.infoUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="text-gray-400 hover:text-gray-600"
                        aria-label="Installment terms"
                        title="Installment terms"
                    >
                        ⓘ
                    </a>
                )}
            </div>
            {(settings.provider || banks.length > 0) && (
                <p className="mt-1 text-xs text-gray-500">
                    {settings.provider && <span>via {settings.provider}</span>}
                    {settings.provider && banks.length > 0 && ' — '}
                    {banks.join(', ')}
                </p>
            )}
            <p className="mt-1 text-[11px] text-gray-400">Estimated instalment. Subject to bank approval.</p>
        </div>
    );
}

// ─── S-Coin card ─────────────────────────────────────────────────────────────

function ScoinCard({
    settings,
    effectiveMinor,
    currency,
}: {
    settings: ScoinSettings;
    effectiveMinor: number;
    currency: string;
}) {
    if (!settings.enabled) return null;

    const reward = calculateScoinReward(effectiveMinor, settings.rate);
    if (reward <= 0) return null;

    return (
        <div className="flex items-center justify-between rounded-lg border border-amber-100 bg-amber-50 px-4 py-3">
            <div className="flex items-center gap-2 text-sm">
                <span className="flex h-6 w-6 items-center justify-center rounded-full bg-amber-400 text-xs font-bold text-white" aria-hidden="true">
                    S
                </span>
                <span className="text-gray-700">
                    Earn <span className="font-bold text-amber-700">{formatMoney(reward, currency)}</span> worth of {settings.label}
                </span>
            </div>
            <span className="text-gray-300" aria-hidden="true">›</span>
        </div>
    );
}

// ─── Share & Earn menu ───────────────────────────────────────────────────────

function ShareEarnMenu({ settings, product }: { settings: ShareEarnSettings; product: StorefrontProduct }) {
    const [open, setOpen] = useState(false);
    const [feedback, setFeedback] = useState<string | null>(null);

    function currentUrl(): string {
        if (settings.shareUrl) return settings.shareUrl;
        return typeof window !== 'undefined' ? window.location.href : '';
    }

    function handleTriggerClick() {
        const url = currentUrl();
        if (typeof navigator !== 'undefined' && typeof navigator.share === 'function') {
            navigator.share({ title: product.name, text: settings.message, url }).catch(() => undefined);
            return;
        }
        setOpen((v) => !v);
    }

    function handleCopyLink() {
        const url = currentUrl();
        if (typeof navigator !== 'undefined' && navigator.clipboard) {
            navigator.clipboard.writeText(url)
                .then(() => setFeedback('Link copied!'))
                .catch(() => setFeedback('Could not copy the link.'));
        }
        setOpen(false);
    }

    return (
        <div className="relative">
            <button
                type="button"
                onClick={handleTriggerClick}
                className="flex items-center gap-1 text-sm text-gray-500 hover:text-blue-600"
            >
                ↗ {settings.label}
            </button>

            {open && (
                <div className="absolute left-0 top-full z-10 mt-1 w-44 rounded-lg border border-gray-200 bg-white py-1 shadow-lg">
                    <a
                        href={buildWhatsAppShareUrl(currentUrl(), settings.message)}
                        target="_blank"
                        rel="noopener noreferrer"
                        onClick={() => setOpen(false)}
                        className="block px-3 py-2 text-sm text-gray-700 hover:bg-gray-50"
                    >
                        WhatsApp
                    </a>
                    <button
                        type="button"
                        onClick={handleCopyLink}
                        className="block w-full px-3 py-2 text-left text-sm text-gray-700 hover:bg-gray-50"
                    >
                        Copy link
                    </button>
                    <a
                        href={buildEmailShareUrl(product.name, settings.message, currentUrl())}
                        onClick={() => setOpen(false)}
                        className="block px-3 py-2 text-sm text-gray-700 hover:bg-gray-50"
                    >
                        Email
                    </a>
                </div>
            )}

            {feedback && (
                <p role="status" aria-live="polite" className="absolute left-0 top-full mt-1 whitespace-nowrap text-xs text-gray-500">
                    {feedback}
                </p>
            )}
        </div>
    );
}

// ─── Main summary view ───────────────────────────────────────────────────────

function SummaryView({ product, settings }: { product: StorefrontProduct; settings: SummarySettings }) {
    const variations = product.variations ?? [];

    // Shared variant/quantity selection state (also read by ProductGalleryWidget).
    const {
        selectedAttributes,
        setAttribute,
        quantity,
        setQuantity,
        isVariable,
        matchedVariation,
        effectiveMinor,
        regularMinor,
        sku,
        inStock,
        activeImageUrl,
        addonGroups,
        selectedAddOns,
        toggleAddOn,
        addToCartPayload,
    } = useProductConfigurator();

    // Cart / wishlist / compare wiring
    const { auth, wishlist, commerce } = usePage<PageProps>().props;
    const buyNowEnabled = commerce?.buyNowEnabled ?? false;
    const isGuest = auth.user === null || auth.user === undefined;
    const isWishlisted = wishlist?.product_ids?.includes(product.id) ?? false;

    const [addingToCart, setAddingToCart] = useState(false);
    const [cartFeedback, setCartFeedback] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

    const [wishlistBusy, setWishlistBusy] = useState(false);
    const [wishlistFeedback, setWishlistFeedback] = useState<{ type: 'success' | 'error'; text: string } | null>(null);

    const [compareIds, setCompareIds] = useState<number[]>([]);
    const [compareFeedback, setCompareFeedback] = useState<string | null>(null);
    const isComparing = compareIds.includes(product.id);

    useEffect(() => {
        setCompareIds(getCompareIds());
        return onCompareChange(setCompareIds);
    }, []);

    const { sentinelRef, showBar } = useCtaBarVisibility();

    const missingAddon = missingAddonMessage(addonGroups, selectedAddOns);
    const addToCartDisabled =
        (isVariable && matchedVariation === null) || missingAddon !== null || !inStock || addingToCart;

    function handleAddToCart(e: React.MouseEvent) {
        e.preventDefault();
        if (addToCartDisabled) return;

        setAddingToCart(true);
        setCartFeedback(null);

        const { product_id, quantity: cartQuantity, variation_id, addon_option_ids } = addToCartPayload();

        router.post(
            route('cart.add'),
            { product_id, quantity: cartQuantity, variation_id, addon_option_ids },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: (page) => {
                    const flash = (page.props as { flash?: { success?: string; error?: string } }).flash;
                    if (flash?.error) {
                        setCartFeedback({ type: 'error', text: flash.error });
                    } else {
                        setCartFeedback({ type: 'success', text: flash?.success ?? 'Added to cart.' });
                    }
                },
                onError: () => {
                    setCartFeedback({ type: 'error', text: 'Could not add to cart. Please try again.' });
                },
                onFinish: () => setAddingToCart(false),
            },
        );
    }

    // An explicit settings.buyNowUrl always wins (lets an admin point the
    // button elsewhere); otherwise default to the built-in express-checkout
    // endpoint. The route is always registered — commerce.buyNowEnabled
    // (checked in showBuyNow below) is what actually gates the feature.
    const buyNowUrl = settings.buyNowUrl.trim() !== '' ? settings.buyNowUrl : route('buy-now.store');

    function handleBuyNow(e: React.MouseEvent) {
        e.preventDefault();
        if (addToCartDisabled || !buyNowUrl) return;

        setCartFeedback(null);

        const { product_id, quantity: buyQuantity, variation_id, addon_option_ids } = addToCartPayload();

        router.post(buyNowUrl, { product_id, quantity: buyQuantity, variation_id, addon_option_ids }, {
            preserveScroll: (page) => page.component === 'Storefront/Product',
            preserveState: true,
            onSuccess: (page) => {
                const flash = (page.props as { flash?: { error?: string } }).flash;
                if (flash?.error) setCartFeedback({ type: 'error', text: flash.error });
            },
            onError: () => {
                setCartFeedback({ type: 'error', text: 'Could not start checkout. Please try again.' });
            },
        });
    }

    function handleToggleWishlist(e: React.MouseEvent) {
        e.preventDefault();
        if (wishlistBusy) return;

        if (isGuest) {
            router.visit(route('login'));
            return;
        }

        setWishlistBusy(true);
        setWishlistFeedback(null);

        router.post(
            route('wishlist.toggle'),
            {
                product_id: product.id,
                variation_id: matchedVariation?.id ?? null,
            },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: (page) => {
                    const flash = (page.props as { flash?: { success?: string; error?: string } }).flash;
                    if (flash?.error) {
                        setWishlistFeedback({ type: 'error', text: flash.error });
                    } else {
                        setWishlistFeedback({ type: 'success', text: flash?.success ?? 'Wishlist updated.' });
                    }
                },
                onError: () => {
                    setWishlistFeedback({ type: 'error', text: 'Could not update wishlist. Please try again.' });
                },
                onFinish: () => setWishlistBusy(false),
            },
        );
    }

    function handleToggleCompare(e: React.MouseEvent) {
        e.preventDefault();
        const wasComparing = compareIds.includes(product.id);
        const next = toggleCompare(product.id);
        setCompareIds(next);

        if (!wasComparing && !next.includes(product.id)) {
            setCompareFeedback('You can compare up to 4 products at a time.');
        } else {
            setCompareFeedback(next.includes(product.id) ? 'Added to compare.' : 'Removed from compare.');
        }
    }

    const showBuyNow = settings.buyNow.enabled && buyNowEnabled && buyNowUrl !== '';
    const hasRating = typeof product.rating === 'number';
    const hasReviews = typeof product.review_count === 'number' && product.review_count > 0;

    return (
        <div className="space-y-4">
            {/* Brand */}
            {product.brand && (
                <span className="text-xs font-semibold uppercase tracking-wider text-blue-600">
                    {product.brand.name}
                </span>
            )}

            {/* Name + badges */}
            <div className="flex flex-wrap items-center gap-2">
                <h1 className="text-2xl font-bold text-gray-900 leading-snug">{product.name}</h1>
                {settings.badges.map((badge, i) => (
                    <span
                        key={i}
                        className="rounded px-2 py-0.5 text-xs font-bold uppercase"
                        style={{ backgroundColor: badge.bgColor, color: badge.textColor }}
                    >
                        {badge.text}
                    </span>
                ))}
            </div>

            {/* SKU */}
            {settings.showSku && sku && (
                <p className="text-xs text-gray-400">SKU: {sku}</p>
            )}

            {/* Price block */}
            <PriceBlock effective={effectiveMinor} regular={regularMinor} />

            {/* Installment + S-Coin */}
            <InstallmentCard settings={settings.installment} effectiveMinor={effectiveMinor} currency="MYR" />
            <ScoinCard settings={settings.scoin} effectiveMinor={effectiveMinor} currency="MYR" />

            {/* Rating + wishlist + share row */}
            <div className="flex flex-wrap items-center gap-3">
                {hasRating && (
                    <div className="flex items-center gap-1.5">
                        <StarRating rating={product.rating as number} />
                        {hasReviews && (
                            <a href={settings.ratingLinkTarget} className="text-sm text-gray-500 underline hover:text-blue-600">
                                ({product.review_count} Reviews)
                            </a>
                        )}
                    </div>
                )}
                {settings.showWishlist && (
                    <button
                        type="button"
                        disabled={wishlistBusy}
                        onClick={handleToggleWishlist}
                        aria-pressed={isWishlisted}
                        aria-label={isWishlisted ? 'Remove from wishlist' : 'Add to wishlist'}
                        title={isWishlisted ? 'Remove from wishlist' : 'Add to wishlist'}
                        className={`text-lg disabled:cursor-not-allowed disabled:opacity-50 ${
                            isWishlisted ? 'text-red-500' : 'text-gray-400 hover:text-red-500'
                        }`}
                    >
                        {isWishlisted ? '♥' : '♡'}
                    </button>
                )}
                {settings.showShareEarn && settings.shareEarn.enabled && (
                    <ShareEarnMenu settings={settings.shareEarn} product={product} />
                )}
            </div>

            {/* Short description */}
            {product.short_description && (
                <p className="text-sm text-gray-600 leading-relaxed">{product.short_description}</p>
            )}

            {/* Variation image override (mirrors ProductGalleryWidget's activeImageUrl) */}
            {activeImageUrl && (
                <img
                    src={activeImageUrl}
                    alt={`${product.name} variation`}
                    className="h-32 w-32 rounded-lg object-cover border border-gray-200"
                    loading="lazy"
                    decoding="async"
                />
            )}

            {/* Variation selectors (colour swatches, storage/model chips) */}
            {isVariable && (
                <AttributeSelector
                    variations={variations}
                    selected={selectedAttributes}
                    onChange={setAttribute}
                />
            )}

            {/* Add-on groups (warranty / bundle options) — empty when the engine is disabled */}
            <AddonGroupSelector
                groups={addonGroups}
                selected={selectedAddOns}
                onToggle={toggleAddOn}
                currency="MYR"
            />

            {/* Stock status indicator */}
            <p
                className={`text-sm font-medium ${inStock ? 'text-green-600' : 'text-red-500'}`}
                aria-live="polite"
            >
                {inStock ? 'In Stock' : 'Out of Stock'}
            </p>

            {/* Quantity + Add to Cart + Buy Now */}
            <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
                <div className="flex items-center rounded-lg border border-gray-300">
                    <button
                        type="button"
                        onClick={(e) => { e.preventDefault(); setQuantity((q) => Math.max(1, q - 1)); }}
                        className="px-3 py-2 text-gray-600 hover:bg-gray-50"
                        aria-label="Decrease quantity"
                    >
                        −
                    </button>
                    <span className="w-10 text-center text-sm font-medium">{quantity}</span>
                    <button
                        type="button"
                        onClick={(e) => { e.preventDefault(); setQuantity((q) => q + 1); }}
                        className="px-3 py-2 text-gray-600 hover:bg-gray-50"
                        aria-label="Increase quantity"
                    >
                        +
                    </button>
                </div>
                <div className="flex flex-1 gap-3">
                    <button
                        type="button"
                        disabled={addToCartDisabled}
                        data-variation-id={matchedVariation?.id ?? undefined}
                        onClick={handleAddToCart}
                        className="flex-1 rounded-lg bg-gray-900 py-2.5 text-sm font-bold text-white shadow transition-colors hover:bg-gray-800 disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        {isVariable && matchedVariation === null
                            ? 'Select Options'
                            : addingToCart
                                ? 'Adding…'
                                : settings.addToCartLabel}
                    </button>
                    {showBuyNow && (
                        <button
                            type="button"
                            disabled={addToCartDisabled}
                            onClick={handleBuyNow}
                            className="flex-1 rounded-lg border-2 border-red-600 py-2.5 text-sm font-bold text-red-600 transition-colors hover:bg-red-50 disabled:cursor-not-allowed disabled:opacity-50"
                        >
                            {settings.buyNow.label}
                        </button>
                    )}
                </div>
            </div>

            {/* Sentinel for the mobile sticky CTA bar — marks where the inline buttons end */}
            <div ref={sentinelRef} aria-hidden="true" />

            {/* Mobile sticky CTA bar — shown once the inline buttons scroll out of view */}
            {showBar && (
                <div className="fixed inset-x-0 bottom-0 z-40 flex items-center gap-3 border-t border-gray-200 bg-white px-4 py-3 pb-[env(safe-area-inset-bottom)] shadow-[0_-2px_8px_rgba(0,0,0,0.08)] md:hidden">
                    <div className="flex-shrink-0">
                        <span className="block text-[10px] text-gray-500">Total</span>
                        <span className="block text-sm font-bold text-gray-900">{formatMoney(effectiveMinor, 'MYR')}</span>
                    </div>
                    <button
                        type="button"
                        disabled={addToCartDisabled}
                        onClick={handleAddToCart}
                        className="flex-1 rounded-lg bg-gray-900 py-2.5 text-sm font-bold text-white disabled:cursor-not-allowed disabled:opacity-50"
                    >
                        {isVariable && matchedVariation === null
                            ? 'Select Options'
                            : addingToCart
                                ? 'Adding…'
                                : settings.addToCartLabel}
                    </button>
                    {showBuyNow && (
                        <button
                            type="button"
                            disabled={addToCartDisabled}
                            onClick={handleBuyNow}
                            className="flex-1 rounded-lg border-2 border-red-600 py-2.5 text-sm font-bold text-red-600 disabled:cursor-not-allowed disabled:opacity-50"
                        >
                            {settings.buyNow.label}
                        </button>
                    )}
                </div>
            )}

            {/* Hint when variation not yet fully selected */}
            {isVariable && matchedVariation === null && (
                <p className="text-xs text-amber-600" role="status" aria-live="polite">
                    Please select all options to add this product to your cart.
                </p>
            )}
            {missingAddon && (
                <p className="text-xs text-amber-600" role="status" aria-live="polite">
                    {missingAddon}
                </p>
            )}

            {/* Add-to-cart feedback */}
            {cartFeedback && (
                <p
                    role="status"
                    aria-live="polite"
                    className={`text-sm font-medium ${cartFeedback.type === 'error' ? 'text-red-600' : 'text-green-600'}`}
                >
                    {cartFeedback.text}
                </p>
            )}

            {/* Compare */}
            {settings.showCompare && (
                <button
                    type="button"
                    onClick={handleToggleCompare}
                    aria-pressed={isComparing}
                    className={`flex items-center gap-1 text-sm ${isComparing ? 'text-blue-600' : 'text-gray-500 hover:text-blue-600'}`}
                >
                    {isComparing ? '⇄ In Compare' : '⇄ Compare'}
                </button>
            )}

            {/* Wishlist / compare feedback */}
            {wishlistFeedback && (
                <p
                    role="status"
                    aria-live="polite"
                    className={`text-xs font-medium ${wishlistFeedback.type === 'error' ? 'text-red-600' : 'text-green-600'}`}
                >
                    {wishlistFeedback.text}
                </p>
            )}
            {compareFeedback && (
                <p role="status" aria-live="polite" className="text-xs font-medium text-gray-500">
                    {compareFeedback}
                </p>
            )}

            {settings.tncUrl && (
                <a href={settings.tncUrl} target="_blank" rel="noopener noreferrer" className="block text-xs text-gray-400 underline">
                    Terms &amp; Conditions
                </a>
            )}
        </div>
    );
}

// ─── Editor placeholder ──────────────────────────────────────────────────────

function PlaceholderSummary() {
    return (
        <div className="space-y-3">
            <div className="h-3 w-20 rounded bg-blue-100" />
            <div className="h-7 w-4/5 rounded bg-gray-200" />
            <div className="h-8 w-2/5 rounded bg-gray-300" />
            <div className="h-10 w-full rounded-lg bg-rose-100" />
            <div className="h-10 w-full rounded-lg bg-amber-100" />
            <div className="h-3 w-full rounded bg-gray-100" />
            <div className="h-3 w-4/5 rounded bg-gray-100" />
            {/* Simulated variation swatches */}
            <div className="space-y-2">
                <div className="h-3 w-16 rounded bg-gray-200" />
                <div className="flex gap-2">
                    <div className="h-8 w-8 rounded-full bg-red-200 border border-gray-300" />
                    <div className="h-8 w-8 rounded-full bg-blue-200 border border-gray-300" />
                    <div className="h-8 w-8 rounded-full bg-green-200 border border-gray-300" />
                </div>
            </div>
            <div className="flex gap-3">
                <div className="h-10 w-28 rounded-lg border border-gray-200" />
                <div className="h-10 flex-1 rounded-lg bg-gray-800" />
            </div>
        </div>
    );
}

// ─── Widget wrappers ─────────────────────────────────────────────────────────

function Preview({ component }: WidgetPreviewProps) {
    const { currentProduct } = useStorefront();
    const settings = readSettings(component.settings);
    return currentProduct ? <SummaryView product={currentProduct} settings={settings} /> : <PlaceholderSummary />;
}

function Editor({ component, isSelected, onSelect }: WidgetEditorProps) {
    return (
        <div
            onClick={onSelect}
            className={`cursor-pointer rounded p-2 ${isSelected ? 'ring-2 ring-blue-500' : 'hover:ring-1 hover:ring-blue-300'}`}
        >
            <Preview component={component} />
        </div>
    );
}

// ─── Settings panel ──────────────────────────────────────────────────────────

function SettingsPanel({ component, onChange }: WidgetSettingsPanelProps) {
    const s = readSettings(component.settings);

    function update(patch: Partial<SummarySettings>) {
        onChange({ ...component.settings, ...s, ...patch });
    }

    function updateInstallment(patch: Partial<InstallmentSettings>) {
        update({ installment: { ...s.installment, ...patch } });
    }

    function updateScoin(patch: Partial<ScoinSettings>) {
        update({ scoin: { ...s.scoin, ...patch } });
    }

    function updateShareEarn(patch: Partial<ShareEarnSettings>) {
        update({ shareEarn: { ...s.shareEarn, ...patch } });
    }

    function updateBuyNow(patch: Partial<SummarySettings['buyNow']>) {
        update({ buyNow: { ...s.buyNow, ...patch } });
    }

    function updateBadge(index: number, patch: Partial<BadgeSetting>) {
        const next = s.badges.map((b, i) => (i === index ? { ...b, ...patch } : b));
        update({ badges: next });
    }

    function addBadge() {
        update({ badges: [...s.badges, { text: 'New', bgColor: '#10b981', textColor: '#ffffff' }] });
    }

    function removeBadge(index: number) {
        update({ badges: s.badges.filter((_, i) => i !== index) });
    }

    return (
        <div className="space-y-5 p-3">
            {/* Buttons */}
            <fieldset className="space-y-2">
                <legend className="mb-1 text-xs font-semibold text-gray-700">Buttons</legend>
                <input
                    type="text"
                    value={s.addToCartLabel}
                    onChange={(e) => update({ addToCartLabel: e.target.value })}
                    placeholder="Add to Cart label"
                    className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                />
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input
                        type="checkbox"
                        checked={s.buyNow.enabled}
                        onChange={(e) => updateBuyNow({ enabled: e.target.checked })}
                    />
                    Show Buy Now button
                </label>
                {s.buyNow.enabled && (
                    <>
                        <input
                            type="text"
                            value={s.buyNow.label}
                            onChange={(e) => updateBuyNow({ label: e.target.value })}
                            placeholder="Buy Now label"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <input
                            type="text"
                            value={s.buyNowUrl}
                            onChange={(e) => update({ buyNowUrl: e.target.value })}
                            placeholder="Buy Now endpoint URL (defaults to /buy-now)"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <p className="text-[11px] text-gray-400">
                            Leave blank to use the built-in express checkout. The button stays hidden
                            until an administrator enables Buy Now in Settings.
                        </p>
                    </>
                )}
            </fieldset>

            {/* Installment */}
            <fieldset className="space-y-2 border-t border-gray-100 pt-3">
                <legend className="mb-1 text-xs font-semibold text-gray-700">Installment</legend>
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input
                        type="checkbox"
                        checked={s.installment.enabled}
                        onChange={(e) => updateInstallment({ enabled: e.target.checked })}
                    />
                    Show installment estimate
                </label>
                {s.installment.enabled && (
                    <>
                        <div className="grid grid-cols-2 gap-2">
                            <label className="text-xs text-gray-600">
                                Tenure (months)
                                <input
                                    type="number"
                                    min={1}
                                    value={s.installment.tenureMonths}
                                    onChange={(e) => updateInstallment({ tenureMonths: parseInt(e.target.value) || 1 })}
                                    className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
                                />
                            </label>
                            <label className="text-xs text-gray-600">
                                Min amount (RM)
                                <input
                                    type="number"
                                    min={0}
                                    value={s.installment.minAmountMinor / 100}
                                    onChange={(e) => updateInstallment({ minAmountMinor: Math.round((parseFloat(e.target.value) || 0) * 100) })}
                                    className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
                                />
                            </label>
                        </div>
                        <input
                            type="text"
                            value={s.installment.interestLabel}
                            onChange={(e) => updateInstallment({ interestLabel: e.target.value })}
                            placeholder="e.g. 0% Interest"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <input
                            type="text"
                            value={s.installment.provider}
                            onChange={(e) => updateInstallment({ provider: e.target.value })}
                            placeholder="Payment provider (optional)"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <input
                            type="text"
                            value={s.installment.banks.join(',')}
                            onChange={(e) => updateInstallment({ banks: e.target.value.split(',') })}
                            placeholder="Participating banks, comma-separated"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <input
                            type="text"
                            value={s.installment.infoUrl}
                            onChange={(e) => updateInstallment({ infoUrl: e.target.value })}
                            placeholder="Terms info URL (optional)"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                    </>
                )}
            </fieldset>

            {/* S-Coin */}
            <fieldset className="space-y-2 border-t border-gray-100 pt-3">
                <legend className="mb-1 text-xs font-semibold text-gray-700">S-Coin reward</legend>
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input
                        type="checkbox"
                        checked={s.scoin.enabled}
                        onChange={(e) => updateScoin({ enabled: e.target.checked })}
                    />
                    Show S-Coin reward estimate
                </label>
                {s.scoin.enabled && (
                    <>
                        <label className="block text-xs text-gray-600">
                            Reward rate (%)
                            <input
                                type="number"
                                min={0}
                                step={0.5}
                                value={s.scoin.rate}
                                onChange={(e) => updateScoin({ rate: parseFloat(e.target.value) || 0 })}
                                className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
                            />
                        </label>
                        <input
                            type="text"
                            value={s.scoin.label}
                            onChange={(e) => updateScoin({ label: e.target.value })}
                            placeholder="Reward name, e.g. S-Coin"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                    </>
                )}
            </fieldset>

            {/* Badges */}
            <fieldset className="space-y-2 border-t border-gray-100 pt-3">
                <legend className="mb-1 text-xs font-semibold text-gray-700">Badges</legend>
                {s.badges.map((badge, i) => (
                    <div key={i} className="flex items-center gap-1">
                        <input
                            type="text"
                            value={badge.text}
                            onChange={(e) => updateBadge(i, { text: e.target.value })}
                            className="flex-1 rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <input
                            type="color"
                            value={badge.bgColor}
                            onChange={(e) => updateBadge(i, { bgColor: e.target.value })}
                            className="h-8 w-8 rounded border border-gray-300"
                            title="Background"
                        />
                        <button type="button" onClick={() => removeBadge(i)} className="px-2 text-sm text-red-500">
                            ×
                        </button>
                    </div>
                ))}
                <button type="button" onClick={addBadge} className="text-sm text-blue-600 hover:underline">
                    + Add badge
                </button>
            </fieldset>

            {/* Share & Earn / Wishlist / Compare / Links */}
            <fieldset className="space-y-2 border-t border-gray-100 pt-3">
                <legend className="mb-1 text-xs font-semibold text-gray-700">Social & links</legend>
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input type="checkbox" checked={s.showSku} onChange={(e) => update({ showSku: e.target.checked })} />
                    Show SKU
                </label>
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input type="checkbox" checked={s.showWishlist} onChange={(e) => update({ showWishlist: e.target.checked })} />
                    Show wishlist button
                </label>
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input type="checkbox" checked={s.showCompare} onChange={(e) => update({ showCompare: e.target.checked })} />
                    Show compare button
                </label>
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input type="checkbox" checked={s.showShareEarn} onChange={(e) => update({ showShareEarn: e.target.checked })} />
                    Show Share &amp; Earn
                </label>
                {s.showShareEarn && (
                    <>
                        <input
                            type="text"
                            value={s.shareEarn.label}
                            onChange={(e) => updateShareEarn({ label: e.target.value })}
                            placeholder="Share label"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <input
                            type="text"
                            value={s.shareEarn.message}
                            onChange={(e) => updateShareEarn({ message: e.target.value })}
                            placeholder="Share message"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                    </>
                )}
                <input
                    type="text"
                    value={s.ratingLinkTarget}
                    onChange={(e) => update({ ratingLinkTarget: e.target.value })}
                    placeholder="Reviews anchor, e.g. #reviews-heading"
                    className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                />
                <input
                    type="text"
                    value={s.tncUrl}
                    onChange={(e) => update({ tncUrl: e.target.value })}
                    placeholder="Terms & Conditions URL (optional)"
                    className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                />
            </fieldset>
        </div>
    );
}

// ─── Widget definition ───────────────────────────────────────────────────────

const def: WidgetDefinition = {
    type: 'product-summary',
    version: 2,
    category: 'commerce',
    label: 'Product Summary',
    icon: '📄',
    hasChildren: false,
    defaultSettings: { ...DEFAULT_SETTINGS },
    defaultStyles: { desktop: {} },
    EditorComponent: Editor,
    PreviewComponent: Preview,
    SettingsPanel,
};

registerWidget(def);
export default def;

// Re-export sub-component for chip-only scenarios (used in tests / storybook)
export { ChipButton };

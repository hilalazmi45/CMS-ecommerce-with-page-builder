import { useRef } from 'react';
import { Link } from '@inertiajs/react';
import { registerWidget } from '../registry';
import type {
    WidgetDefinition,
    WidgetEditorProps,
    WidgetPreviewProps,
    WidgetSettingsPanelProps,
} from '../types';
import type { StorefrontProduct } from '../render/StorefrontContext';

// ─── Reusable card component (Woodmart "standard" product loop parity) ────────

/**
 * Renders a single product card matching the Woodmart Elementor "Products"
 * element: image with hover swap to the second gallery image, sale / featured
 * labels, category label, a title linking to the product detail page, star
 * rating, and price (sale price shown in red).
 */
export function ProductCard({ product }: { product: StorefrontProduct }) {
    const productUrl = route('storefront.product', { product: product.slug });
    const images = product.images ?? [];
    const featuredImage = images.find((img) => img.is_featured) ?? images[0];
    // Second image is revealed on hover (Woodmart grid_gallery hover).
    const hoverImage = images.find((img) => img.id !== featuredImage?.id) ?? null;

    const regular = product.regular_price;
    const sale = product.sale_price;
    const effectiveCents = sale !== null && sale !== undefined ? sale : (regular ?? 0);
    const effectivePriceRM = effectiveCents / 100;
    const regularPriceRM = regular !== null && regular !== undefined ? regular / 100 : null;
    const isOnSale =
        sale !== null &&
        sale !== undefined &&
        regular !== null &&
        regular !== undefined &&
        sale < regular;
    const discountPct =
        isOnSale && regularPriceRM
            ? Math.round(((regularPriceRM - effectivePriceRM) / regularPriceRM) * 100)
            : 0;
    const outOfStock = product.stock_status === 'outofstock';
    const category = product.categories?.[0];
    const rating = typeof product.rating === 'number' ? product.rating : null;
    const reviewCount = typeof product.review_count === 'number' ? product.review_count : 0;

    return (
        <div className="wd-product group relative flex flex-col text-left">
            {/* ── Thumbnail ─────────────────────────────────────────────── */}
            <Link
                href={productUrl}
                className="wd-product-thumb relative mb-3 block aspect-square w-full overflow-hidden rounded-md bg-gray-50"
            >
                {/* Labels (top-left) */}
                <div className="pointer-events-none absolute left-2 top-2 z-10 flex flex-col gap-1">
                    {isOnSale && discountPct > 0 && (
                        <span className="rounded-sm bg-rose-500 px-2 py-0.5 text-[11px] font-semibold leading-none text-white">
                            -{discountPct}%
                        </span>
                    )}
                    {product.is_featured && !isOnSale && (
                        <span className="rounded-sm bg-emerald-500 px-2 py-0.5 text-[11px] font-semibold leading-none text-white">
                            Featured
                        </span>
                    )}
                    {outOfStock && (
                        <span className="rounded-sm bg-gray-700 px-2 py-0.5 text-[11px] font-semibold leading-none text-white">
                            Out of stock
                        </span>
                    )}
                </div>

                {/* Base + hover image */}
                {featuredImage ? (
                    <>
                        <img
                            src={featuredImage.url}
                            alt={featuredImage.alt ?? product.name}
                            loading="lazy"
                            className={`absolute inset-0 h-full w-full object-contain transition-opacity duration-300 ${
                                hoverImage ? 'group-hover:opacity-0' : 'group-hover:scale-105'
                            }`}
                        />
                        {hoverImage && (
                            <img
                                src={hoverImage.url}
                                alt={hoverImage.alt ?? product.name}
                                loading="lazy"
                                className="absolute inset-0 h-full w-full object-contain opacity-0 transition-opacity duration-300 group-hover:opacity-100"
                            />
                        )}
                    </>
                ) : (
                    <div className="flex h-full w-full items-center justify-center text-4xl text-gray-300">
                        🛍
                    </div>
                )}
            </Link>

            {/* ── Info ──────────────────────────────────────────────────── */}
            {category && (
                <span className="mb-1 text-[11px] font-medium uppercase tracking-wide text-gray-400">
                    {category.name}
                </span>
            )}

            <Link href={productUrl} className="mb-1 block">
                <p className="line-clamp-2 text-sm font-normal leading-snug text-gray-800 transition-colors hover:text-blue-700">
                    {product.name}
                </p>
            </Link>

            {/* Rating (only when the backend supplies it) */}
            {rating !== null && (
                <div className="mb-1 flex items-center gap-1" aria-label={`Rated ${rating} out of 5`}>
                    <span className="text-sm leading-none text-amber-400" aria-hidden="true">
                        {'★★★★★'.slice(0, Math.round(rating))}
                        <span className="text-gray-300">{'★★★★★'.slice(Math.round(rating))}</span>
                    </span>
                    {reviewCount > 0 && <span className="text-[11px] text-gray-400">({reviewCount})</span>}
                </div>
            )}

            {/* Price */}
            <div className="mb-2 flex items-baseline gap-2">
                <span className={`text-base font-bold ${isOnSale ? 'text-red-600' : 'text-gray-900'}`}>
                    RM {effectivePriceRM.toFixed(2)}
                </span>
                {isOnSale && regularPriceRM !== null && (
                    <span className="text-xs text-gray-400 line-through">RM {regularPriceRM.toFixed(2)}</span>
                )}
            </div>
        </div>
    );
}

// ─── Carousel wrapper (Woodmart "Products" carousel parity) ───────────────────

/**
 * Horizontal, scroll-snapping product carousel with prev/next controls.
 * Item width tracks the desktop `columns` count and collapses on tablet/mobile,
 * mirroring the responsive grid helper. SSR-safe: scrolling only runs in a
 * client event handler.
 */
export function ProductCarousel({
    id,
    products,
    columns,
    gap = '16px',
}: {
    id: string;
    products: StorefrontProduct[];
    columns: number;
    gap?: string;
}) {
    const trackRef = useRef<HTMLDivElement>(null);
    const cols = Math.max(1, columns || 1);
    const cls = `pb-carousel-${id}`;
    const css =
        `.${cls}-track{display:flex;gap:${gap};overflow-x:auto;scroll-snap-type:x mandatory;scroll-behavior:smooth;scrollbar-width:none;-ms-overflow-style:none;}` +
        `.${cls}-track::-webkit-scrollbar{display:none;}` +
        `.${cls}-track>*{flex:0 0 calc((100% - ${cols - 1} * ${gap}) / ${cols});scroll-snap-align:start;}` +
        `@media (max-width:1024px){.${cls}-track>*{flex-basis:calc((100% - 2 * ${gap}) / 3);}}` +
        `@media (max-width:640px){.${cls}-track>*{flex-basis:calc((100% - ${gap}) / 2);}}`;

    const scroll = (dir: -1 | 1) => {
        const el = trackRef.current;
        if (el) el.scrollBy({ left: dir * el.clientWidth * 0.85, behavior: 'smooth' });
    };

    return (
        <div className="relative">
            <style>{css}</style>
            <div ref={trackRef} className={`${cls}-track`}>
                {products.map((product) => (
                    <ProductCard key={product.id} product={product} />
                ))}
            </div>
            {products.length > cols && (
                <>
                    <button
                        type="button"
                        onClick={() => scroll(-1)}
                        aria-label="Previous products"
                        className="absolute -left-3 top-[38%] z-10 flex h-9 w-9 -translate-y-1/2 items-center justify-center rounded-full bg-white text-lg text-gray-700 shadow-md transition-colors hover:bg-gray-900 hover:text-white"
                    >
                        ‹
                    </button>
                    <button
                        type="button"
                        onClick={() => scroll(1)}
                        aria-label="Next products"
                        className="absolute -right-3 top-[38%] z-10 flex h-9 w-9 -translate-y-1/2 items-center justify-center rounded-full bg-white text-lg text-gray-700 shadow-md transition-colors hover:bg-gray-900 hover:text-white"
                    >
                        ›
                    </button>
                </>
            )}
        </div>
    );
}

// ─── Placeholder card (editor / no context) ──────────────────────────────────

function PlaceholderCard() {
    return (
        <div className="flex flex-col">
            <div className="mb-3 aspect-square w-full rounded-md bg-gray-100" />
            <div className="mb-1 h-2.5 w-1/4 rounded bg-gray-200" />
            <div className="mb-2 h-3 w-3/4 rounded bg-gray-200" />
            <div className="h-3 w-1/3 rounded bg-blue-200" />
        </div>
    );
}

// ─── Widget preview/editor/settings ─────────────────────────────────────────

function Preview({ component: _component }: WidgetPreviewProps) {
    // Stand-alone widget renders a single placeholder in the editor
    return (
        <div className="max-w-xs">
            <PlaceholderCard />
        </div>
    );
}

function Editor({ component, isSelected, onSelect }: WidgetEditorProps) {
    return (
        <div
            onClick={onSelect}
            className={`cursor-pointer rounded p-1 ${isSelected ? 'ring-2 ring-blue-500' : 'hover:ring-1 hover:ring-blue-300'}`}
        >
            <Preview component={component} />
        </div>
    );
}

function SettingsPanel({ component: _component, onChange: _onChange, onStyleChange: _onStyleChange }: WidgetSettingsPanelProps) {
    return (
        <div className="p-3">
            <p className="text-xs text-gray-500">
                Product Card renders automatically inside Product Grid or Related Products widgets.
                Place it there to configure it.
            </p>
        </div>
    );
}

const def: WidgetDefinition = {
    type: 'product-card',
    version: 1,
    category: 'commerce',
    label: 'Product Card',
    icon: '🃏',
    hasChildren: false,
    defaultSettings: {},
    defaultStyles: { desktop: {} },
    EditorComponent: Editor,
    PreviewComponent: Preview,
    SettingsPanel,
};

registerWidget(def);
export default def;

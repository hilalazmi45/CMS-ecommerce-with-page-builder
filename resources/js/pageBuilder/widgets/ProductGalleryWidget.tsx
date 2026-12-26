import { useEffect, useRef, useState } from 'react';
import { registerWidget } from '../registry';
import type {
    WidgetDefinition,
    WidgetEditorProps,
    WidgetPreviewProps,
    WidgetSettingsPanelProps,
} from '../types';
import { useStorefront } from '../render/StorefrontContext';
import type { StorefrontProductImage } from '../render/StorefrontContext';
import { useProductConfigurator } from '../render/ProductConfiguratorContext';

// ─── Settings shape ──────────────────────────────────────────────────────────

type ThumbnailPosition = 'left' | 'bottom';
type ZoomMode = 'hover' | 'click';
type AspectRatio = 'square' | '4/3' | 'auto';
type BannerPosition = 'top-left' | 'top-right' | 'bottom-left' | 'bottom-right';

interface PromoBannerSettings {
    enabled: boolean;
    text: string;
    imageUrl: string;
    position: BannerPosition;
    bgColor: string;
    textColor: string;
}

interface GallerySettings {
    thumbnailPosition: ThumbnailPosition;
    showZoom: boolean;
    zoomMode: ZoomMode;
    aspectRatio: AspectRatio;
    promoBanner: PromoBannerSettings;
}

const DEFAULT_PROMO_BANNER: PromoBannerSettings = {
    enabled: false,
    text: '6% S-COIN CASHBACK',
    imageUrl: '',
    position: 'bottom-left',
    bgColor: '#e11d48',
    textColor: '#ffffff',
};

const DEFAULT_SETTINGS: GallerySettings = {
    thumbnailPosition: 'left',
    showZoom: true,
    zoomMode: 'hover',
    aspectRatio: 'square',
    promoBanner: DEFAULT_PROMO_BANNER,
};

function readSettings(raw: Record<string, unknown>): GallerySettings {
    const promo = (raw.promoBanner as Partial<PromoBannerSettings> | undefined) ?? {};
    return {
        thumbnailPosition: (raw.thumbnailPosition as ThumbnailPosition) ?? DEFAULT_SETTINGS.thumbnailPosition,
        showZoom: typeof raw.showZoom === 'boolean' ? raw.showZoom : DEFAULT_SETTINGS.showZoom,
        zoomMode: (raw.zoomMode as ZoomMode) ?? DEFAULT_SETTINGS.zoomMode,
        aspectRatio: (raw.aspectRatio as AspectRatio) ?? DEFAULT_SETTINGS.aspectRatio,
        promoBanner: { ...DEFAULT_PROMO_BANNER, ...promo },
    };
}

const ASPECT_CLASS: Record<AspectRatio, string> = {
    square: 'aspect-square',
    '4/3': 'aspect-[4/3]',
    auto: '',
};

// ─── Lightbox (click-to-zoom mode) ───────────────────────────────────────────

function Lightbox({ url, alt, onClose }: { url: string; alt: string; onClose: () => void }) {
    const closeButtonRef = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        closeButtonRef.current?.focus();

        function handleKeyDown(e: KeyboardEvent) {
            if (e.key === 'Escape') {
                onClose();
            } else if (e.key === 'Tab') {
                // Only one focusable element in this dialog — keep focus trapped on it.
                e.preventDefault();
                closeButtonRef.current?.focus();
            }
        }

        document.addEventListener('keydown', handleKeyDown);
        return () => document.removeEventListener('keydown', handleKeyDown);
    }, [onClose]);

    return (
        <div
            role="dialog"
            aria-modal="true"
            aria-label="Product image"
            className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-6"
            onClick={onClose}
        >
            <button
                ref={closeButtonRef}
                type="button"
                onClick={onClose}
                aria-label="Close"
                className="absolute right-4 top-4 flex h-10 w-10 items-center justify-center rounded-full bg-white/10 text-2xl leading-none text-white hover:bg-white/20 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white"
            >
                ×
            </button>
            <img
                src={url}
                alt={alt}
                className="max-h-full max-w-full object-contain"
                onClick={(e) => e.stopPropagation()}
            />
        </div>
    );
}

// ─── Promo banner overlay ────────────────────────────────────────────────────

function PromoBanner({ settings }: { settings: PromoBannerSettings }) {
    if (!settings.enabled) return null;

    const isBottom = settings.position === 'bottom-left' || settings.position === 'bottom-right';

    if (isBottom) {
        return (
            <div
                className={`absolute inset-x-0 bottom-0 z-10 px-3 py-2 text-center text-sm font-extrabold uppercase tracking-wide ${
                    settings.position === 'bottom-right' ? 'text-right' : 'text-left'
                }`}
                style={{ backgroundColor: settings.bgColor, color: settings.textColor }}
            >
                {settings.imageUrl ? (
                    <img src={settings.imageUrl} alt={settings.text} className="mx-auto h-6 object-contain" />
                ) : (
                    settings.text
                )}
            </div>
        );
    }

    const cornerClass = settings.position === 'top-right' ? 'right-2 top-2' : 'left-2 top-2';
    return (
        <div
            className={`absolute z-10 rounded px-2 py-1 text-xs font-bold uppercase tracking-wide ${cornerClass}`}
            style={{ backgroundColor: settings.bgColor, color: settings.textColor }}
        >
            {settings.imageUrl ? (
                <img src={settings.imageUrl} alt={settings.text} className="h-4 object-contain" />
            ) : (
                settings.text
            )}
        </div>
    );
}

// ─── Main image with hover/click zoom ────────────────────────────────────────

interface MainImageProps {
    url: string;
    alt: string;
    aspectRatio: AspectRatio;
    showZoom: boolean;
    zoomMode: ZoomMode;
    discountPct: number | null;
    promoBanner: PromoBannerSettings;
}

function MainImage({ url, alt, aspectRatio, showZoom, zoomMode, discountPct, promoBanner }: MainImageProps) {
    const [transformOrigin, setTransformOrigin] = useState<string | null>(null);
    const [lightboxOpen, setLightboxOpen] = useState(false);

    function handleMouseMove(e: React.MouseEvent<HTMLDivElement>) {
        if (!showZoom || zoomMode !== 'hover') return;
        const rect = e.currentTarget.getBoundingClientRect();
        const x = ((e.clientX - rect.left) / rect.width) * 100;
        const y = ((e.clientY - rect.top) / rect.height) * 100;
        setTransformOrigin(`${x}% ${y}%`);
    }

    function handleMouseLeave() {
        setTransformOrigin(null);
    }

    function handleClick(e: React.MouseEvent) {
        if (showZoom && zoomMode === 'click') {
            e.preventDefault();
            setLightboxOpen(true);
        }
    }

    return (
        <div
            className={`relative flex-1 overflow-hidden rounded-lg border border-gray-100 bg-gray-50 ${ASPECT_CLASS[aspectRatio]}`}
            onMouseMove={handleMouseMove}
            onMouseLeave={handleMouseLeave}
        >
            {discountPct !== null && discountPct > 0 && (
                <span className="absolute left-2 top-2 z-10 rounded bg-rose-500 px-2 py-1 text-xs font-bold text-white">
                    -{discountPct}%
                </span>
            )}

            <img
                src={url}
                alt={alt}
                onClick={handleClick}
                className={`h-full w-full object-contain transition-transform duration-200 ${
                    zoomMode === 'click' && showZoom ? 'cursor-zoom-in' : ''
                }`}
                style={
                    transformOrigin
                        ? { transformOrigin, transform: 'scale(2)' }
                        : undefined
                }
            />

            <PromoBanner settings={promoBanner} />

            {lightboxOpen && (
                <Lightbox url={url} alt={alt} onClose={() => setLightboxOpen(false)} />
            )}
        </div>
    );
}

// ─── Thumbnail strip ─────────────────────────────────────────────────────────

interface ThumbnailStripProps {
    images: StorefrontProductImage[];
    activeIndex: number | null;
    onSelect: (index: number) => void;
    thumbnailPosition: ThumbnailPosition;
}

function ThumbnailStrip({ images, activeIndex, onSelect, thumbnailPosition }: ThumbnailStripProps) {
    return (
        <div
            className={`flex flex-row gap-2 overflow-x-auto ${
                thumbnailPosition === 'left' ? 'md:w-20 md:flex-shrink-0 md:flex-col md:overflow-visible' : ''
            }`}
        >
            {images.map((img, i) => (
                <button
                    key={img.id}
                    type="button"
                    onClick={(e) => { e.preventDefault(); onSelect(i); }}
                    className={`h-16 w-16 flex-shrink-0 overflow-hidden rounded border-2 transition-colors ${
                        i === activeIndex ? 'border-blue-600' : 'border-gray-200 hover:border-blue-300'
                    }`}
                >
                    <img
                        src={img.url}
                        alt={img.alt ?? `Image ${i + 1}`}
                        className="h-full w-full object-cover"
                    />
                </button>
            ))}
        </div>
    );
}

// ─── Gallery view ────────────────────────────────────────────────────────────

interface GalleryViewProps {
    images: StorefrontProductImage[];
    settings: GallerySettings;
    discountPct: number | null;
}

function GalleryView({ images, settings, discountPct }: GalleryViewProps) {
    const { activeImageUrl } = useProductConfigurator();
    const [manualIndex, setManualIndex] = useState<number | null>(null);

    // A newly matched variation's image takes priority over any prior manual
    // thumbnail pick; the shopper can still click through thumbnails afterward.
    useEffect(() => {
        setManualIndex(null);
    }, [activeImageUrl]);

    const featuredIndex = images.findIndex((img) => img.is_featured);
    const baseIndex = manualIndex ?? (featuredIndex >= 0 ? featuredIndex : 0);
    const showingVariationOverride = manualIndex === null && activeImageUrl !== null;

    const active = showingVariationOverride
        ? { url: activeImageUrl, alt: 'Selected variation' }
        : (images[baseIndex] ?? images[0]);

    if (!active) return null;

    const containerClass = settings.thumbnailPosition === 'left'
        ? 'flex flex-col-reverse gap-3 md:flex-row'
        : 'flex flex-col gap-3';

    const thumbnails = images.length > 0 ? (
        <ThumbnailStrip
            images={images}
            activeIndex={showingVariationOverride ? null : baseIndex}
            onSelect={setManualIndex}
            thumbnailPosition={settings.thumbnailPosition}
        />
    ) : null;

    const mainImage = (
        <MainImage
            url={active.url}
            alt={active.alt ?? 'Product image'}
            aspectRatio={settings.aspectRatio}
            showZoom={settings.showZoom}
            zoomMode={settings.zoomMode}
            discountPct={discountPct}
            promoBanner={settings.promoBanner}
        />
    );

    return (
        <div className={containerClass}>
            {settings.thumbnailPosition === 'left' ? (
                <>
                    {thumbnails}
                    {mainImage}
                </>
            ) : (
                <>
                    {mainImage}
                    {thumbnails}
                </>
            )}
        </div>
    );
}

// ─── Placeholder (editor / no context) ───────────────────────────────────────

function PlaceholderGallery({ thumbnailPosition }: { thumbnailPosition: ThumbnailPosition }) {
    const thumbs = (
        <div className={`flex flex-row gap-2 ${thumbnailPosition === 'left' ? 'md:flex-col' : ''}`}>
            {[0, 1, 2].map((i) => (
                <div key={i} className={`h-16 w-16 rounded border-2 bg-gray-100 ${i === 0 ? 'border-blue-300' : 'border-gray-200'}`} />
            ))}
        </div>
    );
    const main = (
        <div className="flex min-h-64 flex-1 items-center justify-center overflow-hidden rounded-lg border border-gray-100 bg-gray-50">
            <span className="text-5xl text-gray-200">🖼</span>
        </div>
    );

    return (
        <div className={thumbnailPosition === 'left' ? 'flex flex-col-reverse gap-3 md:flex-row' : 'flex flex-col gap-3'}>
            {thumbnailPosition === 'left' ? <>{thumbs}{main}</> : <>{main}{thumbs}</>}
        </div>
    );
}

// ─── Widget wrappers ─────────────────────────────────────────────────────────

function Preview({ component }: WidgetPreviewProps) {
    const { currentProduct } = useStorefront();
    const { effectiveMinor, regularMinor } = useProductConfigurator();
    const settings = readSettings(component.settings);
    const images = currentProduct?.images ?? [];

    const discountPct = regularMinor !== null && effectiveMinor < regularMinor
        ? Math.round(((regularMinor - effectiveMinor) / regularMinor) * 100)
        : null;

    return images.length > 0 ? (
        <GalleryView images={images} settings={settings} discountPct={discountPct} />
    ) : (
        <PlaceholderGallery thumbnailPosition={settings.thumbnailPosition} />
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

function SettingsPanel({ component, onChange }: WidgetSettingsPanelProps) {
    const s = readSettings(component.settings);

    function update(patch: Partial<GallerySettings>) {
        onChange({ ...component.settings, ...s, ...patch });
    }

    function updateBanner(patch: Partial<PromoBannerSettings>) {
        update({ promoBanner: { ...s.promoBanner, ...patch } });
    }

    return (
        <div className="space-y-4 p-3">
            <div>
                <label className="block text-xs font-medium text-gray-600">Thumbnail position</label>
                <select
                    value={s.thumbnailPosition}
                    onChange={(e) => update({ thumbnailPosition: e.target.value as ThumbnailPosition })}
                    className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
                >
                    <option value="left">Left (desktop)</option>
                    <option value="bottom">Bottom</option>
                </select>
            </div>

            <div>
                <label className="block text-xs font-medium text-gray-600">Image aspect ratio</label>
                <select
                    value={s.aspectRatio}
                    onChange={(e) => update({ aspectRatio: e.target.value as AspectRatio })}
                    className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
                >
                    <option value="square">Square</option>
                    <option value="4/3">4:3</option>
                    <option value="auto">Auto</option>
                </select>
            </div>

            <label className="flex items-center gap-2 text-sm text-gray-700">
                <input
                    type="checkbox"
                    checked={s.showZoom}
                    onChange={(e) => update({ showZoom: e.target.checked })}
                />
                Enable image zoom
            </label>

            {s.showZoom && (
                <div>
                    <label className="block text-xs font-medium text-gray-600">Zoom mode</label>
                    <select
                        value={s.zoomMode}
                        onChange={(e) => update({ zoomMode: e.target.value as ZoomMode })}
                        className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
                    >
                        <option value="hover">Hover to zoom</option>
                        <option value="click">Click to open lightbox</option>
                    </select>
                </div>
            )}

            <fieldset className="space-y-2 border-t border-gray-100 pt-3">
                <legend className="mb-1 text-xs font-semibold text-gray-700">Promotional banner</legend>
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input
                        type="checkbox"
                        checked={s.promoBanner.enabled}
                        onChange={(e) => updateBanner({ enabled: e.target.checked })}
                    />
                    Show banner over the image
                </label>
                {s.promoBanner.enabled && (
                    <>
                        <input
                            type="text"
                            value={s.promoBanner.text}
                            onChange={(e) => updateBanner({ text: e.target.value })}
                            placeholder="e.g. 6% S-COIN CASHBACK"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <input
                            type="text"
                            value={s.promoBanner.imageUrl}
                            onChange={(e) => updateBanner({ imageUrl: e.target.value })}
                            placeholder="Banner image URL (optional, overrides text)"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <select
                            value={s.promoBanner.position}
                            onChange={(e) => updateBanner({ position: e.target.value as BannerPosition })}
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        >
                            <option value="top-left">Top left</option>
                            <option value="top-right">Top right</option>
                            <option value="bottom-left">Bottom (full width)</option>
                            <option value="bottom-right">Bottom (full width, right-aligned)</option>
                        </select>
                        <div className="grid grid-cols-2 gap-2">
                            <label className="text-xs text-gray-600">
                                Background
                                <input
                                    type="color"
                                    value={s.promoBanner.bgColor}
                                    onChange={(e) => updateBanner({ bgColor: e.target.value })}
                                    className="mt-1 h-8 w-full rounded border border-gray-300"
                                />
                            </label>
                            <label className="text-xs text-gray-600">
                                Text color
                                <input
                                    type="color"
                                    value={s.promoBanner.textColor}
                                    onChange={(e) => updateBanner({ textColor: e.target.value })}
                                    className="mt-1 h-8 w-full rounded border border-gray-300"
                                />
                            </label>
                        </div>
                    </>
                )}
            </fieldset>
        </div>
    );
}

const def: WidgetDefinition = {
    type: 'product-gallery',
    version: 2,
    category: 'commerce',
    label: 'Product Gallery',
    icon: '🖼',
    hasChildren: false,
    defaultSettings: { ...DEFAULT_SETTINGS },
    defaultStyles: { desktop: {} },
    EditorComponent: Editor,
    PreviewComponent: Preview,
    SettingsPanel,
};

registerWidget(def);
export default def;

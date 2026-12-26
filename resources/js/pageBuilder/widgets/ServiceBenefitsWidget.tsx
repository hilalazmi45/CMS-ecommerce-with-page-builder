import { registerWidget } from '../registry';
import type {
    WidgetDefinition,
    WidgetEditorProps,
    WidgetPreviewProps,
    WidgetSettingsPanelProps,
} from '../types';
import { responsiveGrid } from '../render/gridStyle';

// ─── Settings shape ──────────────────────────────────────────────────────────

interface BenefitCard {
    /** Emoji/text glyph, or an image URL (detected by a leading http(s):// or /). */
    icon: string;
    title: string;
    subtitle: string;
    linkUrl?: string;
}

interface ServiceBenefitsSettings {
    columns: number;
    cards: BenefitCard[];
}

const DEFAULT_CARDS: BenefitCard[] = [
    { icon: '%', title: '0% Interest', subtitle: 'Up to 36 Months · Easy Payment Plan' },
    { icon: '🛡️', title: 'Free EXTRA 1 Year Warranty', subtitle: 'T&C Apply.' },
    { icon: '🚚', title: 'Nationwide Delivery & Pick in Store', subtitle: 'Seamless Experience' },
    { icon: '💳', title: 'Easy Payment Plan with AEON Credit Card', subtitle: 'T&C Apply.' },
];

const DEFAULT_SETTINGS: ServiceBenefitsSettings = {
    columns: 4,
    cards: DEFAULT_CARDS,
};

function readSettings(raw: Record<string, unknown>): ServiceBenefitsSettings {
    return {
        columns: typeof raw.columns === 'number' ? raw.columns : DEFAULT_SETTINGS.columns,
        cards: Array.isArray(raw.cards) ? (raw.cards as BenefitCard[]) : DEFAULT_SETTINGS.cards,
    };
}

function isImageUrl(icon: string): boolean {
    return /^https?:\/\//i.test(icon) || icon.startsWith('/');
}

// ─── Card ────────────────────────────────────────────────────────────────────

function BenefitCardView({ card }: { card: BenefitCard }) {
    const content = (
        <div className="flex h-full items-start gap-3 rounded-lg border border-gray-100 bg-white p-4 transition-shadow hover:shadow-md">
            <div className="flex h-10 w-10 flex-shrink-0 items-center justify-center rounded-full bg-red-50 text-xl text-red-600">
                {card.icon && isImageUrl(card.icon) ? (
                    <img src={card.icon} alt="" className="h-6 w-6 object-contain" />
                ) : (
                    <span aria-hidden="true">{card.icon}</span>
                )}
            </div>
            <div>
                <p className="text-sm font-bold text-gray-900">{card.title}</p>
                {card.subtitle && <p className="mt-0.5 text-xs text-gray-500">{card.subtitle}</p>}
            </div>
        </div>
    );

    return card.linkUrl ? (
        <a href={card.linkUrl} className="block">
            {content}
        </a>
    ) : (
        content
    );
}

// ─── Widget wrappers ─────────────────────────────────────────────────────────

function Preview({ component }: WidgetPreviewProps) {
    const settings = readSettings(component.settings);
    const { className, css } = responsiveGrid(component.id, settings.columns, '12px', {
        tabletMax: Math.min(settings.columns, 3),
        mobileMax: 2,
    });

    if (settings.cards.length === 0) {
        return <p className="text-sm text-gray-400">Add benefit cards in the settings panel →</p>;
    }

    return (
        <>
            <style>{css}</style>
            <div className={className}>
                {settings.cards.map((card, i) => (
                    <BenefitCardView key={i} card={card} />
                ))}
            </div>
        </>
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

    function update(patch: Partial<ServiceBenefitsSettings>) {
        onChange({ ...component.settings, ...s, ...patch });
    }

    function updateCard(index: number, patch: Partial<BenefitCard>) {
        update({ cards: s.cards.map((c, i) => (i === index ? { ...c, ...patch } : c)) });
    }

    function addCard() {
        update({ cards: [...s.cards, { icon: '✦', title: 'New benefit', subtitle: '' }] });
    }

    function removeCard(index: number) {
        update({ cards: s.cards.filter((_, i) => i !== index) });
    }

    return (
        <div className="space-y-4 p-3">
            <div>
                <label className="block text-xs font-medium text-gray-600">Columns</label>
                <select
                    value={s.columns}
                    onChange={(e) => update({ columns: parseInt(e.target.value) || 4 })}
                    className="mt-1 w-full rounded border border-gray-300 px-2 py-1 text-sm"
                >
                    <option value={2}>2</option>
                    <option value={3}>3</option>
                    <option value={4}>4</option>
                </select>
            </div>

            <div className="space-y-3 border-t border-gray-100 pt-3">
                <label className="block text-xs font-semibold text-gray-700">Cards</label>
                {s.cards.map((card, i) => (
                    <div key={i} className="space-y-1 rounded border border-gray-200 p-2">
                        <div className="flex items-center gap-1">
                            <input
                                type="text"
                                value={card.icon}
                                onChange={(e) => updateCard(i, { icon: e.target.value })}
                                placeholder="Icon (emoji or image URL)"
                                className="w-20 rounded border border-gray-300 px-2 py-1 text-sm"
                            />
                            <input
                                type="text"
                                value={card.title}
                                onChange={(e) => updateCard(i, { title: e.target.value })}
                                placeholder="Title"
                                className="flex-1 rounded border border-gray-300 px-2 py-1 text-sm"
                            />
                            <button type="button" onClick={() => removeCard(i)} className="px-2 text-sm text-red-500">
                                ×
                            </button>
                        </div>
                        <input
                            type="text"
                            value={card.subtitle}
                            onChange={(e) => updateCard(i, { subtitle: e.target.value })}
                            placeholder="Subtitle"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                        <input
                            type="text"
                            value={card.linkUrl ?? ''}
                            onChange={(e) => updateCard(i, { linkUrl: e.target.value })}
                            placeholder="Link URL (optional)"
                            className="w-full rounded border border-gray-300 px-2 py-1 text-sm"
                        />
                    </div>
                ))}
                <button type="button" onClick={addCard} className="text-sm text-blue-600 hover:underline">
                    + Add card
                </button>
            </div>
        </div>
    );
}

// ─── Widget definition ───────────────────────────────────────────────────────

const def: WidgetDefinition = {
    type: 'service-benefits',
    version: 1,
    category: 'commerce',
    label: 'Service Benefits',
    icon: '🛡',
    hasChildren: false,
    defaultSettings: { ...DEFAULT_SETTINGS },
    defaultStyles: { desktop: {} },
    EditorComponent: Editor,
    PreviewComponent: Preview,
    SettingsPanel,
};

registerWidget(def);
export default def;

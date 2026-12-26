import AdminLayout from '@/Layouts/AdminLayout';
import { useForm } from '@inertiajs/react';
import { Save, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { usePermissions } from '@/hooks/usePermissions';
import { errorsFor } from '@/utils/formErrors';

type MethodType = 'flat_rate' | 'free_shipping' | 'local_pickup';

interface ShippingMethod {
    id: number;
    method_type: MethodType;
    title: string;
    cost: number;
    conditions: { min_order_amount?: number | null } | null;
    is_active: boolean;
    sort_order: number;
}

interface ShippingZone {
    id: number;
    name: string;
    regions: string[];
    sort_order: number;
    methods: ShippingMethod[];
}

interface Props {
    zone?: ShippingZone;
}

export default function ShippingZoneForm({ zone }: Props) {
    const isEdit = !!zone;

    const { data, setData, post, patch, processing, errors, transform } = useForm({
        name: zone?.name ?? '',
        regions: zone?.regions?.join(', ') ?? '',
        sort_order: zone?.sort_order ?? 0,
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        transform((current) => ({
            ...current,
            regions: current.regions.split(',').map((r) => r.trim()).filter(Boolean),
        }));
        if (isEdit) patch(route('admin.shipping-zones.update', zone.id));
        else post(route('admin.shipping-zones.store'));
    }

    return (
        <AdminLayout title={isEdit ? 'Edit Shipping Zone' : 'New Shipping Zone'}>
            <div className="mx-auto max-w-2xl space-y-6">
                <form onSubmit={submit} className="rounded-lg border border-gray-200 bg-white p-6 space-y-4">
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Zone Name *</label>
                        <input
                            type="text"
                            value={data.name}
                            onChange={(e) => setData('name', e.target.value)}
                            className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none"
                            placeholder="Malaysia"
                        />
                        {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Regions * (comma-separated: MY, SG, US:CA)</label>
                        <input
                            type="text"
                            value={data.regions}
                            onChange={(e) => setData('regions', e.target.value)}
                            className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none"
                            placeholder="MY, SG"
                        />
                        {errorsFor(errors, 'regions').map((message, i) => (
                            <p key={i} className="mt-1 text-xs text-red-600">{message}</p>
                        ))}
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Sort Order</label>
                        <input
                            type="number"
                            value={data.sort_order}
                            onChange={(e) => setData('sort_order', Number(e.target.value))}
                            className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:outline-none"
                        />
                    </div>
                    <div className="flex justify-end">
                        <button type="submit" disabled={processing} className="flex items-center gap-2 rounded-lg bg-blue-600 px-5 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50">
                            <Save size={16} />
                            {processing ? 'Saving...' : 'Save Zone'}
                        </button>
                    </div>
                </form>

                {isEdit && <MethodsSection zone={zone} />}
            </div>
        </AdminLayout>
    );
}

function MethodsSection({ zone }: { zone: ShippingZone }) {
    const { can } = usePermissions();
    const [adding, setAdding] = useState(false);

    return (
        <div className="rounded-lg border border-gray-200 bg-white p-6 space-y-4">
            <div className="flex items-center justify-between">
                <h3 className="text-sm font-semibold text-gray-900">Shipping Methods</h3>
                {can('shipping.update') && !adding && (
                    <button onClick={() => setAdding(true)} className="flex items-center gap-1 text-sm font-medium text-blue-600 hover:text-blue-700">
                        <Plus size={14} /> Add Method
                    </button>
                )}
            </div>

            <div className="space-y-3">
                {zone.methods.map((method) => (
                    <MethodRow key={method.id} zoneId={zone.id} method={method} />
                ))}
                {zone.methods.length === 0 && !adding && (
                    <p className="text-sm text-gray-500">No methods yet for this zone.</p>
                )}
                {adding && <MethodRow zoneId={zone.id} onCancel={() => setAdding(false)} />}
            </div>
        </div>
    );
}

function MethodRow({ zoneId, method, onCancel }: { zoneId: number; method?: ShippingMethod; onCancel?: () => void }) {
    const { can } = usePermissions();
    const isNew = !method;

    const { data, setData, post, patch, delete: destroy, processing, errors, transform } = useForm({
        method_type: method?.method_type ?? 'flat_rate',
        title: method?.title ?? '',
        cost: method?.cost ?? 0,
        min_order_amount: method?.conditions?.min_order_amount ?? '',
        is_active: method?.is_active ?? true,
        sort_order: method?.sort_order ?? 0,
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        transform((current) => ({
            method_type: current.method_type,
            title: current.title,
            cost: current.cost,
            conditions: current.min_order_amount === '' ? null : { min_order_amount: Number(current.min_order_amount) },
            is_active: current.is_active,
            sort_order: current.sort_order,
        }));
        if (isNew) {
            post(route('admin.shipping-zones.methods.store', zoneId), { onSuccess: () => onCancel?.() });
        } else {
            patch(route('admin.shipping-zones.methods.update', { zone: zoneId, method: method.id }));
        }
    }

    function remove() {
        if (!method) return;
        if (confirm('Remove this shipping method?')) {
            destroy(route('admin.shipping-zones.methods.destroy', { zone: zoneId, method: method.id }));
        }
    }

    return (
        <form onSubmit={submit} className="rounded-lg border border-gray-100 bg-gray-50 p-4">
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                <div>
                    <label className="block text-xs font-medium text-gray-600">Type</label>
                    <select
                        value={data.method_type}
                        onChange={(e) => setData('method_type', e.target.value as MethodType)}
                        className="mt-1 w-full rounded-lg border border-gray-300 px-2 py-1.5 text-sm focus:outline-none"
                    >
                        <option value="flat_rate">Flat Rate</option>
                        <option value="free_shipping">Free Shipping</option>
                        <option value="local_pickup">Local Pickup</option>
                    </select>
                </div>
                <div>
                    <label className="block text-xs font-medium text-gray-600">Title</label>
                    <input type="text" value={data.title} onChange={(e) => setData('title', e.target.value)} className="mt-1 w-full rounded-lg border border-gray-300 px-2 py-1.5 text-sm focus:outline-none" placeholder="Standard Shipping" />
                    {errors.title && <p className="mt-1 text-xs text-red-600">{errors.title}</p>}
                </div>
                <div>
                    <label className="block text-xs font-medium text-gray-600">Cost (cents)</label>
                    <input type="number" value={data.cost} onChange={(e) => setData('cost', Number(e.target.value))} className="mt-1 w-full rounded-lg border border-gray-300 px-2 py-1.5 text-sm focus:outline-none" />
                </div>
                <div>
                    <label className="block text-xs font-medium text-gray-600">Min Order (cents)</label>
                    <input type="number" value={data.min_order_amount} onChange={(e) => setData('min_order_amount', e.target.value)} className="mt-1 w-full rounded-lg border border-gray-300 px-2 py-1.5 text-sm focus:outline-none" placeholder="None" />
                </div>
            </div>

            <div className="mt-3 flex items-center justify-between">
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input type="checkbox" checked={data.is_active} onChange={(e) => setData('is_active', e.target.checked)} /> Active
                </label>

                <div className="flex items-center gap-3">
                    {onCancel && (
                        <button type="button" onClick={onCancel} className="text-sm text-gray-500 hover:text-gray-700">Cancel</button>
                    )}
                    {!isNew && can('shipping.delete') && (
                        <button type="button" onClick={remove} className="text-gray-400 hover:text-red-600">
                            <Trash2 size={16} />
                        </button>
                    )}
                    {can('shipping.update') && (
                        <button type="submit" disabled={processing} className="rounded-lg bg-blue-600 px-3 py-1.5 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50">
                            {processing ? 'Saving...' : isNew ? 'Add' : 'Save'}
                        </button>
                    )}
                </div>
            </div>
        </form>
    );
}

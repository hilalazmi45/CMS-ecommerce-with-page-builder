import AdminLayout from '@/Layouts/AdminLayout';
import { useForm } from '@inertiajs/react';
import { Save } from 'lucide-react';

interface PickupLocation {
    id: number;
    name: string;
    address_line_1: string;
    address_line_2: string | null;
    city: string;
    state: string | null;
    postcode: string | null;
    country: string;
    phone: string | null;
    note: string | null;
    is_active: boolean;
}

interface Props { location?: PickupLocation; }

export default function PickupLocationForm({ location }: Props) {
    const isEdit = !!location;

    const { data, setData, post, patch, processing, errors } = useForm({
        name: location?.name ?? '',
        address_line_1: location?.address_line_1 ?? '',
        address_line_2: location?.address_line_2 ?? '',
        city: location?.city ?? '',
        state: location?.state ?? '',
        postcode: location?.postcode ?? '',
        country: location?.country ?? '',
        phone: location?.phone ?? '',
        note: location?.note ?? '',
        is_active: location?.is_active ?? true,
    });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        if (isEdit) patch(route('admin.pickup-locations.update', location.id));
        else post(route('admin.pickup-locations.store'));
    }

    return (
        <AdminLayout title={isEdit ? 'Edit Pickup Location' : 'New Pickup Location'}>
            <form onSubmit={submit} className="mx-auto max-w-xl space-y-6">
                <div className="rounded-lg border border-gray-200 bg-white p-6 space-y-4">
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Location Name *</label>
                        <input
                            type="text"
                            value={data.name}
                            onChange={(e) => setData('name', e.target.value)}
                            className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:border-blue-500 focus:outline-none"
                            placeholder="KL Branch"
                        />
                        {errors.name && <p className="mt-1 text-xs text-red-600">{errors.name}</p>}
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Address Line 1 *</label>
                        <input
                            type="text"
                            value={data.address_line_1}
                            onChange={(e) => setData('address_line_1', e.target.value)}
                            className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:outline-none"
                        />
                        {errors.address_line_1 && <p className="mt-1 text-xs text-red-600">{errors.address_line_1}</p>}
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Address Line 2</label>
                        <input
                            type="text"
                            value={data.address_line_2}
                            onChange={(e) => setData('address_line_2', e.target.value)}
                            className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:outline-none"
                        />
                    </div>
                    <div className="grid grid-cols-2 gap-4">
                        <div>
                            <label className="block text-sm font-medium text-gray-700">City *</label>
                            <input type="text" value={data.city} onChange={(e) => setData('city', e.target.value)} className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:outline-none" />
                            {errors.city && <p className="mt-1 text-xs text-red-600">{errors.city}</p>}
                        </div>
                        <div>
                            <label className="block text-sm font-medium text-gray-700">State</label>
                            <input type="text" value={data.state} onChange={(e) => setData('state', e.target.value)} className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:outline-none" />
                        </div>
                    </div>
                    <div className="grid grid-cols-2 gap-4">
                        <div>
                            <label className="block text-sm font-medium text-gray-700">Postcode</label>
                            <input type="text" value={data.postcode} onChange={(e) => setData('postcode', e.target.value)} className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:outline-none" />
                        </div>
                        <div>
                            <label className="block text-sm font-medium text-gray-700">Country * (2-letter code)</label>
                            <input
                                type="text"
                                maxLength={2}
                                value={data.country}
                                onChange={(e) => setData('country', e.target.value.toUpperCase())}
                                className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm uppercase focus:outline-none"
                                placeholder="MY"
                            />
                            {errors.country && <p className="mt-1 text-xs text-red-600">{errors.country}</p>}
                        </div>
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Phone</label>
                        <input type="text" value={data.phone} onChange={(e) => setData('phone', e.target.value)} className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:outline-none" />
                    </div>
                    <div>
                        <label className="block text-sm font-medium text-gray-700">Note</label>
                        <textarea value={data.note} onChange={(e) => setData('note', e.target.value)} rows={3} className="mt-1 w-full rounded-lg border border-gray-300 px-3 py-2 text-sm focus:outline-none" />
                    </div>
                    <div>
                        <label className="flex items-center gap-2 text-sm"><input type="checkbox" checked={data.is_active} onChange={(e) => setData('is_active', e.target.checked)} /> Active</label>
                    </div>
                </div>

                <div className="flex justify-end">
                    <button type="submit" disabled={processing} className="flex items-center gap-2 rounded-lg bg-blue-600 px-5 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:opacity-50">
                        <Save size={16} />
                        {processing ? 'Saving...' : 'Save Location'}
                    </button>
                </div>
            </form>
        </AdminLayout>
    );
}

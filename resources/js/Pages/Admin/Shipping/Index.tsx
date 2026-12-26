import AdminLayout from '@/Layouts/AdminLayout';
import { Link, router } from '@inertiajs/react';
import { usePermissions } from '@/hooks/usePermissions';
import { Plus, Edit, Trash2 } from 'lucide-react';

interface ShippingMethod {
    id: number;
    method_type: 'flat_rate' | 'free_shipping' | 'local_pickup';
    title: string;
    cost: number;
    is_active: boolean;
}

interface ShippingZone {
    id: number;
    name: string;
    regions: string[];
    sort_order: number;
    methods: ShippingMethod[];
}

interface Props {
    zones: ShippingZone[];
}

const METHOD_TYPE_LABELS: Record<ShippingMethod['method_type'], string> = {
    flat_rate: 'Flat Rate',
    free_shipping: 'Free Shipping',
    local_pickup: 'Local Pickup',
};

export default function ShippingZonesIndex({ zones }: Props) {
    const { can } = usePermissions();

    function deleteZone(id: number) {
        if (confirm('Delete this shipping zone and all its methods?')) {
            router.delete(route('admin.shipping-zones.destroy', id));
        }
    }

    return (
        <AdminLayout title="Shipping Zones">
            <div className="space-y-4">
                <div className="flex justify-end">
                    {can('shipping.create') && (
                        <Link
                            href={route('admin.shipping-zones.create')}
                            className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
                        >
                            <Plus size={16} />
                            New Zone
                        </Link>
                    )}
                </div>

                <div className="overflow-hidden rounded-lg border border-gray-200 bg-white">
                    <table className="w-full text-sm">
                        <thead className="bg-gray-50 text-xs uppercase text-gray-500">
                            <tr>
                                <th className="px-4 py-3 text-left">Zone</th>
                                <th className="px-4 py-3 text-left">Regions</th>
                                <th className="px-4 py-3 text-left">Methods</th>
                                <th className="px-4 py-3"></th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {zones.map((zone) => (
                                <tr key={zone.id} className="hover:bg-gray-50">
                                    <td className="px-4 py-3 font-medium text-gray-900">{zone.name}</td>
                                    <td className="px-4 py-3 text-gray-600">{zone.regions.join(', ')}</td>
                                    <td className="px-4 py-3 text-gray-600">
                                        {zone.methods.length === 0
                                            ? '—'
                                            : zone.methods.map((m) => METHOD_TYPE_LABELS[m.method_type]).join(', ')}
                                    </td>
                                    <td className="px-4 py-3">
                                        <div className="flex items-center gap-2">
                                            {can('shipping.update') && (
                                                <Link href={route('admin.shipping-zones.edit', zone.id)} className="text-gray-400 hover:text-blue-600">
                                                    <Edit size={16} />
                                                </Link>
                                            )}
                                            {can('shipping.delete') && (
                                                <button onClick={() => deleteZone(zone.id)} className="text-gray-400 hover:text-red-600">
                                                    <Trash2 size={16} />
                                                </button>
                                            )}
                                        </div>
                                    </td>
                                </tr>
                            ))}
                            {zones.length === 0 && (
                                <tr><td colSpan={4} className="px-4 py-8 text-center text-gray-500">No shipping zones yet.</td></tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
        </AdminLayout>
    );
}

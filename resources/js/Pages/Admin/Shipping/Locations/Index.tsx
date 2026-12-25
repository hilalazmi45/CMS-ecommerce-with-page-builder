import AdminLayout from '@/Layouts/AdminLayout';
import { Link, router } from '@inertiajs/react';
import { usePermissions } from '@/hooks/usePermissions';
import { Plus, Edit, Trash2 } from 'lucide-react';

interface PickupLocation {
    id: number;
    name: string;
    address_line_1: string;
    city: string;
    country: string;
    phone: string | null;
    is_active: boolean;
}

interface Props {
    locations: PickupLocation[];
}

export default function PickupLocationsIndex({ locations }: Props) {
    const { can } = usePermissions();

    function deleteLocation(id: number) {
        if (confirm('Delete this pickup location?')) {
            router.delete(route('admin.pickup-locations.destroy', id));
        }
    }

    return (
        <AdminLayout title="Pickup Locations">
            <div className="space-y-4">
                <div className="flex justify-end">
                    {can('shipping.create') && (
                        <Link
                            href={route('admin.pickup-locations.create')}
                            className="flex items-center gap-2 rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
                        >
                            <Plus size={16} />
                            New Location
                        </Link>
                    )}
                </div>

                <div className="overflow-hidden rounded-lg border border-gray-200 bg-white">
                    <table className="w-full text-sm">
                        <thead className="bg-gray-50 text-xs uppercase text-gray-500">
                            <tr>
                                <th className="px-4 py-3 text-left">Name</th>
                                <th className="px-4 py-3 text-left">City</th>
                                <th className="px-4 py-3 text-left">Phone</th>
                                <th className="px-4 py-3 text-left">Status</th>
                                <th className="px-4 py-3"></th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {locations.map((location) => (
                                <tr key={location.id} className="hover:bg-gray-50">
                                    <td className="px-4 py-3 font-medium text-gray-900">{location.name}</td>
                                    <td className="px-4 py-3 text-gray-600">{location.city}, {location.country}</td>
                                    <td className="px-4 py-3 text-gray-600">{location.phone ?? '—'}</td>
                                    <td className="px-4 py-3">
                                        <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${location.is_active ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-600'}`}>
                                            {location.is_active ? 'Active' : 'Inactive'}
                                        </span>
                                    </td>
                                    <td className="px-4 py-3">
                                        <div className="flex items-center gap-2">
                                            {can('shipping.update') && (
                                                <Link href={route('admin.pickup-locations.edit', location.id)} className="text-gray-400 hover:text-blue-600">
                                                    <Edit size={16} />
                                                </Link>
                                            )}
                                            {can('shipping.delete') && (
                                                <button onClick={() => deleteLocation(location.id)} className="text-gray-400 hover:text-red-600">
                                                    <Trash2 size={16} />
                                                </button>
                                            )}
                                        </div>
                                    </td>
                                </tr>
                            ))}
                            {locations.length === 0 && (
                                <tr><td colSpan={5} className="px-4 py-8 text-center text-gray-500">No pickup locations yet.</td></tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </div>
        </AdminLayout>
    );
}

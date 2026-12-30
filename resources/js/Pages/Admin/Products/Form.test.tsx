import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { ComponentProps, ReactNode } from 'react';
import ProductForm from './Form';

const { patch, serverErrors } = vi.hoisted(() => {
    const serverErrors: Record<string, string> = {};
    return { patch: vi.fn(), serverErrors };
});

vi.mock('@/Layouts/AdminLayout', () => ({
    default: ({ children }: { children: ReactNode }) => children,
}));

vi.mock('@inertiajs/react', async () => {
    const { useState } = await import('react');
    return {
        useForm: (initial: Record<string, unknown>) => {
            const [data, setAll] = useState(initial);
            return {
                data,
                setData: (key: string, value: unknown) => setAll((now) => ({ ...now, [key]: value })),
                post: vi.fn(),
                patch: () => {
                    patch(data);
                },
                processing: false,
                errors: serverErrors,
            };
        },
    };
});

type Props = ComponentProps<typeof ProductForm>;

const phones = { id: 1, name: 'Phones' };
const laptops = { id: 2, name: 'Laptops' };

// The same shape both backends send: `categories`, and no `category_ids`.
const product: NonNullable<Props['product']> = {
    ulid: '01TEST',
    name: 'Phone',
    slug: 'phone',
    type: 'simple',
    status: 'active',
    short_description: null,
    description: null,
    sku: 'PH-1',
    regular_price: 1000,
    sale_price: null,
    manage_stock: false,
    stock_quantity: null,
    is_featured: false,
    brand_id: null,
    categories: [phones],
    images: [],
    variations: [],
    addon_groups: [],
    meta_title: null,
    meta_description: null,
    og_image_id: null,
};

function open() {
    render(<ProductForm product={product} categories={[phones, laptops]} brands={[]} attributes={[]} />);
}

function savedCategories(): unknown {
    fireEvent.click(screen.getByRole('button', { name: 'Save Product' }));
    return (patch.mock.lastCall?.[0] as { category_ids: unknown }).category_ids;
}

beforeEach(() => {
    patch.mockClear();
    for (const key of Object.keys(serverErrors)) delete serverErrors[key];
    vi.stubGlobal('route', (name: string) => name);
});

describe('ProductForm', () => {
    it('keeps the categories when nothing is changed', () => {
        open();
        expect(savedCategories()).toEqual([1]);
    });

    it('adds and removes a category', () => {
        open();
        fireEvent.click(screen.getByRole('button', { name: 'Organisation' }));
        expect(screen.getByLabelText('Phones')).toBeChecked();

        fireEvent.click(screen.getByLabelText('Laptops'));
        expect(savedCategories()).toEqual([1, 2]);

        fireEvent.click(screen.getByLabelText('Phones'));
        expect(savedCategories()).toEqual([2]);
    });

    it('shows why a slug or SKU was refused', () => {
        serverErrors.slug = 'The slug has already been taken.';
        serverErrors.sku = 'The sku has already been taken.';
        open();
        expect(screen.getByText('The slug has already been taken.')).toBeInTheDocument();
        expect(screen.getByText('The sku has already been taken.')).toBeInTheDocument();
    });
});

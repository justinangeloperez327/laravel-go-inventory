import { Link, usePage } from '@inertiajs/react';

import { StockBadge } from '@/components/badges';
import Pagination from '@/components/Pagination';
import SearchForm from '@/components/SearchForm';
import { Card, DownloadButton, EmptyState, LinkButton, PageHeader, Select, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { money, quantity } from '@/lib/format';
import type { Category, Paginator, Product } from '@/types';

interface Filters {
    search: string;
    category_id: number | null;
    status: string;
}

function exportQuery(filters: Filters): string {
    const params = new URLSearchParams();
    if (filters.search) params.set('search', filters.search);
    if (filters.category_id) params.set('category_id', String(filters.category_id));
    if (filters.status) params.set('status', filters.status);
    const query = params.toString();

    return query ? `?${query}` : '';
}

export default function Index({
    products,
    categories,
    filters,
}: {
    products: Paginator<Product>;
    categories: Category[];
    filters: Filters;
}) {
    const { can } = usePage().props.auth;
    const filtered = Boolean(filters.search || filters.category_id || filters.status);

    return (
        <AppLayout title="Products">
            <PageHeader
                title="Products"
                description="Everything you stock, with live quantities across warehouses."
                actions={
                    <>
                        <DownloadButton href={`/products/export${exportQuery(filters)}`}>Export CSV</DownloadButton>
                        {can.manageInventory && (
                            <>
                                <LinkButton href="/products/import" variant="secondary">
                                    Import CSV
                                </LinkButton>
                                <LinkButton href="/products/create">New product</LinkButton>
                            </>
                        )}
                    </>
                }
            />
            <Card>
                <SearchForm action="/products" search={filters.search} placeholder="Search name, SKU, or barcode…">
                    <Select
                        name="category_id"
                        defaultValue={filters.category_id ?? ''}
                        aria-label="Category"
                        className="sm:max-w-48"
                    >
                        <option value="">All categories</option>
                        {categories.map((category) => (
                            <option key={category.id} value={category.id}>
                                {category.name}
                            </option>
                        ))}
                    </Select>
                    <Select name="status" defaultValue={filters.status} aria-label="Status" className="sm:max-w-40">
                        <option value="">Any status</option>
                        <option value="active">Active</option>
                        <option value="inactive">Inactive</option>
                        <option value="low">Low stock</option>
                    </Select>
                </SearchForm>
                {products.data.length === 0 ? (
                    <EmptyState
                        title={filtered ? 'No products match these filters' : 'No products yet'}
                        description={filtered ? 'Try a different search or clear the filters.' : undefined}
                        action={
                            filtered ? (
                                <LinkButton href="/products" variant="secondary">
                                    Clear filters
                                </LinkButton>
                            ) : (
                                can.manageInventory && <LinkButton href="/products/create">New product</LinkButton>
                            )
                        }
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>Product</Th>
                                <Th>Category</Th>
                                <Th className="text-right">Sale price</Th>
                                <Th className="text-right">On hand</Th>
                                <Th>Status</Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {products.data.map((product) => (
                                <tr key={product.id}>
                                    <Td>
                                        <Link
                                            href={`/products/${product.id}`}
                                            className="font-medium text-zinc-900 hover:underline"
                                        >
                                            {product.name}
                                        </Link>
                                        <span className="block font-mono text-xs text-zinc-500">{product.sku}</span>
                                    </Td>
                                    <Td className="text-zinc-500">{product.category?.name ?? '—'}</Td>
                                    <Td className="text-right tabular-nums">{money(product.sale_price)}</Td>
                                    <Td className="text-right tabular-nums">
                                        {quantity(product.on_hand)}{' '}
                                        <span className="text-zinc-500">{product.unit?.abbreviation}</span>
                                    </Td>
                                    <Td>
                                        <StockBadge product={product} />
                                    </Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
                <Pagination paginator={products} />
            </Card>
        </AppLayout>
    );
}

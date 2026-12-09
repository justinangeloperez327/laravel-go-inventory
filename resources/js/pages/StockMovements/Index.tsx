import { Link } from '@inertiajs/react';

import Pagination from '@/components/Pagination';
import SearchForm from '@/components/SearchForm';
import { Card, EmptyState, Input, LinkButton, PageHeader, Select, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { dateTime, movementLabels, quantity, signed } from '@/lib/format';
import type { MovementType, Paginator, Product, StockMovement, Warehouse } from '@/types';

interface Filters {
    product_id: number | null;
    warehouse_id: number | null;
    type: string;
    reference: string;
}

export default function Index({
    movements,
    filters,
    products,
    warehouses,
}: {
    movements: Paginator<StockMovement>;
    filters: Filters;
    products: Product[];
    warehouses: Warehouse[];
}) {
    const filtered = Boolean(filters.product_id || filters.warehouse_id || filters.type || filters.reference);

    return (
        <AppLayout title="Stock movements">
            <PageHeader
                title="Stock movements"
                description="Every change to stock, newest first."
                actions={
                    <>
                        <a
                            href="/stock/export"
                            className="inline-flex items-center rounded-md border border-zinc-300 bg-white px-3 py-2 text-sm font-medium text-zinc-700 shadow-xs hover:bg-zinc-50"
                        >
                            Export stock CSV
                        </a>
                        <LinkButton href="/stock-transfers/create" variant="secondary">
                            Transfer
                        </LinkButton>
                        <LinkButton href="/stock-movements/create">Record movement</LinkButton>
                    </>
                }
            />
            <Card>
                <SearchForm action="/stock-movements">
                    <Select
                        name="product_id"
                        defaultValue={filters.product_id ?? ''}
                        aria-label="Product"
                        className="sm:max-w-56"
                    >
                        <option value="">All products</option>
                        {products.map((product) => (
                            <option key={product.id} value={product.id}>
                                {product.name}
                            </option>
                        ))}
                    </Select>
                    <Select
                        name="warehouse_id"
                        defaultValue={filters.warehouse_id ?? ''}
                        aria-label="Warehouse"
                        className="sm:max-w-48"
                    >
                        <option value="">All warehouses</option>
                        {warehouses.map((warehouse) => (
                            <option key={warehouse.id} value={warehouse.id}>
                                {warehouse.name}
                            </option>
                        ))}
                    </Select>
                    <Select name="type" defaultValue={filters.type} aria-label="Type" className="sm:max-w-40">
                        <option value="">All types</option>
                        {(Object.keys(movementLabels) as MovementType[]).map((type) => (
                            <option key={type} value={type}>
                                {movementLabels[type]}
                            </option>
                        ))}
                    </Select>
                    <Input
                        name="reference"
                        defaultValue={filters.reference}
                        placeholder="Reference"
                        aria-label="Reference"
                        className="sm:max-w-40"
                    />
                </SearchForm>
                {movements.data.length === 0 ? (
                    <EmptyState
                        title={filtered ? 'No movements match these filters' : 'No stock movements yet'}
                        action={
                            filtered ? (
                                <LinkButton href="/stock-movements" variant="secondary">
                                    Clear filters
                                </LinkButton>
                            ) : (
                                <LinkButton href="/stock-movements/create?type=receipt">Receive stock</LinkButton>
                            )
                        }
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>When</Th>
                                <Th>Product</Th>
                                <Th>Warehouse</Th>
                                <Th>Type</Th>
                                <Th className="text-right">Change</Th>
                                <Th className="text-right">Balance</Th>
                                <Th>By</Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {movements.data.map((movement) => (
                                <tr key={movement.id}>
                                    <Td className="whitespace-nowrap text-zinc-500">{dateTime(movement.created_at)}</Td>
                                    <Td>
                                        <Link
                                            href={`/products/${movement.product_id}`}
                                            className="font-medium text-zinc-900 hover:underline"
                                        >
                                            {movement.product?.name}
                                        </Link>
                                        {movement.note && (
                                            <span className="block max-w-xs truncate text-xs text-zinc-500">
                                                {movement.note}
                                            </span>
                                        )}
                                    </Td>
                                    <Td>{movement.warehouse?.name}</Td>
                                    <Td>
                                        {movementLabels[movement.type]}
                                        {movement.reference && (
                                            <span className="block font-mono text-xs text-zinc-500">
                                                {movement.reference}
                                            </span>
                                        )}
                                    </Td>
                                    <Td
                                        className={`text-right tabular-nums ${movement.quantity < 0 ? 'text-red-700' : 'text-green-700'}`}
                                    >
                                        {signed(movement.quantity)}
                                    </Td>
                                    <Td className="text-right tabular-nums">{quantity(movement.balance_after)}</Td>
                                    <Td className="text-zinc-500">{movement.user?.name ?? '—'}</Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
                <Pagination paginator={movements} />
            </Card>
        </AppLayout>
    );
}

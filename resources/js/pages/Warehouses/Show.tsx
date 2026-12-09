import { Link, usePage } from '@inertiajs/react';

import DeleteButton from '@/components/DeleteButton';
import Pagination from '@/components/Pagination';
import SearchForm from '@/components/SearchForm';
import { Badge, Card, EmptyState, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { quantity } from '@/lib/format';
import type { Paginator, StockLevel, Warehouse } from '@/types';

export default function Show({
    warehouse,
    levels,
    filters,
}: {
    warehouse: Warehouse;
    levels: Paginator<StockLevel>;
    filters: { search: string };
}) {
    const { can } = usePage().props.auth;

    return (
        <AppLayout title={warehouse.name}>
            <PageHeader
                title={warehouse.name}
                description={
                    <>
                        <span className="font-mono">{warehouse.code}</span>
                        {warehouse.address && <> · {warehouse.address}</>} · {quantity(warehouse.on_hand)} units on hand
                    </>
                }
                actions={
                    <>
                        <LinkButton href={`/stock-movements?warehouse_id=${warehouse.id}`} variant="secondary">
                            History
                        </LinkButton>
                        <LinkButton
                            href={`/stock-movements/create?type=receipt&warehouse_id=${warehouse.id}`}
                            variant="secondary"
                        >
                            Receive stock
                        </LinkButton>
                        {can.manageInventory && (
                            <>
                                <LinkButton href={`/warehouses/${warehouse.id}/edit`} variant="secondary">
                                    Edit
                                </LinkButton>
                                <DeleteButton href={`/warehouses/${warehouse.id}`} name={warehouse.name} />
                            </>
                        )}
                    </>
                }
            />
            <Card title="Stock">
                <SearchForm
                    action={`/warehouses/${warehouse.id}`}
                    search={filters.search}
                    placeholder="Search product or SKU…"
                />
                {levels.data.length === 0 ? (
                    <EmptyState title={filters.search ? 'No products match your search' : 'No stock here yet'} />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>Product</Th>
                                <Th>SKU</Th>
                                <Th className="text-right">Quantity</Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {levels.data.map((level) => (
                                <tr key={level.id}>
                                    <Td className="font-medium text-zinc-900">
                                        <Link href={`/products/${level.product_id}`} className="hover:underline">
                                            {level.product?.name}
                                        </Link>
                                    </Td>
                                    <Td className="font-mono text-xs">{level.product?.sku}</Td>
                                    <Td className="text-right tabular-nums">
                                        {level.quantity === 0 ? (
                                            <Badge tone="red">Out of stock</Badge>
                                        ) : (
                                            `${quantity(level.quantity)} ${level.product?.unit?.abbreviation ?? ''}`
                                        )}
                                    </Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
                <Pagination paginator={levels} />
            </Card>
        </AppLayout>
    );
}

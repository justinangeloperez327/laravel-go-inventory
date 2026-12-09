import { Link, usePage } from '@inertiajs/react';

import { PurchaseOrderStatusBadge } from '@/components/badges';
import Pagination from '@/components/Pagination';
import SearchForm from '@/components/SearchForm';
import { Card, EmptyState, LinkButton, PageHeader, Select, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { date, money, statusLabels } from '@/lib/format';
import type { Paginator, PurchaseOrder, PurchaseOrderStatus, Supplier } from '@/types';

export default function Index({
    orders,
    suppliers,
    filters,
}: {
    orders: Paginator<PurchaseOrder>;
    suppliers: Supplier[];
    filters: { status: string; supplier_id: number | null };
}) {
    const { can } = usePage().props.auth;
    const filtered = Boolean(filters.status || filters.supplier_id);

    return (
        <AppLayout title="Purchase orders">
            <PageHeader
                title="Purchase orders"
                description="Order stock from suppliers and receive it into a warehouse."
                actions={
                    can.manageInventory && <LinkButton href="/purchase-orders/create">New purchase order</LinkButton>
                }
            />
            <Card>
                <SearchForm action="/purchase-orders">
                    <Select name="status" defaultValue={filters.status} aria-label="Status" className="sm:max-w-40">
                        <option value="">Any status</option>
                        {(Object.keys(statusLabels) as PurchaseOrderStatus[]).map((status) => (
                            <option key={status} value={status}>
                                {statusLabels[status]}
                            </option>
                        ))}
                    </Select>
                    <Select
                        name="supplier_id"
                        defaultValue={filters.supplier_id ?? ''}
                        aria-label="Supplier"
                        className="sm:max-w-56"
                    >
                        <option value="">All suppliers</option>
                        {suppliers.map((supplier) => (
                            <option key={supplier.id} value={supplier.id}>
                                {supplier.name}
                            </option>
                        ))}
                    </Select>
                </SearchForm>
                {orders.data.length === 0 ? (
                    <EmptyState
                        title={filtered ? 'No purchase orders match these filters' : 'No purchase orders yet'}
                        action={
                            filtered ? (
                                <LinkButton href="/purchase-orders" variant="secondary">
                                    Clear filters
                                </LinkButton>
                            ) : (
                                can.manageInventory && (
                                    <LinkButton href="/purchase-orders/create">New purchase order</LinkButton>
                                )
                            )
                        }
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>Order</Th>
                                <Th>Supplier</Th>
                                <Th>Warehouse</Th>
                                <Th>Expected</Th>
                                <Th className="text-right">Lines</Th>
                                <Th className="text-right">Total</Th>
                                <Th>Status</Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {orders.data.map((order) => (
                                <tr key={order.id}>
                                    <Td>
                                        <Link
                                            href={`/purchase-orders/${order.id}`}
                                            className="font-mono font-medium text-zinc-900 hover:underline"
                                        >
                                            {order.number ?? `Draft #${order.id}`}
                                        </Link>
                                    </Td>
                                    <Td>{order.supplier?.name}</Td>
                                    <Td>{order.warehouse?.name}</Td>
                                    <Td className="whitespace-nowrap text-zinc-500">{date(order.expected_on)}</Td>
                                    <Td className="text-right tabular-nums">{order.items_count ?? 0}</Td>
                                    <Td className="text-right tabular-nums">{money(order.total)}</Td>
                                    <Td>
                                        <PurchaseOrderStatusBadge status={order.status} />
                                    </Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
                <Pagination paginator={orders} />
            </Card>
        </AppLayout>
    );
}

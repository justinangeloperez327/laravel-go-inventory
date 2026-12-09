import { Link } from '@inertiajs/react';

import { Badge, Card, EmptyState, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { dateTime, money, movementLabels, plural, quantity, signed } from '@/lib/format';
import type { Product, StockMovement } from '@/types';

interface Stats {
    products: number;
    warehouses: number;
    suppliers: number;
    units_on_hand: number;
    stock_value: string;
    low_stock: number;
    open_purchase_orders: number;
}

export default function Dashboard({
    stats,
    lowStock,
    recentMovements,
}: {
    stats: Stats;
    lowStock: Product[];
    recentMovements: StockMovement[];
}) {
    const tiles = [
        { label: 'Stock value', value: money(stats.stock_value), hint: 'At cost price' },
        { label: 'Units on hand', value: quantity(stats.units_on_hand), hint: plural(stats.warehouses, 'warehouse') },
        { label: 'Active products', value: quantity(stats.products), hint: plural(stats.suppliers, 'supplier') },
        {
            label: 'Low stock',
            value: quantity(stats.low_stock),
            hint: `${plural(stats.open_purchase_orders, 'purchase order')} on order`,
            href: '/products?status=low',
        },
    ];

    return (
        <AppLayout title="Dashboard">
            <PageHeader
                title="Dashboard"
                actions={
                    <>
                        <LinkButton href="/stock-transfers/create" variant="secondary">
                            Transfer stock
                        </LinkButton>
                        <LinkButton href="/stock-movements/create">Record movement</LinkButton>
                    </>
                }
            />

            <dl className="mb-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                {tiles.map((tile) => (
                    <div key={tile.label} className="rounded-lg border border-zinc-200 bg-white p-4">
                        <dt className="text-sm text-zinc-500">{tile.label}</dt>
                        <dd className="mt-1 text-2xl font-semibold text-zinc-900 tabular-nums">
                            {tile.href ? (
                                <Link href={tile.href} className="hover:underline">
                                    {tile.value}
                                </Link>
                            ) : (
                                tile.value
                            )}
                        </dd>
                        <dd className="mt-1 text-xs text-zinc-500">{tile.hint}</dd>
                    </div>
                ))}
            </dl>

            <div className="grid gap-6 xl:grid-cols-2">
                <Card
                    title="Low stock"
                    actions={
                        <Link href="/products?status=low" className="text-sm text-zinc-600 hover:text-zinc-900">
                            View all
                        </Link>
                    }
                >
                    {lowStock.length === 0 ? (
                        <EmptyState
                            title="Everything is stocked"
                            description="No active product is at or below its reorder level."
                        />
                    ) : (
                        <Table>
                            <thead>
                                <tr>
                                    <Th>Product</Th>
                                    <Th className="text-right">On hand</Th>
                                    <Th className="text-right">Reorder at</Th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-100">
                                {lowStock.map((product) => (
                                    <tr key={product.id}>
                                        <Td>
                                            <Link
                                                href={`/products/${product.id}`}
                                                className="font-medium text-zinc-900 hover:underline"
                                            >
                                                {product.name}
                                            </Link>
                                            <span className="ml-2 text-xs text-zinc-500">{product.sku}</span>
                                        </Td>
                                        <Td className="text-right tabular-nums">
                                            <Badge tone={(product.on_hand ?? 0) === 0 ? 'red' : 'amber'}>
                                                {quantity(product.on_hand)} {product.unit?.abbreviation}
                                            </Badge>
                                        </Td>
                                        <Td className="text-right tabular-nums">{quantity(product.reorder_level)}</Td>
                                    </tr>
                                ))}
                            </tbody>
                        </Table>
                    )}
                </Card>

                <Card
                    title="Recent movements"
                    actions={
                        <Link href="/stock-movements" className="text-sm text-zinc-600 hover:text-zinc-900">
                            View all
                        </Link>
                    }
                >
                    {recentMovements.length === 0 ? (
                        <EmptyState
                            title="No stock movements yet"
                            description="Receive stock into a warehouse to get started."
                        />
                    ) : (
                        <Table>
                            <thead>
                                <tr>
                                    <Th>Product</Th>
                                    <Th>Type</Th>
                                    <Th className="text-right">Change</Th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-100">
                                {recentMovements.map((movement) => (
                                    <tr key={movement.id}>
                                        <Td>
                                            <span className="font-medium text-zinc-900">{movement.product?.name}</span>
                                            <span className="block text-xs text-zinc-500">
                                                {movement.warehouse?.name}
                                            </span>
                                        </Td>
                                        <Td>
                                            {movementLabels[movement.type]}
                                            <span className="block text-xs whitespace-nowrap text-zinc-500">
                                                {dateTime(movement.created_at)}
                                            </span>
                                        </Td>
                                        <Td
                                            className={
                                                'text-right tabular-nums ' +
                                                (movement.quantity < 0 ? 'text-red-600' : 'text-emerald-700')
                                            }
                                        >
                                            {signed(movement.quantity)}
                                        </Td>
                                    </tr>
                                ))}
                            </tbody>
                        </Table>
                    )}
                </Card>
            </div>
        </AppLayout>
    );
}

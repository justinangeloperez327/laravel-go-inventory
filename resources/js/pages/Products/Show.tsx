import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { StockBadge } from '@/components/badges';
import DeleteButton from '@/components/DeleteButton';
import MovementsTable from '@/components/MovementsTable';
import { Card, EmptyState, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { money, quantity } from '@/lib/format';
import type { Product, StockLevel, StockMovement } from '@/types';

function Detail({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div>
            <dt className="text-xs font-medium text-zinc-500">{label}</dt>
            <dd className="mt-1 text-sm text-zinc-900">{children}</dd>
        </div>
    );
}

export default function Show({
    product,
    levels,
    movements,
}: {
    product: Product;
    levels: StockLevel[];
    movements: StockMovement[];
}) {
    const { can } = usePage().props.auth;
    const unit = product.unit?.abbreviation ?? '';

    return (
        <AppLayout title={product.name}>
            <PageHeader
                title={product.name}
                description={
                    <span className="flex items-center gap-2">
                        <span className="font-mono">{product.sku}</span>
                        <StockBadge product={product} />
                    </span>
                }
                actions={
                    <>
                        <LinkButton
                            href={`/stock-movements/create?type=receipt&product_id=${product.id}`}
                            variant="secondary"
                        >
                            Receive
                        </LinkButton>
                        <LinkButton
                            href={`/stock-movements/create?type=issue&product_id=${product.id}`}
                            variant="secondary"
                        >
                            Issue
                        </LinkButton>
                        <LinkButton href={`/stock-transfers/create?product_id=${product.id}`} variant="secondary">
                            Transfer
                        </LinkButton>
                        {can.manageInventory && (
                            <>
                                <LinkButton href={`/products/${product.id}/edit`} variant="secondary">
                                    Edit
                                </LinkButton>
                                <DeleteButton href={`/products/${product.id}`} name={product.name} />
                            </>
                        )}
                    </>
                }
            />
            <div className="grid gap-6 lg:grid-cols-3">
                <Card title="Details" className="lg:col-span-1">
                    <dl className="grid grid-cols-2 gap-4 p-4">
                        <Detail label="On hand">
                            {quantity(product.on_hand)} {unit}
                        </Detail>
                        <Detail label="Reorder at">
                            {product.reorder_level > 0 ? `${quantity(product.reorder_level)} ${unit}` : '—'}
                        </Detail>
                        <Detail label="Cost price">{money(product.cost_price)}</Detail>
                        <Detail label="Sale price">{money(product.sale_price)}</Detail>
                        <Detail label="Category">{product.category?.name ?? '—'}</Detail>
                        <Detail label="Supplier">{product.supplier?.name ?? '—'}</Detail>
                        <Detail label="Barcode">{product.barcode ?? '—'}</Detail>
                        <Detail label="Unit">{product.unit?.name}</Detail>
                        {product.description && (
                            <div className="col-span-2">
                                <Detail label="Description">
                                    <span className="whitespace-pre-line">{product.description}</span>
                                </Detail>
                            </div>
                        )}
                    </dl>
                </Card>
                <div className="flex flex-col gap-6 lg:col-span-2">
                    <Card title="Stock by warehouse">
                        {levels.length === 0 ? (
                            <EmptyState
                                title="No stock recorded yet"
                                description="Receive stock into a warehouse to start tracking it."
                            />
                        ) : (
                            <Table>
                                <thead>
                                    <tr>
                                        <Th>Warehouse</Th>
                                        <Th className="text-right">Quantity</Th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-zinc-100">
                                    {levels.map((level) => (
                                        <tr key={level.id}>
                                            <Td>
                                                <Link
                                                    href={`/warehouses/${level.warehouse_id}`}
                                                    className="hover:underline"
                                                >
                                                    {level.warehouse?.name}
                                                </Link>
                                            </Td>
                                            <Td className="text-right tabular-nums">
                                                {quantity(level.quantity)} {unit}
                                            </Td>
                                        </tr>
                                    ))}
                                </tbody>
                            </Table>
                        )}
                    </Card>
                    <Card
                        title="Recent movements"
                        actions={
                            <Link
                                href={`/stock-movements?product_id=${product.id}`}
                                className="text-sm font-medium text-zinc-600 hover:text-zinc-900"
                            >
                                View all
                            </Link>
                        }
                    >
                        {movements.length === 0 ? (
                            <EmptyState title="No movements yet" />
                        ) : (
                            <MovementsTable movements={movements} showProduct={false} />
                        )}
                    </Card>
                </div>
            </div>
        </AppLayout>
    );
}

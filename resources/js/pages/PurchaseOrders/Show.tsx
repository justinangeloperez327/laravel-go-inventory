import { Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import DeleteButton from '@/components/DeleteButton';
import { Badge, Button, Card, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { date, dateTime, money, quantity, statusLabels } from '@/lib/format';
import type { PurchaseOrder, PurchaseOrderStatus } from '@/types';

const statusTones = { draft: 'gray', ordered: 'blue', received: 'green', cancelled: 'red' } as const;

export function StatusBadge({ status }: { status: PurchaseOrderStatus }) {
    return <Badge tone={statusTones[status]}>{statusLabels[status]}</Badge>;
}

function ActionButton({
    href,
    label,
    confirm,
    variant = 'secondary',
}: {
    href: string;
    label: string;
    confirm: string;
    variant?: 'primary' | 'secondary' | 'danger';
}) {
    const [processing, setProcessing] = useState(false);

    return (
        <Button
            variant={variant}
            disabled={processing}
            onClick={() => {
                if (window.confirm(confirm)) {
                    router.post(href, {}, { onStart: () => setProcessing(true), onFinish: () => setProcessing(false) });
                }
            }}
        >
            {label}
        </Button>
    );
}

export default function Show({ order, total }: { order: PurchaseOrder; total: string }) {
    const { can } = usePage().props.auth;
    const title = order.number ?? `Draft purchase order #${order.id}`;
    const base = `/purchase-orders/${order.id}`;

    return (
        <AppLayout title={title}>
            <PageHeader
                title={title}
                description={
                    <span className="flex items-center gap-2">
                        <StatusBadge status={order.status} />
                        {order.supplier?.name} → {order.warehouse?.name}
                    </span>
                }
                actions={
                    <>
                        {order.status === 'draft' && can.manageInventory && (
                            <>
                                <LinkButton href={`${base}/edit`} variant="secondary">
                                    Edit
                                </LinkButton>
                                <DeleteButton href={base} name={`draft #${order.id}`} variant="secondary" />
                                <ActionButton
                                    href={`${base}/order`}
                                    label="Mark as ordered"
                                    confirm="Mark this purchase order as sent to the supplier? It can't be edited afterwards."
                                    variant="primary"
                                />
                            </>
                        )}
                        {order.status === 'ordered' && (
                            <>
                                {can.manageInventory && (
                                    <ActionButton
                                        href={`${base}/cancel`}
                                        label="Cancel order"
                                        confirm="Cancel this purchase order?"
                                        variant="danger"
                                    />
                                )}
                                <ActionButton
                                    href={`${base}/receive`}
                                    label="Receive all"
                                    confirm={`Receive every line into ${order.warehouse?.name}? Stock will increase immediately.`}
                                    variant="primary"
                                />
                            </>
                        )}
                        {order.status === 'draft' && can.manageInventory && (
                            <ActionButton
                                href={`${base}/cancel`}
                                label="Cancel"
                                confirm="Cancel this draft?"
                                variant="secondary"
                            />
                        )}
                    </>
                }
            />
            <div className="grid gap-6 lg:grid-cols-3">
                <Card title="Lines" className="lg:col-span-2">
                    <Table>
                        <thead>
                            <tr>
                                <Th>Product</Th>
                                <Th className="text-right">Quantity</Th>
                                <Th className="text-right">Unit cost</Th>
                                <Th className="text-right">Line total</Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {order.items?.map((item) => (
                                <tr key={item.id}>
                                    <Td>
                                        <Link
                                            href={`/products/${item.product_id}`}
                                            className="font-medium text-zinc-900 hover:underline"
                                        >
                                            {item.product?.name}
                                        </Link>
                                        <span className="block font-mono text-xs text-zinc-500">
                                            {item.product?.sku}
                                        </span>
                                    </Td>
                                    <Td className="text-right tabular-nums">
                                        {quantity(item.quantity)} {item.product?.unit?.abbreviation}
                                    </Td>
                                    <Td className="text-right tabular-nums">{money(item.unit_cost)}</Td>
                                    <Td className="text-right tabular-nums">
                                        {money(Number(item.unit_cost) * item.quantity)}
                                    </Td>
                                </tr>
                            ))}
                        </tbody>
                        <tfoot>
                            <tr className="border-t border-zinc-200">
                                <Td colSpan={3} className="text-right font-medium text-zinc-900">
                                    Total
                                </Td>
                                <Td className="text-right font-semibold tabular-nums text-zinc-900">{money(total)}</Td>
                            </tr>
                        </tfoot>
                    </Table>
                </Card>
                <Card title="Details">
                    <dl className="flex flex-col gap-3 p-4 text-sm">
                        {[
                            ['Supplier', order.supplier?.name],
                            ['Deliver to', order.warehouse?.name],
                            ['Expected', date(order.expected_on)],
                            ['Created', `${dateTime(order.created_at)}${order.user ? ` by ${order.user.name}` : ''}`],
                            ['Ordered', dateTime(order.ordered_at)],
                            ['Received', dateTime(order.received_at)],
                        ].map(([label, value]) => (
                            <div key={label} className="flex justify-between gap-4">
                                <dt className="text-zinc-500">{label}</dt>
                                <dd className="text-right text-zinc-900">{value}</dd>
                            </div>
                        ))}
                        {order.notes && (
                            <div className="border-t border-zinc-100 pt-3">
                                <dt className="text-zinc-500">Notes</dt>
                                <dd className="mt-1 whitespace-pre-line text-zinc-900">{order.notes}</dd>
                            </div>
                        )}
                    </dl>
                </Card>
            </div>
        </AppLayout>
    );
}

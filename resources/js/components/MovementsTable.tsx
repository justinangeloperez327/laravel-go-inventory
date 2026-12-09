import { Link } from '@inertiajs/react';

import { Table, Td, Th } from '@/components/ui';
import { dateTime, movementLabels, quantity, signed } from '@/lib/format';
import type { StockMovement } from '@/types';

export default function MovementsTable({
    movements,
    showProduct = true,
}: {
    movements: StockMovement[];
    showProduct?: boolean;
}) {
    return (
        <Table>
            <thead>
                <tr>
                    <Th>When</Th>
                    {showProduct && <Th>Product</Th>}
                    <Th>Warehouse</Th>
                    <Th>Type</Th>
                    <Th className="text-right">Change</Th>
                    <Th className="text-right">Balance</Th>
                    <Th>By</Th>
                </tr>
            </thead>
            <tbody className="divide-y divide-zinc-100">
                {movements.map((movement) => (
                    <tr key={movement.id}>
                        <Td className="whitespace-nowrap text-zinc-500">{dateTime(movement.created_at)}</Td>
                        {showProduct && (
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
                        )}
                        <Td>{movement.warehouse?.name}</Td>
                        <Td>
                            {movementLabels[movement.type]}
                            {movement.reference && (
                                <span className="block font-mono text-xs text-zinc-500">{movement.reference}</span>
                            )}
                        </Td>
                        <Td
                            className={`text-right tabular-nums ${movement.quantity < 0 ? 'text-red-700' : 'text-emerald-700'}`}
                        >
                            {signed(movement.quantity)}
                        </Td>
                        <Td className="text-right tabular-nums">{quantity(movement.balance_after)}</Td>
                        <Td className="text-zinc-500">{movement.user?.name ?? '—'}</Td>
                    </tr>
                ))}
            </tbody>
        </Table>
    );
}

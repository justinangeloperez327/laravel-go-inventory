import { Link, usePage } from '@inertiajs/react';

import Pagination from '@/components/Pagination';
import { Card, EmptyState, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { quantity } from '@/lib/format';
import type { Paginator, Warehouse } from '@/types';

export default function Index({ warehouses }: { warehouses: Paginator<Warehouse> }) {
    const { can } = usePage().props.auth;

    return (
        <AppLayout title="Warehouses">
            <PageHeader
                title="Warehouses"
                description="Places where you keep stock."
                actions={can.manageInventory && <LinkButton href="/warehouses/create">New warehouse</LinkButton>}
            />
            <Card>
                {warehouses.data.length === 0 ? (
                    <EmptyState
                        title="No warehouses yet"
                        description="Add a warehouse before you receive stock."
                        action={can.manageInventory && <LinkButton href="/warehouses/create">New warehouse</LinkButton>}
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>Code</Th>
                                <Th>Name</Th>
                                <Th>Address</Th>
                                <Th className="text-right">Units on hand</Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {warehouses.data.map((warehouse) => (
                                <tr key={warehouse.id}>
                                    <Td className="font-mono text-xs">{warehouse.code}</Td>
                                    <Td className="font-medium text-zinc-900">
                                        <Link href={`/warehouses/${warehouse.id}`} className="hover:underline">
                                            {warehouse.name}
                                        </Link>
                                    </Td>
                                    <Td className="max-w-xs truncate text-zinc-500">{warehouse.address}</Td>
                                    <Td className="text-right tabular-nums">{quantity(warehouse.on_hand)}</Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
                <Pagination paginator={warehouses} />
            </Card>
        </AppLayout>
    );
}

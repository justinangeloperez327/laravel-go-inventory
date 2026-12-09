import { Link } from '@inertiajs/react';

import DeleteButton from '@/components/DeleteButton';
import Pagination from '@/components/Pagination';
import SearchForm from '@/components/SearchForm';
import { Card, EmptyState, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Paginator, Supplier } from '@/types';

export default function Index({ suppliers, filters }: { suppliers: Paginator<Supplier>; filters: { search: string } }) {
    return (
        <AppLayout title="Suppliers">
            <PageHeader
                title="Suppliers"
                description="The companies you buy stock from."
                actions={<LinkButton href="/suppliers/create">New supplier</LinkButton>}
            />
            <Card>
                <SearchForm action="/suppliers" search={filters.search} placeholder="Search name, contact, or email…" />
                {suppliers.data.length === 0 ? (
                    <EmptyState
                        title={filters.search ? 'No suppliers match your search' : 'No suppliers yet'}
                        action={!filters.search && <LinkButton href="/suppliers/create">New supplier</LinkButton>}
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>Name</Th>
                                <Th>Contact</Th>
                                <Th className="text-right">Products</Th>
                                <Th className="text-right">Purchase orders</Th>
                                <Th>
                                    <span className="sr-only">Actions</span>
                                </Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {suppliers.data.map((supplier) => (
                                <tr key={supplier.id}>
                                    <Td className="font-medium text-zinc-900">{supplier.name}</Td>
                                    <Td>
                                        {supplier.contact_name ?? '—'}
                                        {supplier.email && (
                                            <span className="block text-xs text-zinc-500">{supplier.email}</span>
                                        )}
                                    </Td>
                                    <Td className="text-right tabular-nums">{supplier.products_count ?? 0}</Td>
                                    <Td className="text-right tabular-nums">
                                        <Link
                                            href={`/purchase-orders?supplier_id=${supplier.id}`}
                                            className="hover:underline"
                                        >
                                            {supplier.purchase_orders_count ?? 0}
                                        </Link>
                                    </Td>
                                    <Td className="text-right">
                                        <div className="flex justify-end gap-1">
                                            <LinkButton href={`/suppliers/${supplier.id}/edit`} variant="ghost">
                                                Edit
                                            </LinkButton>
                                            <DeleteButton
                                                href={`/suppliers/${supplier.id}`}
                                                name={supplier.name}
                                                variant="ghost"
                                            />
                                        </div>
                                    </Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
                <Pagination paginator={suppliers} />
            </Card>
        </AppLayout>
    );
}

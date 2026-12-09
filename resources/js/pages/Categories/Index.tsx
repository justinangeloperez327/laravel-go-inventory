import { Link } from '@inertiajs/react';

import DeleteButton from '@/components/DeleteButton';
import Pagination from '@/components/Pagination';
import SearchForm from '@/components/SearchForm';
import { Card, EmptyState, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Category, Paginator } from '@/types';

export default function Index({
    categories,
    filters,
}: {
    categories: Paginator<Category>;
    filters: { search: string };
}) {
    return (
        <AppLayout title="Categories">
            <PageHeader
                title="Categories"
                description="Group products so they're easier to find and report on."
                actions={<LinkButton href="/categories/create">New category</LinkButton>}
            />
            <Card>
                <SearchForm action="/categories" search={filters.search} placeholder="Search categories…" />
                {categories.data.length === 0 ? (
                    <EmptyState
                        title={filters.search ? 'No categories match your search' : 'No categories yet'}
                        action={!filters.search && <LinkButton href="/categories/create">New category</LinkButton>}
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>Name</Th>
                                <Th>Description</Th>
                                <Th className="text-right">Products</Th>
                                <Th>
                                    <span className="sr-only">Actions</span>
                                </Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {categories.data.map((category) => (
                                <tr key={category.id}>
                                    <Td className="font-medium text-zinc-900">
                                        <Link href={`/products?category_id=${category.id}`} className="hover:underline">
                                            {category.name}
                                        </Link>
                                    </Td>
                                    <Td className="max-w-md truncate text-zinc-500">{category.description}</Td>
                                    <Td className="text-right tabular-nums">{category.products_count ?? 0}</Td>
                                    <Td className="text-right">
                                        <div className="flex justify-end gap-1">
                                            <LinkButton href={`/categories/${category.id}/edit`} variant="ghost">
                                                Edit
                                            </LinkButton>
                                            <DeleteButton
                                                href={`/categories/${category.id}`}
                                                name={category.name}
                                                variant="ghost"
                                            />
                                        </div>
                                    </Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
                <Pagination paginator={categories} />
            </Card>
        </AppLayout>
    );
}

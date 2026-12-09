import DeleteButton from '@/components/DeleteButton';
import Pagination from '@/components/Pagination';
import { Card, EmptyState, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Paginator, Unit } from '@/types';

export default function Index({ units }: { units: Paginator<Unit> }) {
    return (
        <AppLayout title="Units">
            <PageHeader
                title="Units of measure"
                description="How each product is counted, like pieces or boxes."
                actions={<LinkButton href="/units/create">New unit</LinkButton>}
            />
            <Card>
                {units.data.length === 0 ? (
                    <EmptyState
                        title="No units yet"
                        description="Every product needs a unit."
                        action={<LinkButton href="/units/create">New unit</LinkButton>}
                    />
                ) : (
                    <Table>
                        <thead>
                            <tr>
                                <Th>Name</Th>
                                <Th>Abbreviation</Th>
                                <Th className="text-right">Products</Th>
                                <Th>
                                    <span className="sr-only">Actions</span>
                                </Th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-zinc-100">
                            {units.data.map((unit) => (
                                <tr key={unit.id}>
                                    <Td className="font-medium text-zinc-900">{unit.name}</Td>
                                    <Td>{unit.abbreviation}</Td>
                                    <Td className="text-right tabular-nums">{unit.products_count ?? 0}</Td>
                                    <Td className="text-right">
                                        <div className="flex justify-end gap-1">
                                            <LinkButton href={`/units/${unit.id}/edit`} variant="ghost">
                                                Edit
                                            </LinkButton>
                                            <DeleteButton href={`/units/${unit.id}`} name={unit.name} variant="ghost" />
                                        </div>
                                    </Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                )}
                <Pagination paginator={units} />
            </Card>
        </AppLayout>
    );
}

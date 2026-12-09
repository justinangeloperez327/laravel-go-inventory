import MovementsTable from '@/components/MovementsTable';
import { ProductOptions, WarehouseOptions } from '@/components/options';
import Pagination from '@/components/Pagination';
import SearchForm from '@/components/SearchForm';
import { Card, DownloadButton, EmptyState, Input, LinkButton, PageHeader, Select } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { movementLabels } from '@/lib/format';
import type { MovementType, Paginator, Product, StockMovement, Warehouse } from '@/types';

interface Filters {
    product_id: number | null;
    warehouse_id: number | null;
    type: string;
    reference: string;
}

export default function Index({
    movements,
    filters,
    products,
    warehouses,
}: {
    movements: Paginator<StockMovement>;
    filters: Filters;
    products: Product[];
    warehouses: Warehouse[];
}) {
    const filtered = Boolean(filters.product_id || filters.warehouse_id || filters.type || filters.reference);

    return (
        <AppLayout title="Stock movements">
            <PageHeader
                title="Stock movements"
                description="Every change to stock, newest first."
                actions={
                    <>
                        <DownloadButton href="/stock/export">Export stock CSV</DownloadButton>
                        <LinkButton href="/stock-transfers/create" variant="secondary">
                            Transfer
                        </LinkButton>
                        <LinkButton href="/stock-movements/create">Record movement</LinkButton>
                    </>
                }
            />
            <Card>
                <SearchForm action="/stock-movements">
                    <Select
                        name="product_id"
                        defaultValue={filters.product_id ?? ''}
                        aria-label="Product"
                        className="sm:max-w-56"
                    >
                        <option value="">All products</option>
                        <ProductOptions products={products} />
                    </Select>
                    <Select
                        name="warehouse_id"
                        defaultValue={filters.warehouse_id ?? ''}
                        aria-label="Warehouse"
                        className="sm:max-w-48"
                    >
                        <option value="">All warehouses</option>
                        <WarehouseOptions warehouses={warehouses} />
                    </Select>
                    <Select name="type" defaultValue={filters.type} aria-label="Type" className="sm:max-w-40">
                        <option value="">All types</option>
                        {(Object.keys(movementLabels) as MovementType[]).map((type) => (
                            <option key={type} value={type}>
                                {movementLabels[type]}
                            </option>
                        ))}
                    </Select>
                    <Input
                        name="reference"
                        defaultValue={filters.reference}
                        placeholder="Reference"
                        aria-label="Reference"
                        className="sm:max-w-40"
                    />
                </SearchForm>
                {movements.data.length === 0 ? (
                    <EmptyState
                        title={filtered ? 'No movements match these filters' : 'No stock movements yet'}
                        action={
                            filtered ? (
                                <LinkButton href="/stock-movements" variant="secondary">
                                    Clear filters
                                </LinkButton>
                            ) : (
                                <LinkButton href="/stock-movements/create?type=receipt">Receive stock</LinkButton>
                            )
                        }
                    />
                ) : (
                    <MovementsTable movements={movements.data} />
                )}
                <Pagination paginator={movements} />
            </Card>
        </AppLayout>
    );
}

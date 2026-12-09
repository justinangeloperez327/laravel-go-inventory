import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader, Select, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Product, Warehouse } from '@/types';

export default function Create({ products, warehouses }: { products: Product[]; warehouses: Warehouse[] }) {
    const productID =
        new URLSearchParams(typeof window === 'undefined' ? '' : window.location.search).get('product_id') ?? '';

    return (
        <AppLayout title="Transfer stock">
            <PageHeader title="Transfer stock" description="Move stock from one warehouse to another." />
            <Card className="max-w-2xl">
                {warehouses.length < 2 ? (
                    <p className="p-4 text-sm text-zinc-600">You need at least two warehouses to transfer stock.</p>
                ) : (
                    <Form action="/stock-transfers" method="post" className="flex flex-col gap-4 p-4">
                        {({ errors, processing }) => (
                            <>
                                <Field label="Product" htmlFor="product_id" error={errors.product_id}>
                                    <Select
                                        id="product_id"
                                        name="product_id"
                                        defaultValue={productID}
                                        required
                                        invalid={!!errors.product_id}
                                    >
                                        <option value="">Choose a product…</option>
                                        {products.map((product) => (
                                            <option key={product.id} value={product.id}>
                                                {product.name} ({product.sku})
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field label="From" htmlFor="from_warehouse_id" error={errors.from_warehouse_id}>
                                        <Select
                                            id="from_warehouse_id"
                                            name="from_warehouse_id"
                                            defaultValue={warehouses[0].id}
                                            required
                                            invalid={!!errors.from_warehouse_id}
                                        >
                                            {warehouses.map((warehouse) => (
                                                <option key={warehouse.id} value={warehouse.id}>
                                                    {warehouse.name}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                    <Field label="To" htmlFor="to_warehouse_id" error={errors.to_warehouse_id}>
                                        <Select
                                            id="to_warehouse_id"
                                            name="to_warehouse_id"
                                            defaultValue={warehouses[1].id}
                                            required
                                            invalid={!!errors.to_warehouse_id}
                                        >
                                            {warehouses.map((warehouse) => (
                                                <option key={warehouse.id} value={warehouse.id}>
                                                    {warehouse.name}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                </div>
                                <Field label="Quantity" htmlFor="quantity" error={errors.quantity}>
                                    <Input
                                        id="quantity"
                                        name="quantity"
                                        type="number"
                                        min="1"
                                        step="1"
                                        required
                                        className="sm:max-w-40"
                                        invalid={!!errors.quantity}
                                    />
                                </Field>
                                <Field label="Note" htmlFor="note" error={errors.note}>
                                    <Textarea id="note" name="note" rows={2} invalid={!!errors.note} />
                                </Field>
                                <FormActions>
                                    <LinkButton href="/stock-movements" variant="secondary">
                                        Cancel
                                    </LinkButton>
                                    <Button type="submit" disabled={processing}>
                                        Transfer stock
                                    </Button>
                                </FormActions>
                            </>
                        )}
                    </Form>
                )}
            </Card>
        </AppLayout>
    );
}

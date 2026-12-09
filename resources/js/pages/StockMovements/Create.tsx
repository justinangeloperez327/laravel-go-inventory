import { Form, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader, Select, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Product, Warehouse } from '@/types';

type EntryType = 'receipt' | 'issue' | 'adjustment';

const typeHints: Record<EntryType, string> = {
    receipt: 'Stock arriving, such as a delivery or a customer return.',
    issue: 'Stock leaving, such as a sale, usage, or damage write-off.',
    adjustment: 'Correct the count after a stocktake. Use a negative number to reduce stock.',
};

export default function Create({
    products,
    warehouses,
    defaults,
}: {
    products: Product[];
    warehouses: Warehouse[];
    defaults: { type: string; product_id: number | null; warehouse_id: number | null };
}) {
    const { can } = usePage().props.auth;
    const types: EntryType[] = can.manageInventory ? ['receipt', 'issue', 'adjustment'] : ['receipt', 'issue'];
    const [type, setType] = useState<EntryType>(
        types.includes(defaults.type as EntryType) ? (defaults.type as EntryType) : 'receipt',
    );

    return (
        <AppLayout title="Record stock movement">
            <PageHeader title="Record stock movement" />
            <Card className="max-w-2xl">
                {products.length === 0 || warehouses.length === 0 ? (
                    <p className="p-4 text-sm text-zinc-600">
                        You need at least one active product and one warehouse before recording stock.
                    </p>
                ) : (
                    <Form action="/stock-movements" method="post" className="flex flex-col gap-4 p-4">
                        {({ errors, processing }) => (
                            <>
                                <fieldset className="flex flex-col gap-2">
                                    <legend className="mb-1.5 text-sm font-medium text-zinc-800">Type</legend>
                                    <div className="flex flex-wrap gap-2">
                                        {types.map((option) => (
                                            <label
                                                key={option}
                                                className={`cursor-pointer rounded-md border px-3 py-2 text-sm font-medium capitalize ${type === option ? 'border-zinc-900 bg-zinc-900 text-white' : 'border-zinc-300 bg-white text-zinc-700 hover:bg-zinc-50'}`}
                                            >
                                                <input
                                                    type="radio"
                                                    name="type"
                                                    value={option}
                                                    checked={type === option}
                                                    onChange={() => setType(option)}
                                                    className="sr-only"
                                                />
                                                {option}
                                            </label>
                                        ))}
                                    </div>
                                    <p className="text-xs text-zinc-500">{typeHints[type]}</p>
                                    {errors.type && <p className="text-xs text-red-600">{errors.type}</p>}
                                </fieldset>
                                <Field label="Product" htmlFor="product_id" error={errors.product_id}>
                                    <Select
                                        id="product_id"
                                        name="product_id"
                                        defaultValue={defaults.product_id ?? ''}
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
                                    <Field label="Warehouse" htmlFor="warehouse_id" error={errors.warehouse_id}>
                                        <Select
                                            id="warehouse_id"
                                            name="warehouse_id"
                                            defaultValue={defaults.warehouse_id ?? warehouses[0].id}
                                            required
                                            invalid={!!errors.warehouse_id}
                                        >
                                            {warehouses.map((warehouse) => (
                                                <option key={warehouse.id} value={warehouse.id}>
                                                    {warehouse.name}
                                                </option>
                                            ))}
                                        </Select>
                                    </Field>
                                    <Field
                                        label={type === 'adjustment' ? 'Change in quantity' : 'Quantity'}
                                        htmlFor="quantity"
                                        error={errors.quantity}
                                    >
                                        <Input
                                            id="quantity"
                                            name="quantity"
                                            type="number"
                                            step="1"
                                            min={type === 'adjustment' ? undefined : 1}
                                            required
                                            invalid={!!errors.quantity}
                                        />
                                    </Field>
                                </div>
                                <Field
                                    label="Reference"
                                    htmlFor="reference"
                                    error={errors.reference}
                                    hint="Optional, like an invoice or order number."
                                >
                                    <Input id="reference" name="reference" invalid={!!errors.reference} />
                                </Field>
                                <Field label="Note" htmlFor="note" error={errors.note}>
                                    <Textarea id="note" name="note" rows={2} invalid={!!errors.note} />
                                </Field>
                                <FormActions>
                                    <LinkButton href="/stock-movements" variant="secondary">
                                        Cancel
                                    </LinkButton>
                                    <Button type="submit" disabled={processing}>
                                        Record {type}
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

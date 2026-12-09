import { useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader, Select, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { money } from '@/lib/format';
import type { Product, PurchaseOrder, Supplier, Warehouse } from '@/types';

interface Line {
    product_id: number | '';
    quantity: number | '';
    unit_cost: string;
}

export default function PurchaseOrderForm({
    order,
    suppliers,
    warehouses,
    products,
}: {
    order: PurchaseOrder | null;
    suppliers: Supplier[];
    warehouses: Warehouse[];
    products: Product[];
}) {
    const title = order ? `Edit draft #${order.id}` : 'New purchase order';
    const form = useForm({
        supplier_id: order?.supplier_id ?? suppliers[0]?.id ?? '',
        warehouse_id: order?.warehouse_id ?? warehouses[0]?.id ?? '',
        expected_on: order?.expected_on?.slice(0, 10) ?? '',
        notes: order?.notes ?? '',
        items: (order?.items?.map((item) => ({
            product_id: item.product_id,
            quantity: item.quantity,
            unit_cost: item.unit_cost,
        })) ?? [{ product_id: '', quantity: 1, unit_cost: '0.00' }]) as Line[],
    });
    const errors = form.errors as Record<string, string | undefined>;
    const total = form.data.items.reduce(
        (sum, line) => sum + Number(line.unit_cost || 0) * Number(line.quantity || 0),
        0,
    );

    function setLine(index: number, changes: Partial<Line>) {
        form.setData(
            'items',
            form.data.items.map((line, i) => (i === index ? { ...line, ...changes } : line)),
        );
    }

    function chooseProduct(index: number, value: string) {
        const product = products.find((p) => p.id === Number(value));
        setLine(index, {
            product_id: value ? Number(value) : '',
            ...(product ? { unit_cost: product.cost_price } : {}),
        });
    }

    function submit(event: FormEvent) {
        event.preventDefault();
        if (order) {
            form.put(`/purchase-orders/${order.id}`);
        } else {
            form.post('/purchase-orders');
        }
    }

    if (suppliers.length === 0 || warehouses.length === 0) {
        return (
            <AppLayout title={title}>
                <PageHeader title={title} />
                <Card className="max-w-2xl">
                    <p className="p-4 text-sm text-zinc-600">
                        Add at least one supplier and one warehouse before creating a purchase order.
                    </p>
                </Card>
            </AppLayout>
        );
    }

    return (
        <AppLayout title={title}>
            <PageHeader title={title} description="Drafts can be edited until they're marked as ordered." />
            <form onSubmit={submit} className="flex max-w-4xl flex-col gap-6">
                <Card>
                    <div className="grid gap-4 p-4 sm:grid-cols-3">
                        <Field label="Supplier" htmlFor="supplier_id" error={errors.supplier_id}>
                            <Select
                                id="supplier_id"
                                value={form.data.supplier_id}
                                onChange={(e) => form.setData('supplier_id', Number(e.target.value))}
                                invalid={!!errors.supplier_id}
                            >
                                {suppliers.map((supplier) => (
                                    <option key={supplier.id} value={supplier.id}>
                                        {supplier.name}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Field label="Deliver to" htmlFor="warehouse_id" error={errors.warehouse_id}>
                            <Select
                                id="warehouse_id"
                                value={form.data.warehouse_id}
                                onChange={(e) => form.setData('warehouse_id', Number(e.target.value))}
                                invalid={!!errors.warehouse_id}
                            >
                                {warehouses.map((warehouse) => (
                                    <option key={warehouse.id} value={warehouse.id}>
                                        {warehouse.name}
                                    </option>
                                ))}
                            </Select>
                        </Field>
                        <Field label="Expected on" htmlFor="expected_on" error={errors.expected_on}>
                            <Input
                                id="expected_on"
                                type="date"
                                value={form.data.expected_on}
                                onChange={(e) => form.setData('expected_on', e.target.value)}
                                invalid={!!errors.expected_on}
                            />
                        </Field>
                        <Field label="Notes" htmlFor="notes" error={errors.notes} className="sm:col-span-3">
                            <Textarea
                                id="notes"
                                rows={2}
                                value={form.data.notes}
                                onChange={(e) => form.setData('notes', e.target.value)}
                                invalid={!!errors.notes}
                            />
                        </Field>
                    </div>
                </Card>
                <Card title="Lines">
                    <div className="flex flex-col divide-y divide-zinc-100">
                        {form.data.items.map((line, index) => (
                            <div key={index} className="grid items-start gap-3 p-4 sm:grid-cols-[1fr_7rem_8rem_auto]">
                                <Field
                                    label="Product"
                                    htmlFor={`items.${index}.product_id`}
                                    error={errors[`items.${index}.product_id`]}
                                >
                                    <Select
                                        id={`items.${index}.product_id`}
                                        value={line.product_id}
                                        onChange={(e) => chooseProduct(index, e.target.value)}
                                        invalid={!!errors[`items.${index}.product_id`]}
                                    >
                                        <option value="">Choose a product…</option>
                                        {products.map((product) => (
                                            <option key={product.id} value={product.id}>
                                                {product.name} ({product.sku})
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <Field
                                    label="Quantity"
                                    htmlFor={`items.${index}.quantity`}
                                    error={errors[`items.${index}.quantity`]}
                                >
                                    <Input
                                        id={`items.${index}.quantity`}
                                        type="number"
                                        min="1"
                                        step="1"
                                        value={line.quantity}
                                        onChange={(e) =>
                                            setLine(index, {
                                                quantity: e.target.value === '' ? '' : Number(e.target.value),
                                            })
                                        }
                                        invalid={!!errors[`items.${index}.quantity`]}
                                    />
                                </Field>
                                <Field
                                    label="Unit cost"
                                    htmlFor={`items.${index}.unit_cost`}
                                    error={errors[`items.${index}.unit_cost`]}
                                >
                                    <Input
                                        id={`items.${index}.unit_cost`}
                                        type="number"
                                        min="0"
                                        step="0.01"
                                        value={line.unit_cost}
                                        onChange={(e) => setLine(index, { unit_cost: e.target.value })}
                                        invalid={!!errors[`items.${index}.unit_cost`]}
                                    />
                                </Field>
                                <Button
                                    variant="ghost"
                                    className="sm:mt-6"
                                    disabled={form.data.items.length === 1}
                                    onClick={() =>
                                        form.setData(
                                            'items',
                                            form.data.items.filter((_, i) => i !== index),
                                        )
                                    }
                                    aria-label={`Remove line ${index + 1}`}
                                >
                                    Remove
                                </Button>
                            </div>
                        ))}
                    </div>
                    <div className="flex items-center justify-between border-t border-zinc-200 p-4">
                        <Button
                            variant="secondary"
                            onClick={() =>
                                form.setData('items', [
                                    ...form.data.items,
                                    { product_id: '', quantity: 1, unit_cost: '0.00' },
                                ])
                            }
                        >
                            Add line
                        </Button>
                        <p className="text-sm text-zinc-600">
                            Total <span className="ml-2 font-semibold tabular-nums text-zinc-900">{money(total)}</span>
                        </p>
                    </div>
                    {errors.items && <p className="px-4 pb-4 text-xs text-red-600">{errors.items}</p>}
                </Card>
                <FormActions>
                    <LinkButton href={order ? `/purchase-orders/${order.id}` : '/purchase-orders'} variant="secondary">
                        Cancel
                    </LinkButton>
                    <Button type="submit" disabled={form.processing}>
                        {order ? 'Save draft' : 'Create draft'}
                    </Button>
                </FormActions>
            </form>
        </AppLayout>
    );
}

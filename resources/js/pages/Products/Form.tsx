import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader, Select, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Category, Product, Supplier, Unit } from '@/types';

export default function ProductForm({
    product,
    categories,
    units,
    suppliers,
}: {
    product: Product | null;
    categories: Category[];
    units: Unit[];
    suppliers: Supplier[];
}) {
    const title = product ? `Edit ${product.name}` : 'New product';

    return (
        <AppLayout title={title}>
            <PageHeader title={title} />
            <Card className="max-w-3xl">
                <Form
                    action={product ? `/products/${product.id}` : '/products'}
                    method={product ? 'put' : 'post'}
                    className="flex flex-col gap-4 p-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label="Name" htmlFor="name" error={errors.name}>
                                <Input
                                    id="name"
                                    name="name"
                                    defaultValue={product?.name}
                                    required
                                    autoFocus
                                    invalid={!!errors.name}
                                />
                            </Field>
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field label="SKU" htmlFor="sku" error={errors.sku}>
                                    <Input
                                        id="sku"
                                        name="sku"
                                        defaultValue={product?.sku}
                                        required
                                        className="font-mono uppercase"
                                        invalid={!!errors.sku}
                                    />
                                </Field>
                                <Field label="Barcode" htmlFor="barcode" error={errors.barcode} hint="Optional.">
                                    <Input
                                        id="barcode"
                                        name="barcode"
                                        defaultValue={product?.barcode ?? ''}
                                        className="font-mono"
                                        invalid={!!errors.barcode}
                                    />
                                </Field>
                            </div>
                            <div className="grid gap-4 sm:grid-cols-3">
                                <Field label="Unit" htmlFor="unit_id" error={errors.unit_id}>
                                    <Select
                                        id="unit_id"
                                        name="unit_id"
                                        defaultValue={product?.unit_id ?? units[0]?.id ?? ''}
                                        required
                                        invalid={!!errors.unit_id}
                                    >
                                        {units.map((unit) => (
                                            <option key={unit.id} value={unit.id}>
                                                {unit.name} ({unit.abbreviation})
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <Field label="Category" htmlFor="category_id" error={errors.category_id}>
                                    <Select
                                        id="category_id"
                                        name="category_id"
                                        defaultValue={product?.category_id ?? ''}
                                        invalid={!!errors.category_id}
                                    >
                                        <option value="">None</option>
                                        {categories.map((category) => (
                                            <option key={category.id} value={category.id}>
                                                {category.name}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                                <Field label="Supplier" htmlFor="supplier_id" error={errors.supplier_id}>
                                    <Select
                                        id="supplier_id"
                                        name="supplier_id"
                                        defaultValue={product?.supplier_id ?? ''}
                                        invalid={!!errors.supplier_id}
                                    >
                                        <option value="">None</option>
                                        {suppliers.map((supplier) => (
                                            <option key={supplier.id} value={supplier.id}>
                                                {supplier.name}
                                            </option>
                                        ))}
                                    </Select>
                                </Field>
                            </div>
                            <div className="grid gap-4 sm:grid-cols-3">
                                <Field label="Cost price" htmlFor="cost_price" error={errors.cost_price}>
                                    <Input
                                        id="cost_price"
                                        name="cost_price"
                                        type="number"
                                        min="0"
                                        step="0.01"
                                        defaultValue={product?.cost_price ?? '0.00'}
                                        required
                                        invalid={!!errors.cost_price}
                                    />
                                </Field>
                                <Field label="Sale price" htmlFor="sale_price" error={errors.sale_price}>
                                    <Input
                                        id="sale_price"
                                        name="sale_price"
                                        type="number"
                                        min="0"
                                        step="0.01"
                                        defaultValue={product?.sale_price ?? '0.00'}
                                        required
                                        invalid={!!errors.sale_price}
                                    />
                                </Field>
                                <Field
                                    label="Reorder level"
                                    htmlFor="reorder_level"
                                    error={errors.reorder_level}
                                    hint="0 turns off low-stock alerts."
                                >
                                    <Input
                                        id="reorder_level"
                                        name="reorder_level"
                                        type="number"
                                        min="0"
                                        step="1"
                                        defaultValue={product?.reorder_level ?? 0}
                                        required
                                        invalid={!!errors.reorder_level}
                                    />
                                </Field>
                            </div>
                            <Field label="Description" htmlFor="description" error={errors.description}>
                                <Textarea
                                    id="description"
                                    name="description"
                                    defaultValue={product?.description ?? ''}
                                    invalid={!!errors.description}
                                />
                            </Field>
                            <label className="flex items-center gap-2 text-sm text-zinc-700">
                                <input
                                    type="checkbox"
                                    name="is_active"
                                    value="1"
                                    defaultChecked={product?.is_active ?? true}
                                    className="size-4 rounded border-zinc-300"
                                />
                                Active — inactive products are hidden from stock forms and alerts
                            </label>
                            <FormActions>
                                <LinkButton
                                    href={product ? `/products/${product.id}` : '/products'}
                                    variant="secondary"
                                >
                                    Cancel
                                </LinkButton>
                                <Button type="submit" disabled={processing}>
                                    {product ? 'Save product' : 'Create product'}
                                </Button>
                            </FormActions>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}

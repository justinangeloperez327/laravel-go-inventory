import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Warehouse } from '@/types';

export default function WarehouseForm({ warehouse }: { warehouse: Warehouse | null }) {
    const title = warehouse ? `Edit ${warehouse.name}` : 'New warehouse';

    return (
        <AppLayout title={title}>
            <PageHeader title={title} />
            <Card className="max-w-2xl">
                <Form
                    action={warehouse ? `/warehouses/${warehouse.id}` : '/warehouses'}
                    method={warehouse ? 'put' : 'post'}
                    className="flex flex-col gap-4 p-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-4 sm:grid-cols-[10rem_1fr]">
                                <Field label="Code" htmlFor="code" error={errors.code} hint="Letters, numbers, dashes.">
                                    <Input
                                        id="code"
                                        name="code"
                                        defaultValue={warehouse?.code}
                                        placeholder="MAIN"
                                        required
                                        autoFocus
                                        invalid={!!errors.code}
                                    />
                                </Field>
                                <Field label="Name" htmlFor="name" error={errors.name}>
                                    <Input
                                        id="name"
                                        name="name"
                                        defaultValue={warehouse?.name}
                                        required
                                        invalid={!!errors.name}
                                    />
                                </Field>
                            </div>
                            <Field label="Address" htmlFor="address" error={errors.address}>
                                <Textarea
                                    id="address"
                                    name="address"
                                    defaultValue={warehouse?.address ?? ''}
                                    invalid={!!errors.address}
                                />
                            </Field>
                            <FormActions>
                                <LinkButton
                                    href={warehouse ? `/warehouses/${warehouse.id}` : '/warehouses'}
                                    variant="secondary"
                                >
                                    Cancel
                                </LinkButton>
                                <Button type="submit" disabled={processing}>
                                    {warehouse ? 'Save warehouse' : 'Create warehouse'}
                                </Button>
                            </FormActions>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}

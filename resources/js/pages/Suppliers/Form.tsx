import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Supplier } from '@/types';

export default function SupplierForm({ supplier }: { supplier: Supplier | null }) {
    const title = supplier ? `Edit ${supplier.name}` : 'New supplier';

    return (
        <AppLayout title={title}>
            <PageHeader title={title} />
            <Card className="max-w-2xl">
                <Form
                    action={supplier ? `/suppliers/${supplier.id}` : '/suppliers'}
                    method={supplier ? 'put' : 'post'}
                    className="flex flex-col gap-4 p-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label="Company name" htmlFor="name" error={errors.name}>
                                <Input
                                    id="name"
                                    name="name"
                                    defaultValue={supplier?.name}
                                    required
                                    autoFocus
                                    invalid={!!errors.name}
                                />
                            </Field>
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field label="Contact name" htmlFor="contact_name" error={errors.contact_name}>
                                    <Input
                                        id="contact_name"
                                        name="contact_name"
                                        defaultValue={supplier?.contact_name ?? ''}
                                        invalid={!!errors.contact_name}
                                    />
                                </Field>
                                <Field label="Phone" htmlFor="phone" error={errors.phone}>
                                    <Input
                                        id="phone"
                                        name="phone"
                                        type="tel"
                                        defaultValue={supplier?.phone ?? ''}
                                        invalid={!!errors.phone}
                                    />
                                </Field>
                            </div>
                            <Field label="Email" htmlFor="email" error={errors.email}>
                                <Input
                                    id="email"
                                    name="email"
                                    type="email"
                                    defaultValue={supplier?.email ?? ''}
                                    invalid={!!errors.email}
                                />
                            </Field>
                            <Field label="Address" htmlFor="address" error={errors.address}>
                                <Textarea
                                    id="address"
                                    name="address"
                                    defaultValue={supplier?.address ?? ''}
                                    invalid={!!errors.address}
                                />
                            </Field>
                            <Field label="Notes" htmlFor="notes" error={errors.notes}>
                                <Textarea
                                    id="notes"
                                    name="notes"
                                    defaultValue={supplier?.notes ?? ''}
                                    invalid={!!errors.notes}
                                />
                            </Field>
                            <FormActions>
                                <LinkButton href="/suppliers" variant="secondary">
                                    Cancel
                                </LinkButton>
                                <Button type="submit" disabled={processing}>
                                    {supplier ? 'Save supplier' : 'Create supplier'}
                                </Button>
                            </FormActions>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}

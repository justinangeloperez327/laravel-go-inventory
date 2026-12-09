import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Unit } from '@/types';

export default function UnitForm({ unit }: { unit: Unit | null }) {
    const title = unit ? `Edit ${unit.name}` : 'New unit';

    return (
        <AppLayout title={title}>
            <PageHeader title={title} />
            <Card className="max-w-2xl">
                <Form
                    action={unit ? `/units/${unit.id}` : '/units'}
                    method={unit ? 'put' : 'post'}
                    className="flex flex-col gap-4 p-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field label="Name" htmlFor="name" error={errors.name}>
                                    <Input
                                        id="name"
                                        name="name"
                                        defaultValue={unit?.name}
                                        placeholder="Pieces"
                                        required
                                        autoFocus
                                        invalid={!!errors.name}
                                    />
                                </Field>
                                <Field label="Abbreviation" htmlFor="abbreviation" error={errors.abbreviation}>
                                    <Input
                                        id="abbreviation"
                                        name="abbreviation"
                                        defaultValue={unit?.abbreviation}
                                        placeholder="pcs"
                                        required
                                        invalid={!!errors.abbreviation}
                                    />
                                </Field>
                            </div>
                            <FormActions>
                                <LinkButton href="/units" variant="secondary">
                                    Cancel
                                </LinkButton>
                                <Button type="submit" disabled={processing}>
                                    {unit ? 'Save unit' : 'Create unit'}
                                </Button>
                            </FormActions>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}

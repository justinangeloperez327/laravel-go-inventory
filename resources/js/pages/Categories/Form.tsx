import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader, Textarea } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Category } from '@/types';

export default function CategoryForm({ category }: { category: Category | null }) {
    const title = category ? `Edit ${category.name}` : 'New category';

    return (
        <AppLayout title={title}>
            <PageHeader title={title} />
            <Card className="max-w-2xl">
                <Form
                    action={category ? `/categories/${category.id}` : '/categories'}
                    method={category ? 'put' : 'post'}
                    className="flex flex-col gap-4 p-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label="Name" htmlFor="name" error={errors.name}>
                                <Input
                                    id="name"
                                    name="name"
                                    defaultValue={category?.name}
                                    required
                                    autoFocus
                                    invalid={!!errors.name}
                                />
                            </Field>
                            <Field label="Description" htmlFor="description" error={errors.description}>
                                <Textarea
                                    id="description"
                                    name="description"
                                    defaultValue={category?.description ?? ''}
                                    invalid={!!errors.description}
                                />
                            </Field>
                            <FormActions>
                                <LinkButton href="/categories" variant="secondary">
                                    Cancel
                                </LinkButton>
                                <Button type="submit" disabled={processing}>
                                    {category ? 'Save category' : 'Create category'}
                                </Button>
                            </FormActions>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}

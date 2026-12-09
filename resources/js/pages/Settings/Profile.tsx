import { Form, usePage } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input } from '@/components/ui';
import SettingsLayout from '@/layouts/SettingsLayout';

export default function Profile() {
    const user = usePage().props.auth.user;

    return (
        <SettingsLayout title="Profile">
            <Card title="Profile">
                <Form
                    action="/settings/profile"
                    method="put"
                    options={{ preserveScroll: true }}
                    className="flex flex-col gap-4 p-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label="Name" htmlFor="name" error={errors.name}>
                                <Input
                                    id="name"
                                    name="name"
                                    defaultValue={user?.name}
                                    autoComplete="name"
                                    required
                                    invalid={!!errors.name}
                                />
                            </Field>
                            <Field label="Email" htmlFor="email" error={errors.email}>
                                <Input
                                    id="email"
                                    name="email"
                                    type="email"
                                    defaultValue={user?.email}
                                    autoComplete="username"
                                    required
                                    invalid={!!errors.email}
                                />
                            </Field>
                            <FormActions>
                                <Button type="submit" disabled={processing}>
                                    Save profile
                                </Button>
                            </FormActions>
                        </>
                    )}
                </Form>
            </Card>
        </SettingsLayout>
    );
}

import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input } from '@/components/ui';
import SettingsLayout from '@/layouts/SettingsLayout';

export default function Password() {
    return (
        <SettingsLayout title="Password">
            <Card title="Change password">
                <Form
                    action="/settings/password"
                    method="put"
                    options={{ preserveScroll: true }}
                    resetOnSuccess
                    resetOnError
                    className="flex flex-col gap-4 p-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <Field label="Current password" htmlFor="current_password" error={errors.current_password}>
                                <Input
                                    id="current_password"
                                    name="current_password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    invalid={!!errors.current_password}
                                />
                            </Field>
                            <Field
                                label="New password"
                                htmlFor="password"
                                error={errors.password}
                                hint="At least 8 characters. Your other devices will be logged out."
                            >
                                <Input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    invalid={!!errors.password}
                                />
                            </Field>
                            <Field label="Confirm new password" htmlFor="password_confirmation">
                                <Input
                                    id="password_confirmation"
                                    name="password_confirmation"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                />
                            </Field>
                            <FormActions>
                                <Button type="submit" disabled={processing}>
                                    Update password
                                </Button>
                            </FormActions>
                        </>
                    )}
                </Form>
            </Card>
        </SettingsLayout>
    );
}

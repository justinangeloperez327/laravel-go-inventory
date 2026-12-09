import { Form } from '@inertiajs/react';

import { Button, Field, Input } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function ResetPassword({ token, email }: { token: string; email: string }) {
    return (
        <AuthLayout title="Choose a new password">
            <Form
                action="/reset-password"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="flex flex-col gap-4"
            >
                {({ errors, processing }) => (
                    <>
                        <input type="hidden" name="token" value={token} />
                        <Field label="Email" htmlFor="email" error={errors.email}>
                            <Input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="username"
                                defaultValue={email}
                                readOnly
                                invalid={!!errors.email}
                            />
                        </Field>
                        <Field
                            label="New password"
                            htmlFor="password"
                            error={errors.password}
                            hint="At least 8 characters."
                        >
                            <Input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                required
                                autoFocus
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
                        <Button type="submit" disabled={processing}>
                            Reset password
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}

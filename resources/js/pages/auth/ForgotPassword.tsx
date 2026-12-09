import { Form, Link } from '@inertiajs/react';

import { Button, Field, Input } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function ForgotPassword() {
    return (
        <AuthLayout title="Reset your password" description="Enter your email and we'll send you a reset link.">
            <Form action="/forgot-password" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <Field label="Email" htmlFor="email" error={errors.email}>
                            <Input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="username"
                                required
                                autoFocus
                                invalid={!!errors.email}
                            />
                        </Field>
                        <Button type="submit" disabled={processing}>
                            Send reset link
                        </Button>
                        <Link href="/login" className="text-center text-sm text-zinc-600 hover:text-zinc-900">
                            Back to log in
                        </Link>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}

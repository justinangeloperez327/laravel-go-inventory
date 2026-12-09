import { Form, Link } from '@inertiajs/react';

import { Button, Field, Input } from '@/components/ui';
import AuthLayout from '@/layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout title="Log in" description="Use the account your administrator created for you.">
            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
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
                        <Field label="Password" htmlFor="password" error={errors.password}>
                            <Input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                required
                                invalid={!!errors.password}
                            />
                        </Field>
                        <div className="flex items-center justify-between text-sm">
                            <label className="flex items-center gap-2 text-zinc-600">
                                <input type="checkbox" name="remember" value="1" className="rounded border-zinc-300" />
                                Remember me
                            </label>
                            <Link
                                href="/forgot-password"
                                className="text-zinc-600 underline-offset-4 hover:text-zinc-900 hover:underline"
                            >
                                Forgot password?
                            </Link>
                        </div>
                        <Button type="submit" disabled={processing}>
                            {processing ? 'Logging in…' : 'Log in'}
                        </Button>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}

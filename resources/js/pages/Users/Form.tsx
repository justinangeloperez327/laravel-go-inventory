import { Form } from '@inertiajs/react';

import { Button, Card, Field, FormActions, Input, LinkButton, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import type { Role, User } from '@/types';

const roleHints: Record<Role, string> = {
    admin: 'Everything, including managing users.',
    manager: 'Manage the catalog, suppliers, purchase orders, and stock adjustments.',
    staff: 'View stock, receive, issue, and transfer.',
};

export default function UserForm({ user, roles }: { user: User | null; roles: Role[] }) {
    const title = user ? `Edit ${user.name}` : 'New user';

    return (
        <AppLayout title={title}>
            <PageHeader title={title} />
            <Card className="max-w-2xl">
                <Form
                    action={user ? `/users/${user.id}` : '/users'}
                    method={user ? 'put' : 'post'}
                    resetOnError={['password', 'password_confirmation']}
                    className="flex flex-col gap-4 p-4"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field label="Name" htmlFor="name" error={errors.name}>
                                    <Input
                                        id="name"
                                        name="name"
                                        defaultValue={user?.name}
                                        required
                                        autoFocus
                                        autoComplete="off"
                                        invalid={!!errors.name}
                                    />
                                </Field>
                                <Field label="Email" htmlFor="email" error={errors.email}>
                                    <Input
                                        id="email"
                                        name="email"
                                        type="email"
                                        defaultValue={user?.email}
                                        required
                                        autoComplete="off"
                                        invalid={!!errors.email}
                                    />
                                </Field>
                            </div>
                            <fieldset className="flex flex-col gap-2">
                                <legend className="mb-1.5 text-sm font-medium text-zinc-800">Role</legend>
                                {roles.map((role) => (
                                    <label key={role} className="flex items-start gap-2 text-sm">
                                        <input
                                            type="radio"
                                            name="role"
                                            value={role}
                                            defaultChecked={(user?.role ?? 'staff') === role}
                                            className="mt-0.5"
                                        />
                                        <span>
                                            <span className="font-medium capitalize text-zinc-900">{role}</span>
                                            <span className="block text-xs text-zinc-500">{roleHints[role]}</span>
                                        </span>
                                    </label>
                                ))}
                                {errors.role && <p className="text-xs text-red-600">{errors.role}</p>}
                            </fieldset>
                            <div className="grid gap-4 sm:grid-cols-2">
                                <Field
                                    label="Password"
                                    htmlFor="password"
                                    error={errors.password}
                                    hint={user ? 'Leave blank to keep the current password.' : 'At least 8 characters.'}
                                >
                                    <Input
                                        id="password"
                                        name="password"
                                        type="password"
                                        required={!user}
                                        autoComplete="new-password"
                                        invalid={!!errors.password}
                                    />
                                </Field>
                                <Field
                                    label="Confirm password"
                                    htmlFor="password_confirmation"
                                    error={errors.password_confirmation}
                                >
                                    <Input
                                        id="password_confirmation"
                                        name="password_confirmation"
                                        type="password"
                                        required={!user}
                                        autoComplete="new-password"
                                    />
                                </Field>
                            </div>
                            <FormActions>
                                <LinkButton href="/users" variant="secondary">
                                    Cancel
                                </LinkButton>
                                <Button type="submit" disabled={processing}>
                                    {user ? 'Save user' : 'Create user'}
                                </Button>
                            </FormActions>
                        </>
                    )}
                </Form>
            </Card>
        </AppLayout>
    );
}

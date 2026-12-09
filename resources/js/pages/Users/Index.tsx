import { usePage } from '@inertiajs/react';

import DeleteButton from '@/components/DeleteButton';
import Pagination from '@/components/Pagination';
import { Badge, Card, LinkButton, PageHeader, Table, Td, Th } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { date } from '@/lib/format';
import type { Paginator, Role, User } from '@/types';

const roleTones: Record<Role, 'blue' | 'green' | 'gray'> = { admin: 'blue', manager: 'green', staff: 'gray' };

export default function Index({ users }: { users: Paginator<User> }) {
    const currentUser = usePage().props.auth.user;

    return (
        <AppLayout title="Users">
            <PageHeader
                title="Users"
                description="Who can sign in, and what they're allowed to do."
                actions={<LinkButton href="/users/create">New user</LinkButton>}
            />
            <Card>
                <Table>
                    <thead>
                        <tr>
                            <Th>Name</Th>
                            <Th>Email</Th>
                            <Th>Role</Th>
                            <Th>Joined</Th>
                            <Th>
                                <span className="sr-only">Actions</span>
                            </Th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100">
                        {users.data.map((user) => (
                            <tr key={user.id}>
                                <Td className="font-medium text-zinc-900">
                                    {user.name}
                                    {user.id === currentUser?.id && (
                                        <span className="ml-2 text-xs text-zinc-500">(you)</span>
                                    )}
                                </Td>
                                <Td>{user.email}</Td>
                                <Td>
                                    <Badge tone={roleTones[user.role]}>
                                        <span className="capitalize">{user.role}</span>
                                    </Badge>
                                </Td>
                                <Td className="text-zinc-500">{date(user.created_at)}</Td>
                                <Td className="text-right">
                                    <div className="flex justify-end gap-1">
                                        <LinkButton href={`/users/${user.id}/edit`} variant="ghost">
                                            Edit
                                        </LinkButton>
                                        {user.id !== currentUser?.id && (
                                            <DeleteButton href={`/users/${user.id}`} name={user.name} variant="ghost" />
                                        )}
                                    </div>
                                </Td>
                            </tr>
                        ))}
                    </tbody>
                </Table>
                <Pagination paginator={users} />
            </Card>
        </AppLayout>
    );
}

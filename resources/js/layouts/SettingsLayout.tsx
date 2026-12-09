import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';

export default function SettingsLayout({ title, children }: { title: string; children: ReactNode }) {
    const { url } = usePage();
    const tabs = [
        { label: 'Profile', href: '/settings/profile/edit' },
        { label: 'Password', href: '/settings/password/edit' },
    ];

    return (
        <AppLayout title={title}>
            <PageHeader title="Settings" description="Manage your account." />
            <div className="grid gap-6 md:grid-cols-[12rem_1fr]">
                <nav className="flex gap-1 md:flex-col" aria-label="Settings">
                    {tabs.map((tab) => (
                        <Link
                            key={tab.href}
                            href={tab.href}
                            aria-current={url.startsWith(tab.href) ? 'page' : undefined}
                            className={
                                'rounded-md px-3 py-2 text-sm ' +
                                (url.startsWith(tab.href)
                                    ? 'bg-white font-medium text-zinc-900 shadow-xs ring-1 ring-zinc-200'
                                    : 'text-zinc-600 hover:text-zinc-900')
                            }
                        >
                            {tab.label}
                        </Link>
                    ))}
                </nav>
                <div className="max-w-xl">{children}</div>
            </div>
        </AppLayout>
    );
}

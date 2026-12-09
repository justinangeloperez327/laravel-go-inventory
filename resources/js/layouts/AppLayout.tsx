import { Head, Link, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import FlashMessages from '@/components/FlashMessages';

interface NavItem {
    label: string;
    href: string;
    show?: boolean;
}

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { url, props } = usePage();
    const { user, can } = props.auth;
    const [open, setOpen] = useState(false);

    const sections: { heading: string; items: NavItem[] }[] = [
        {
            heading: 'Overview',
            items: [{ label: 'Dashboard', href: '/dashboard' }],
        },
        {
            heading: 'Inventory',
            items: [
                { label: 'Products', href: '/products' },
                { label: 'Warehouses', href: '/warehouses' },
                { label: 'Stock movements', href: '/stock-movements' },
                { label: 'Purchase orders', href: '/purchase-orders' },
            ],
        },
        {
            heading: 'Catalog',
            items: [
                { label: 'Categories', href: '/categories', show: can.manageInventory },
                { label: 'Units', href: '/units', show: can.manageInventory },
                { label: 'Suppliers', href: '/suppliers', show: can.manageInventory },
            ],
        },
        {
            heading: 'Administration',
            items: [
                { label: 'Activity log', href: '/activity', show: can.manageInventory },
                { label: 'Users', href: '/users', show: can.manageUsers },
            ],
        },
    ];

    const isActive = (href: string) => url === href || url.startsWith(href + '/') || url.startsWith(href + '?');

    const nav = (
        <nav className="flex flex-col gap-6 p-4" aria-label="Main">
            {sections.map((section) => {
                const items = section.items.filter((item) => item.show !== false);
                if (items.length === 0) {
                    return null;
                }

                return (
                    <div key={section.heading}>
                        <p className="mb-1 px-2 text-xs font-medium tracking-wide text-zinc-400 uppercase">
                            {section.heading}
                        </p>
                        <ul className="flex flex-col gap-0.5">
                            {items.map((item) => (
                                <li key={item.href}>
                                    <Link
                                        href={item.href}
                                        prefetch
                                        onClick={() => setOpen(false)}
                                        aria-current={isActive(item.href) ? 'page' : undefined}
                                        className={
                                            'block rounded-md px-2 py-1.5 text-sm ' +
                                            (isActive(item.href)
                                                ? 'bg-zinc-100 font-medium text-zinc-900'
                                                : 'text-zinc-600 hover:bg-zinc-50 hover:text-zinc-900')
                                        }
                                    >
                                        {item.label}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </div>
                );
            })}
        </nav>
    );

    return (
        <>
            <Head title={title} />
            <div className="min-h-screen bg-zinc-50 text-zinc-900">
                <aside className="fixed inset-y-0 left-0 hidden w-60 flex-col border-r border-zinc-200 bg-white lg:flex">
                    <Brand name={props.name} />
                    <div className="flex-1 overflow-y-auto">{nav}</div>
                </aside>

                {open && (
                    <div
                        className="fixed inset-0 z-40 lg:hidden"
                        role="dialog"
                        aria-modal="true"
                        aria-label="Navigation"
                    >
                        <div className="absolute inset-0 bg-zinc-900/30" onClick={() => setOpen(false)} />
                        <aside className="absolute inset-y-0 left-0 flex w-64 flex-col overflow-y-auto bg-white shadow-lg">
                            <Brand name={props.name} />
                            {nav}
                        </aside>
                    </div>
                )}

                <div className="lg:pl-60">
                    <header className="sticky top-0 z-30 flex h-14 items-center justify-between gap-4 border-b border-zinc-200 bg-white/95 px-4 backdrop-blur sm:px-6">
                        <button
                            type="button"
                            className="rounded-md p-2 text-zinc-600 hover:bg-zinc-100 lg:hidden"
                            onClick={() => setOpen(true)}
                            aria-label="Open navigation"
                        >
                            <svg className="size-5" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
                                <path
                                    fillRule="evenodd"
                                    d="M2 4.75A.75.75 0 0 1 2.75 4h14.5a.75.75 0 0 1 0 1.5H2.75A.75.75 0 0 1 2 4.75Zm0 5A.75.75 0 0 1 2.75 9h14.5a.75.75 0 0 1 0 1.5H2.75A.75.75 0 0 1 2 9.75Zm0 5a.75.75 0 0 1 .75-.75h14.5a.75.75 0 0 1 0 1.5H2.75a.75.75 0 0 1-.75-.75Z"
                                    clipRule="evenodd"
                                />
                            </svg>
                        </button>
                        <div className="ml-auto flex items-center gap-1 text-sm">
                            <Link
                                href="/settings/profile/edit"
                                className="rounded-md px-2 py-1.5 text-zinc-700 hover:bg-zinc-100"
                            >
                                <span className="font-medium">{user?.name}</span>
                                <span className="ml-2 hidden text-zinc-400 capitalize sm:inline">{user?.role}</span>
                            </Link>
                            <Link
                                href="/logout"
                                method="post"
                                as="button"
                                className="rounded-md px-2 py-1.5 text-zinc-500 hover:bg-zinc-100 hover:text-zinc-900"
                            >
                                Log out
                            </Link>
                        </div>
                    </header>

                    <main className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:py-8">
                        <FlashMessages />
                        {children}
                    </main>
                </div>
            </div>
        </>
    );
}

function Brand({ name }: { name: string }) {
    return (
        <Link
            href="/dashboard"
            className="flex h-14 items-center gap-2 border-b border-zinc-200 px-6 text-sm font-semibold"
        >
            <span
                className="grid size-7 place-items-center rounded-md bg-zinc-900 text-xs text-white"
                aria-hidden="true"
            >
                {name.slice(0, 1)}
            </span>
            {name}
        </Link>
    );
}

import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import FlashMessages from '@/components/FlashMessages';

export default function AuthLayout({
    title,
    description,
    children,
}: {
    title: string;
    description?: string;
    children: ReactNode;
}) {
    const { name } = usePage().props;

    return (
        <>
            <Head title={title} />
            <div className="flex min-h-screen flex-col items-center justify-center bg-zinc-50 px-4 py-12 text-zinc-900">
                <div className="w-full max-w-sm">
                    <p className="mb-8 text-center text-sm font-semibold tracking-wide text-zinc-500 uppercase">
                        {name}
                    </p>
                    <div className="rounded-lg border border-zinc-200 bg-white p-6 sm:p-8">
                        <h1 className="text-lg font-semibold">{title}</h1>
                        {description && <p className="mt-1 text-sm text-zinc-500">{description}</p>}
                        <div className="mt-6">
                            <FlashMessages />
                            {children}
                        </div>
                    </div>
                </div>
            </div>
        </>
    );
}

import { router } from '@inertiajs/react';
import type { FormEvent, ReactNode } from 'react';

import { Button, Input } from '@/components/ui';

// SearchForm submits its fields as the page's query string, keeping filters shareable as links.
export default function SearchForm({
    action,
    search,
    placeholder = 'Search…',
    children,
}: {
    action: string;
    search?: string;
    placeholder?: string;
    children?: ReactNode;
}) {
    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const data = Object.fromEntries(
            [...new FormData(event.currentTarget).entries()].filter(([, value]) => value !== ''),
        );
        router.get(action, data as Record<string, string>, { preserveState: true, replace: true });
    }

    return (
        <form
            onSubmit={submit}
            className="flex flex-col gap-2 border-b border-zinc-200 p-4 sm:flex-row sm:items-center"
            role="search"
        >
            {search !== undefined && (
                <Input
                    name="search"
                    type="search"
                    defaultValue={search}
                    placeholder={placeholder}
                    aria-label="Search"
                    className="sm:max-w-xs"
                />
            )}
            {children}
            <Button type="submit" variant="secondary">
                Filter
            </Button>
        </form>
    );
}

import { Link } from '@inertiajs/react';

import type { Paginator } from '@/types';

export default function Pagination<T>({ paginator }: { paginator: Paginator<T> }) {
    if (paginator.last_page <= 1) {
        return paginator.total > 0 ? (
            <div className="border-t border-zinc-200 px-4 py-3">
                <Summary paginator={paginator} />
            </div>
        ) : null;
    }

    return (
        <nav
            className="flex flex-col gap-3 border-t border-zinc-200 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
            aria-label="Pagination"
        >
            <Summary paginator={paginator} />
            <div className="flex flex-wrap gap-1">
                {paginator.links.map((link, index) =>
                    link.url ? (
                        <Link
                            key={index}
                            href={link.url}
                            preserveScroll
                            className={
                                'rounded-md px-2.5 py-1 text-sm ' +
                                (link.active ? 'bg-zinc-900 text-white' : 'text-zinc-600 hover:bg-zinc-100')
                            }
                            aria-current={link.active ? 'page' : undefined}
                            dangerouslySetInnerHTML={{ __html: link.label }}
                        />
                    ) : (
                        <span
                            key={index}
                            className="px-2.5 py-1 text-sm text-zinc-400"
                            dangerouslySetInnerHTML={{ __html: link.label }}
                        />
                    ),
                )}
            </div>
        </nav>
    );
}

function Summary<T>({ paginator }: { paginator: Paginator<T> }) {
    return (
        <p className="text-sm text-zinc-500">
            Showing {paginator.from}–{paginator.to} of {paginator.total}
        </p>
    );
}

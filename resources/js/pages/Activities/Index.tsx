import Pagination from '@/components/Pagination';
import { Card, EmptyState, PageHeader } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { dateTime } from '@/lib/format';
import type { Activity, Paginator } from '@/types';

export default function Index({ activities }: { activities: Paginator<Activity> }) {
    return (
        <AppLayout title="Activity log">
            <PageHeader title="Activity log" description="An audit trail of changes made by your team." />
            <Card>
                {activities.data.length === 0 ? (
                    <EmptyState title="No activity yet" />
                ) : (
                    <ul className="divide-y divide-zinc-100">
                        {activities.data.map((activity) => (
                            <li
                                key={activity.id}
                                className="flex flex-col gap-1 px-4 py-3 sm:flex-row sm:items-baseline sm:justify-between"
                            >
                                <div>
                                    <p className="text-sm text-zinc-900">{activity.description}</p>
                                    <p className="text-xs text-zinc-500">
                                        {activity.user?.name ?? 'System'} ·{' '}
                                        <span className="font-mono">{activity.action}</span>
                                    </p>
                                </div>
                                <time className="shrink-0 text-xs text-zinc-500" dateTime={activity.created_at}>
                                    {dateTime(activity.created_at)}
                                </time>
                            </li>
                        ))}
                    </ul>
                )}
                <Pagination paginator={activities} />
            </Card>
        </AppLayout>
    );
}

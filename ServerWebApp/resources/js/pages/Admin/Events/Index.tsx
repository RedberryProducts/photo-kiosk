import { CalendarDays, Plus } from 'lucide-react';
import { EmptyState, MainBadge, PageHeading, Panel, PanelLink, PrimaryLink, rowClass } from '@/components/admin/panel';
import AdminLayout from '@/layouts/AdminLayout';
import { type EventRecord, displayDate, eventStatus } from '@/types/admin';

export default function Events({ events, now }: { events: EventRecord[] | null; now: string }) {
    return (
        <AdminLayout title="Events">
            <PageHeading
                action={
                    <PrimaryLink href="/admin/events/create">
                        <Plus aria-hidden="true" /> New event
                    </PrimaryLink>
                }
                description="Schedule events, assign kiosks, and review participation history."
                title="Events"
            />
            <Panel title="All events">
                {events?.length ? (
                    <ul>
                        {events.map((event) => (
                            <li className={rowClass} key={event.id}>
                                <div className="flex min-w-0 items-center gap-3">
                                    <CalendarDays
                                        aria-hidden="true"
                                        className="size-5 shrink-0 text-[var(--admin-accent)]"
                                    />
                                    <div className="grid min-w-0 gap-1">
                                        <PanelLink href={`/admin/events/${event.id}`}>{event.name}</PanelLink>
                                        <span className="text-sm text-[var(--admin-muted)]">
                                            {displayDate(event.starts_at)} – {displayDate(event.ends_at)}
                                        </span>
                                    </div>
                                </div>
                                <div className="flex items-center gap-2">
                                    {event.is_main && <MainBadge />}
                                    <span className="rounded-full bg-[var(--admin-accent-soft)] px-3 py-1 text-xs font-semibold text-[var(--admin-accent)]">
                                        {eventStatus(event, now)}
                                    </span>
                                </div>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <EmptyState>No events have been created.</EmptyState>
                )}
            </Panel>
        </AdminLayout>
    );
}

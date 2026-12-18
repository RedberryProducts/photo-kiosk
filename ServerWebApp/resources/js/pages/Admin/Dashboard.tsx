import { ArrowRight, CalendarDays, Link2, Monitor, Plus } from 'lucide-react';
import { EmptyState, PageHeading, Panel, PanelLink, PrimaryLink, rowClass } from '@/components/admin/panel';
import AdminLayout from '@/layouts/AdminLayout';
import { type EventRecord, displayDate, eventStatus } from '@/types/admin';

interface Props {
    kiosk_count: number;
    assignment_count: number;
    events: EventRecord[] | null;
    now: string;
}

export default function Dashboard({ kiosk_count, assignment_count, events, now }: Props) {
    const metrics = [
        { title: 'Registered kiosks', value: kiosk_count, href: '/admin/kiosks', link: 'Manage kiosks', icon: Monitor },
        {
            title: 'Assigned kiosks',
            value: assignment_count,
            href: '/admin/events',
            link: 'Manage events',
            icon: Link2,
        },
    ];

    return (
        <AdminLayout title="Admin dashboard">
            <PageHeading
                action={
                    <PrimaryLink href="/admin/events/create">
                        <Plus aria-hidden="true" /> New event
                    </PrimaryLink>
                }
                description="Manage your photo kiosks and the events they serve."
                title="Dashboard"
            />
            <div className="grid gap-4 sm:grid-cols-2">
                {metrics.map(({ title, value, href, link, icon: Icon }) => (
                    <section
                        className="grid gap-4 rounded-2xl border border-[var(--admin-border)] bg-[var(--admin-surface)] p-5 sm:p-6"
                        key={title}
                    >
                        <div className="flex items-start justify-between gap-4">
                            <div className="grid gap-2">
                                <h2 className="text-sm font-semibold text-[var(--admin-muted)]">{title}</h2>
                                <strong className="text-3xl font-semibold tracking-tight tabular-nums">{value}</strong>
                            </div>
                            <span className="grid size-10 place-items-center rounded-xl bg-[var(--admin-accent-soft)] text-[var(--admin-accent)]">
                                <Icon aria-hidden="true" className="size-5" />
                            </span>
                        </div>
                        <div className="text-sm">
                            <PanelLink href={href}>
                                {link} <ArrowRight aria-hidden="true" className="inline size-4" />
                            </PanelLink>
                        </div>
                    </section>
                ))}
            </div>
            <Panel action={<PanelLink href="/admin/events">All events</PanelLink>} title="Ongoing and upcoming events">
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
                                        <time className="text-sm text-[var(--admin-muted)]" dateTime={event.starts_at}>
                                            {displayDate(event.starts_at)}
                                        </time>
                                    </div>
                                </div>
                                <span className="rounded-full bg-[var(--admin-accent-soft)] px-3 py-1 text-xs font-semibold text-[var(--admin-accent)]">
                                    {eventStatus(event, now)}
                                </span>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <EmptyState>There are no ongoing or upcoming events.</EmptyState>
                )}
            </Panel>
        </AdminLayout>
    );
}

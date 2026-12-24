import { Form, Link, useForm } from '@inertiajs/react';
import { Pencil, Trash2, Unlink } from 'lucide-react';
import type { FormEvent } from 'react';
import KioskPicker from '@/components/admin/KioskPicker';
import { EmptyState, MainBadge, PageHeading, Panel, PanelLink, primaryClass, rowClass } from '@/components/admin/panel';
import { Button } from '@/components/ui/button';
import AdminLayout from '@/layouts/AdminLayout';
import { type Assignment, type EventRecord, type Kiosk, displayDate, eventStatus } from '@/types/admin';

interface Props {
    event: EventRecord;
    assignments: Assignment[] | null;
    available_kiosks: Kiosk[] | null;
    now: string;
}

function AssignKiosks({ href, kiosks }: { href: string; kiosks: Kiosk[] }) {
    const form = useForm({ kiosk_ids: [] as number[] });

    function assign(submission: FormEvent<HTMLFormElement>) {
        submission.preventDefault();
        form.post(`${href}/assignments`, { preserveScroll: true, onSuccess: () => form.reset() });
    }

    return (
        <form className="grid gap-4 border-t border-[var(--admin-border)] p-5 sm:p-6" onSubmit={assign}>
            <KioskPicker
                error={form.errors.kiosk_ids}
                kiosks={kiosks}
                onChange={(ids) => form.setData('kiosk_ids', ids)}
                selected={form.data.kiosk_ids}
            />
            <div>
                <Button
                    className={primaryClass}
                    disabled={form.processing || form.data.kiosk_ids.length === 0}
                    size="lg"
                    type="submit"
                >
                    Assign selected kiosks
                </Button>
            </div>
        </form>
    );
}

export default function ShowEvent({ event, assignments, available_kiosks, now }: Props) {
    const href = `/admin/events/${event.id}`;
    const status = eventStatus(event, now);
    const current = (assignment: Assignment) =>
        !assignment.detached_at && Date.parse(assignment.expires_at) > Date.parse(now);
    const active = assignments?.filter(current) ?? [];
    const history = assignments?.filter((assignment) => !current(assignment)) ?? [];

    return (
        <AdminLayout title={event.name}>
            <div className="text-sm">
                <PanelLink href="/admin/events">Back to events</PanelLink>
            </div>
            <PageHeading
                action={
                    <div className="flex items-center gap-3">
                        {event.is_main && <MainBadge />}
                        <Button asChild className="rounded-xl" size="lg" variant="outline">
                            <Link href={`${href}/edit`}>
                                <Pencil aria-hidden="true" /> Edit event
                            </Link>
                        </Button>
                    </div>
                }
                description={`${displayDate(event.starts_at)} – ${displayDate(event.ends_at)} · ${status}`}
                title={event.name}
            />
            <Panel title="Assigned kiosks">
                {active.length ? (
                    <ul>
                        {active.map((assignment) => (
                            <li className={rowClass} key={assignment.id}>
                                <div className="grid gap-1">
                                    <strong>{assignment.kiosk?.name}</strong>
                                    <span className="text-sm text-[var(--admin-muted)]">
                                        Expires {displayDate(assignment.expires_at)}
                                    </span>
                                </div>
                                <Form
                                    action={`${href}/assignments/${assignment.id}`}
                                    method="delete"
                                    options={{ preserveScroll: true }}
                                >
                                    {({ processing }) => (
                                        <Button
                                            aria-label={`Detach ${assignment.kiosk?.name}`}
                                            className="cursor-pointer rounded-xl"
                                            disabled={processing}
                                            type="submit"
                                            variant="outline"
                                        >
                                            <Unlink aria-hidden="true" /> Detach
                                        </Button>
                                    )}
                                </Form>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <EmptyState>No kiosks are currently assigned.</EmptyState>
                )}
            </Panel>
            {status !== 'Ended' && (
                <Panel title="Assign kiosks">
                    <AssignKiosks href={href} kiosks={available_kiosks ?? []} />
                </Panel>
            )}
            <Panel title="Kiosk history">
                {history.length ? (
                    <ul>
                        {history.map((assignment) => {
                            const detached =
                                assignment.detached_at &&
                                Date.parse(assignment.detached_at) < Date.parse(assignment.expires_at);
                            return (
                                <li className={rowClass} key={assignment.id}>
                                    <div className="grid gap-1">
                                        <strong>{assignment.kiosk?.name}</strong>
                                        <span className="text-sm text-[var(--admin-muted)]">
                                            Assigned {displayDate(assignment.assigned_at)}
                                        </span>
                                    </div>
                                    <span className="text-sm text-[var(--admin-muted)]">
                                        {detached ? 'Detached' : 'Expired'}{' '}
                                        {displayDate(assignment.detached_at ?? assignment.expires_at)}
                                    </span>
                                </li>
                            );
                        })}
                    </ul>
                ) : (
                    <EmptyState>No past kiosk assignments.</EmptyState>
                )}
            </Panel>
            <Form
                action={href}
                className="justify-self-start"
                method="delete"
                onBefore={() =>
                    window.confirm(
                        `Delete “${event.name}”? Assigned kiosks will immediately lose upload access for this event.`,
                    )
                }
            >
                {({ processing }) => (
                    <Button
                        className="cursor-pointer rounded-xl"
                        disabled={processing}
                        type="submit"
                        variant="destructive"
                    >
                        <Trash2 aria-hidden="true" /> Delete event
                    </Button>
                )}
            </Form>
        </AdminLayout>
    );
}

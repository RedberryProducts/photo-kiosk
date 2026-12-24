import { useForm } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';
import EventDateTimeField from '@/components/admin/EventDateTimeField';
import KioskPicker from '@/components/admin/KioskPicker';
import { FieldError, PageHeading, Panel, PanelLink, fieldClass, primaryClass } from '@/components/admin/panel';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useModal } from '@/gallery/useModal';
import AdminLayout from '@/layouts/AdminLayout';
import type { EventRecord, Kiosk } from '@/types/admin';

// Lets a button’s label wrap rather than overflow a narrow dialog when the text is enlarged.
const wrappingButtonClass = 'h-auto min-h-9 max-w-full py-1.5 whitespace-normal';

function localInputValue(value?: string) {
    if (!value) return '';
    const date = new Date(value);
    const local = new Date(date.getTime() - date.getTimezoneOffset() * 60_000);
    return local.toISOString().slice(0, 16);
}

export default function EventEditor({
    event,
    available_kiosks,
}: {
    event?: EventRecord;
    available_kiosks?: Kiosk[] | null;
}) {
    // Kept from when the form opened: a failed save refreshes the event, but the checkbox still shows the old value.
    const [wasMain] = useState(event?.is_main ?? false);
    const form = useForm({
        name: event?.name ?? '',
        starts_at: localInputValue(event?.starts_at),
        ends_at: localInputValue(event?.ends_at),
        kiosk_ids: [] as number[],
        face_search: event?.face_search ?? false,
        is_main: wasMain,
    });
    const [confirming, setConfirming] = useState(false);
    const dialog = useModal(confirming, () => setConfirming(false));
    const back = event ? `/admin/events/${event.id}` : '/admin/events';
    const title = event ? 'Edit event' : 'New event';

    function save(submission: FormEvent<HTMLFormElement>) {
        submission.preventDefault();
        const startsAt = new Date(form.data.starts_at);
        const endsAt = new Date(form.data.ends_at);
        const errors: Partial<Record<'starts_at' | 'ends_at', string>> = {};
        if (!Number.isFinite(startsAt.getTime())) errors.starts_at = 'Choose a start date and time.';
        if (!Number.isFinite(endsAt.getTime())) errors.ends_at = 'Choose an end date and time.';
        if (Object.keys(errors).length) {
            form.setError(errors);
            return;
        }
        if (form.data.is_main && !wasMain) {
            setConfirming(true);
            return;
        }

        submit();
    }

    function submit() {
        setConfirming(false);
        form.transform((values) => ({
            ...values,
            // Sent only when changed, so saving an old form doesn’t undo another admin’s choice.
            is_main: values.is_main === wasMain ? undefined : values.is_main,
            starts_at: new Date(values.starts_at).toISOString(),
            ends_at: new Date(values.ends_at).toISOString(),
        }));
        if (event) form.put(back);
        else form.post('/admin/events');
    }

    return (
        <AdminLayout title={title}>
            <div className="text-sm">
                <PanelLink href={back}>{event ? 'Back to event' : 'Back to events'}</PanelLink>
            </div>
            <PageHeading title={title} />
            <Panel title="Event details">
                <form className="grid gap-5 border-t border-[var(--admin-border)] p-5 sm:p-6" onSubmit={save}>
                    <div className="grid gap-2">
                        <Label htmlFor="event-name">Event name</Label>
                        <Input
                            aria-invalid={Boolean(form.errors.name)}
                            className={fieldClass}
                            id="event-name"
                            maxLength={120}
                            name="name"
                            onChange={(change) => form.setData('name', change.target.value)}
                            required
                            value={form.data.name}
                        />
                        <FieldError>{form.errors.name}</FieldError>
                    </div>
                    <div className="grid gap-4 md:grid-cols-2">
                        <EventDateTimeField
                            error={form.errors.starts_at}
                            id="starts-at"
                            label="Starts at"
                            onChange={(value) => {
                                form.setData('starts_at', value);
                                form.clearErrors('starts_at');
                            }}
                            value={form.data.starts_at}
                        />
                        <EventDateTimeField
                            error={form.errors.ends_at}
                            id="ends-at"
                            label="Ends at"
                            onChange={(value) => {
                                form.setData('ends_at', value);
                                form.clearErrors('ends_at');
                            }}
                            value={form.data.ends_at}
                        />
                    </div>
                    <p className="text-sm text-[var(--admin-muted)]">Dates and times use your local time zone.</p>
                    <div className="grid gap-1">
                        <label className="flex items-center gap-3 text-sm font-medium" htmlFor="face-search">
                            <input
                                checked={form.data.face_search}
                                className="size-4 accent-[var(--admin-accent)]"
                                id="face-search"
                                name="face_search"
                                onChange={(change) => form.setData('face_search', change.target.checked)}
                                type="checkbox"
                            />
                            Let guests find their photos by face
                        </label>
                        <p className="pl-7 text-sm text-[var(--admin-muted)]">
                            Shows “Which one are you?” under each visit and the selfie search. Turn it on only once
                            guests have been told and agreed.
                        </p>
                    </div>
                    <div className="grid gap-1">
                        <label className="flex items-center gap-3 text-sm font-medium" htmlFor="is-main">
                            <input
                                aria-describedby="is-main-help"
                                checked={form.data.is_main}
                                className="size-4 accent-[var(--admin-accent)]"
                                id="is-main"
                                name="is_main"
                                onChange={(change) => form.setData('is_main', change.target.checked)}
                                type="checkbox"
                            />
                            Main event
                        </label>
                        <p className="pl-7 text-sm text-[var(--admin-muted)]" id="is-main-help">
                            The landing page opens this event’s gallery. Replaces the current main event.
                        </p>
                    </div>
                    {!event && (
                        <KioskPicker
                            error={form.errors.kiosk_ids}
                            kiosks={available_kiosks ?? []}
                            onChange={(ids) => form.setData('kiosk_ids', ids)}
                            selected={form.data.kiosk_ids}
                        />
                    )}
                    <div>
                        <Button className={primaryClass} disabled={form.processing} size="lg" type="submit">
                            {event ? 'Save changes' : 'Create event'}
                        </Button>
                    </div>
                </form>
            </Panel>
            <dialog
                aria-describedby="main-event-description"
                aria-labelledby="main-event-title"
                className="m-auto w-[min(28rem,calc(100%-2rem))] rounded-2xl border border-[var(--admin-border)] bg-[var(--admin-surface)] p-6 text-inherit backdrop:bg-black/60"
                ref={dialog}
            >
                <h2 className="text-lg font-bold tracking-tight" id="main-event-title">
                    Make this the main event?
                </h2>
                <p className="mt-2 text-sm leading-6 text-[var(--admin-muted)]" id="main-event-description">
                    The landing page will open this event’s gallery. If another event is main now, this one replaces it.
                </p>
                <div className="mt-6 flex flex-wrap justify-end gap-3">
                    <Button
                        className={`cursor-pointer rounded-xl ${wrappingButtonClass}`}
                        onClick={() => setConfirming(false)}
                        size="lg"
                        type="button"
                        variant="outline"
                    >
                        Cancel
                    </Button>
                    <Button
                        className={`${primaryClass} ${wrappingButtonClass}`}
                        onClick={submit}
                        size="lg"
                        type="button"
                    >
                        Make main event
                    </Button>
                </div>
            </dialog>
        </AdminLayout>
    );
}

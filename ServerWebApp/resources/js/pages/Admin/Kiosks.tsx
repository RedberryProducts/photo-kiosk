import { Form, usePage } from '@inertiajs/react';
import { CloudDownload, Copy, Monitor, Pencil, Plus, RotateCw, Terminal, Trash2 } from 'lucide-react';
import { type ReactNode, useRef, useState } from 'react';
import {
    EmptyState,
    FieldError,
    PageHeading,
    Panel,
    PanelLink,
    fieldClass,
    primaryClass,
    rowClass,
} from '@/components/admin/panel';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import AdminLayout from '@/layouts/AdminLayout';
import { Session } from '@/terminal/Session';
import { type Assignment, type Kiosk, displayDate } from '@/types/admin';

function KioskToken({ token }: { token: string }) {
    const [copyStatus, setCopyStatus] = useState('');

    async function copyToken() {
        try {
            await navigator.clipboard.writeText(token);
            setCopyStatus('Token copied.');
        } catch {
            setCopyStatus('Select the token to copy it manually.');
        }
    }

    return (
        <section className="grid gap-3 rounded-2xl border border-[var(--admin-accent-border)] bg-[var(--admin-accent-soft)] p-5 sm:p-6">
            <h2 className="font-bold">Kiosk token</h2>
            <p className="text-sm text-[var(--admin-muted)]">
                Copy this token into the kiosk configuration. It is displayed once.
            </p>
            <div className="flex flex-wrap gap-2">
                <Input
                    aria-label="Generated kiosk token"
                    className={`${fieldClass} min-w-0 flex-1 font-mono`}
                    onFocus={(event) => event.currentTarget.select()}
                    readOnly
                    value={token}
                />
                <Button className="h-10 cursor-pointer rounded-xl" onClick={copyToken} type="button" variant="outline">
                    <Copy aria-hidden="true" /> Copy token
                </Button>
            </div>
            <p aria-live="polite" className="text-sm text-[var(--admin-muted)]">
                {copyStatus}
            </p>
        </section>
    );
}

function PaperPrinting({ kiosk }: { kiosk: Kiosk }) {
    const enabled = !kiosk.printing_disabled;
    return (
        <Form action={`/admin/kiosks/${kiosk.id}/printing`} method="put" options={{ preserveScroll: true }}>
            {({ processing, errors }) => (
                <>
                    <input name="mode" type="hidden" value={enabled ? 'off' : 'on'} />
                    <button
                        aria-checked={enabled}
                        aria-label={`Paper printing for ${kiosk.name}`}
                        className="flex cursor-pointer items-center gap-2 text-sm font-medium disabled:opacity-50"
                        disabled={processing}
                        role="switch"
                        type="submit"
                    >
                        Paper printing
                        <span
                            className={`flex h-5 w-9 rounded-full p-0.5 ${enabled ? 'justify-end bg-emerald-700' : 'bg-zinc-500'}`}
                        >
                            <span className="size-4 rounded-full bg-white" />
                        </span>
                        {enabled ? 'On' : 'Off'}
                    </button>
                    <FieldError>{errors.mode}</FieldError>
                </>
            )}
        </Form>
    );
}

function KioskName({ kiosk }: { kiosk: Kiosk }) {
    const [editing, setEditing] = useState(false);

    if (!editing) {
        return (
            <div className="flex min-w-0 items-center gap-3 font-semibold">
                <Monitor aria-hidden="true" className="size-5 shrink-0 text-[var(--admin-accent)]" />
                <span className="wrap-anywhere">{kiosk.name}</span>
                <Button
                    aria-label={`Rename ${kiosk.name}`}
                    onClick={() => setEditing(true)}
                    size="sm"
                    type="button"
                    variant="outline"
                >
                    <Pencil aria-hidden="true" /> Rename
                </Button>
            </div>
        );
    }

    return (
        <Form
            action={`/admin/kiosks/${kiosk.id}`}
            className="grid gap-1"
            method="put"
            onSuccess={() => setEditing(false)}
            options={{ preserveScroll: true }}
        >
            {({ errors, processing }) => (
                <>
                    <div className="flex flex-wrap items-center gap-2">
                        <Input
                            aria-invalid={Boolean(errors.name)}
                            aria-label={`New name for ${kiosk.name}`}
                            autoFocus
                            className={`${fieldClass} w-56 max-w-full`}
                            defaultValue={kiosk.name}
                            maxLength={120}
                            name="name"
                            required
                        />
                        <Button className={primaryClass} disabled={processing} size="sm" type="submit">
                            {processing ? 'Saving…' : 'Save'}
                        </Button>
                        <Button
                            disabled={processing}
                            onClick={() => setEditing(false)}
                            size="sm"
                            type="button"
                            variant="outline"
                        >
                            Cancel
                        </Button>
                    </div>
                    <FieldError>{errors.name}</FieldError>
                </>
            )}
        </Form>
    );
}

type CommandButtonProps = {
    kiosk: Kiosk;
    // The last part of the URL, which is also the name of the server's error.
    command: 'reboot' | 'deploy';
    label: string;
    icon: ReactNode;
    question: string;
};

// Sends one command to the kiosk after the admin confirms it.
function CommandButton({ kiosk, command, label, icon, question }: CommandButtonProps) {
    return (
        <Form
            action={`/admin/kiosks/${kiosk.id}/${command}`}
            className="grid gap-1"
            method="post"
            onBefore={() => window.confirm(`${question} Any photo session or print in progress will be lost.`)}
            options={{ preserveScroll: true }}
        >
            {({ errors, processing }) => (
                <>
                    <Button
                        aria-label={`${label} ${kiosk.name}`}
                        disabled={processing}
                        size="sm"
                        type="submit"
                        variant="outline"
                    >
                        {icon} {processing ? 'Sending…' : label}
                    </Button>
                    <FieldError>{errors[command]}</FieldError>
                </>
            )}
        </Form>
    );
}

// The word the admin must type before the delete button unlocks.
const deleteWord = 'Delete';

function DeleteButton({ kiosk }: { kiosk: Kiosk }) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [typed, setTyped] = useState('');
    const inputId = `delete-kiosk-${kiosk.id}`;

    return (
        <>
            <Button
                aria-label={`Delete ${kiosk.name}`}
                onClick={() => dialog.current?.showModal()}
                size="sm"
                type="button"
                variant="destructive"
            >
                <Trash2 aria-hidden="true" /> Delete
            </Button>
            <dialog
                aria-labelledby={`${inputId}-title`}
                className="m-auto w-[calc(100%-2rem)] max-w-md rounded-2xl border border-[var(--admin-border)] bg-[var(--admin-surface)] p-6 text-left text-inherit backdrop:bg-black/50"
                onClose={() => setTyped('')}
                ref={dialog}
            >
                <Form
                    action={`/admin/kiosks/${kiosk.id}`}
                    className="grid gap-4"
                    method="delete"
                    options={{ preserveScroll: true }}
                >
                    {({ processing }) => (
                        <>
                            <h2 className="text-lg font-bold" id={`${inputId}-title`}>
                                Delete {kiosk.name}?
                            </h2>
                            <p className="text-sm text-[var(--admin-muted)]">
                                Its token stops working at once and it is detached from its event. Photos it already
                                took are kept. This cannot be undone.
                            </p>
                            <div className="grid gap-2">
                                <Label htmlFor={inputId}>
                                    Type <span className="font-mono font-bold">{deleteWord}</span> to confirm
                                </Label>
                                <Input
                                    autoComplete="off"
                                    className={fieldClass}
                                    id={inputId}
                                    onChange={(event) => setTyped(event.currentTarget.value)}
                                    value={typed}
                                />
                            </div>
                            <div className="flex justify-end gap-2">
                                <Button onClick={() => dialog.current?.close()} type="button" variant="outline">
                                    Cancel
                                </Button>
                                <Button
                                    disabled={processing || typed.toLowerCase() !== deleteWord.toLowerCase()}
                                    type="submit"
                                    variant="destructive"
                                >
                                    <Trash2 aria-hidden="true" /> {processing ? 'Deleting…' : 'Delete kiosk'}
                                </Button>
                            </div>
                        </>
                    )}
                </Form>
            </dialog>
        </>
    );
}

export default function Kiosks({ kiosks, assignments }: { kiosks: Kiosk[] | null; assignments: Assignment[] | null }) {
    const { flash } = usePage();
    const [terminalKioskId, setTerminalKioskId] = useState<number | null>(null);
    const terminalKiosk = kiosks?.find((kiosk) => kiosk.id === terminalKioskId);
    const token = flash.kiosk_token;
    const byKiosk = new Map(assignments?.map((assignment) => [assignment.kiosk_id, assignment]));

    return (
        <AdminLayout title="Kiosks">
            <PageHeading description="Register kiosks and see which events they’re assigned to." title="Kiosks" />
            {typeof token === 'string' && <KioskToken key={token} token={token} />}
            {typeof flash.kiosk_notice === 'string' && (
                <p
                    className="rounded-xl border border-[var(--admin-accent-border)] bg-[var(--admin-accent-soft)] px-5 py-3 text-sm"
                    role="status"
                >
                    {flash.kiosk_notice}
                </p>
            )}
            <Panel title="Add kiosk">
                <Form
                    action="/admin/kiosks"
                    className="grid gap-3 border-t border-[var(--admin-border)] p-5 sm:p-6"
                    method="post"
                    resetOnSuccess
                >
                    {({ errors, processing }) => (
                        <>
                            <Label htmlFor="kiosk-name">Kiosk name</Label>
                            <div className="flex flex-wrap gap-3">
                                <Input
                                    aria-invalid={Boolean(errors.name)}
                                    className={`${fieldClass} max-w-md`}
                                    id="kiosk-name"
                                    maxLength={120}
                                    name="name"
                                    required
                                />
                                <Button className={`${primaryClass} h-10`} disabled={processing} type="submit">
                                    <Plus aria-hidden="true" /> Add kiosk
                                </Button>
                            </div>
                            <FieldError>{errors.name}</FieldError>
                        </>
                    )}
                </Form>
            </Panel>
            <Panel title="Registered kiosks">
                {kiosks?.length ? (
                    <ul>
                        {kiosks.map((kiosk) => {
                            const assignment = byKiosk.get(kiosk.id);
                            return (
                                <li className={rowClass} key={kiosk.id}>
                                    <div className="grid gap-2">
                                        <KioskName kiosk={kiosk} />
                                        <PaperPrinting kiosk={kiosk} />
                                    </div>
                                    <div className="flex flex-wrap items-center gap-4">
                                        <span className="grid gap-1 text-sm text-[var(--admin-muted)] sm:text-right">
                                            {assignment?.event ? (
                                                <>
                                                    <PanelLink href={`/admin/events/${assignment.event_id}`}>
                                                        {assignment.event.name}
                                                    </PanelLink>
                                                    <span>Expires {displayDate(assignment.expires_at)}</span>
                                                </>
                                            ) : (
                                                'Unassigned'
                                            )}
                                        </span>
                                        <Button
                                            aria-expanded={terminalKiosk?.id === kiosk.id}
                                            aria-label={`Terminal for ${kiosk.name}`}
                                            onClick={() =>
                                                setTerminalKioskId((open) => (open === kiosk.id ? null : kiosk.id))
                                            }
                                            size="sm"
                                            type="button"
                                            variant="outline"
                                        >
                                            <Terminal aria-hidden="true" /> Terminal
                                        </Button>
                                        <CommandButton
                                            command="reboot"
                                            icon={<RotateCw aria-hidden="true" />}
                                            kiosk={kiosk}
                                            label="Reboot"
                                            question={`Reboot ${kiosk.name} now?`}
                                        />
                                        <CommandButton
                                            command="deploy"
                                            icon={<CloudDownload aria-hidden="true" />}
                                            kiosk={kiosk}
                                            label="Force deploy"
                                            question={`Install the latest release on ${kiosk.name} now?`}
                                        />
                                        <DeleteButton kiosk={kiosk} />
                                    </div>
                                </li>
                            );
                        })}
                    </ul>
                ) : (
                    <EmptyState>No kiosks have been registered.</EmptyState>
                )}
            </Panel>
            {terminalKiosk && (
                <div className="pb-[60vh]">
                    <Session key={terminalKiosk.id} kiosk={terminalKiosk} onClose={() => setTerminalKioskId(null)} />
                </div>
            )}
        </AdminLayout>
    );
}

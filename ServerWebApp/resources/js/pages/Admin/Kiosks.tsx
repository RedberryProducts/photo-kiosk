import { Form, Link, usePage } from '@inertiajs/react';
import { Copy, MessageSquare, Monitor, Plus, Printer, RotateCw, Terminal, X } from 'lucide-react';
import { useState } from 'react';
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
import { type Assignment, type Kiosk, displayDate, paperLow } from '@/types/admin';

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

function RebootButton({ kiosk }: { kiosk: Kiosk }) {
    return (
        <Form
            action={`/admin/kiosks/${kiosk.id}/reboot`}
            className="grid gap-1"
            method="post"
            onBefore={() =>
                window.confirm(`Reboot ${kiosk.name} now? Any photo session or print in progress will be lost.`)
            }
            options={{ preserveScroll: true }}
        >
            {({ errors, processing }) => (
                <>
                    <Button
                        aria-label={`Reboot ${kiosk.name}`}
                        disabled={processing}
                        size="sm"
                        type="submit"
                        variant="outline"
                    >
                        <RotateCw aria-hidden="true" /> {processing ? 'Sending…' : 'Reboot'}
                    </Button>
                    <FieldError>{errors.reboot}</FieldError>
                </>
            )}
        </Form>
    );
}

function PaperRefilledButton({ kiosk }: { kiosk: Kiosk }) {
    return (
        <Form
            action={`/admin/kiosks/${kiosk.id}/refill`}
            method="post"
            onBefore={() =>
                window.confirm(`Start counting prints from zero on ${kiosk.name}? Do this after loading paper.`)
            }
            options={{ preserveScroll: true }}
        >
            {({ processing }) => (
                <Button
                    aria-label={`Paper refilled in ${kiosk.name}`}
                    disabled={processing}
                    size="sm"
                    type="submit"
                    variant="outline"
                >
                    <Printer aria-hidden="true" /> Paper refilled
                </Button>
            )}
        </Form>
    );
}

function PaperSettings({ kiosk }: { kiosk: Kiosk }) {
    const low = paperLow(kiosk);
    const [phones, setPhones] = useState(kiosk.sms_phones);

    function changePhone(index: number, value: string) {
        setPhones((current) => current.map((phone, i) => (i === index ? value : phone)));
    }

    const sectionLabel = 'text-xs font-semibold uppercase tracking-wide text-muted-foreground';
    const hint = 'text-xs text-muted-foreground';

    return (
        <div className="basis-full overflow-hidden rounded-xl border border-[var(--admin-accent-border)] bg-[var(--admin-accent-soft)]">
            <div className="flex flex-wrap items-center gap-3 border-b border-[var(--admin-accent-border)] px-4 py-3 text-sm">
                <span className="font-semibold">
                    {kiosk.print_limit === null
                        ? `${kiosk.printed_count} printed`
                        : `${kiosk.printed_count} / ${kiosk.print_limit} printed`}
                </span>
                {low && (
                    <span className="rounded-full bg-[#b93825] px-2.5 py-0.5 text-xs font-bold text-white">Low</span>
                )}
                <div className="ml-auto flex flex-wrap items-center gap-2">
                    {kiosk.sms_phones.length > 0 && (
                        <Button asChild size="sm" variant="outline">
                            <Link href={`/admin/kiosks/${kiosk.id}/test-sms`} preserveScroll>
                                <MessageSquare aria-hidden="true" /> Send test SMS
                            </Link>
                        </Button>
                    )}
                    <PaperRefilledButton kiosk={kiosk} />
                </div>
            </div>
            <Form
                action={`/admin/kiosks/${kiosk.id}`}
                method="put"
                options={{ preserveScroll: true }}
                transform={(data) => ({
                    ...data,
                    sms_phones: phones,
                    print_limit: data.print_limit === '' ? null : Number(data.print_limit),
                    print_warn_at: Number(data.print_warn_at),
                })}
            >
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-6 p-4 md:grid-cols-2">
                            <section className="grid content-start gap-4">
                                <h3 className={sectionLabel}>Paper</h3>
                                <div className="grid gap-1.5">
                                    <Label htmlFor={`print-limit-${kiosk.id}`}>Print limit</Label>
                                    <Input
                                        aria-invalid={Boolean(errors.print_limit)}
                                        className={fieldClass}
                                        defaultValue={kiosk.print_limit ?? ''}
                                        id={`print-limit-${kiosk.id}`}
                                        min={1}
                                        name="print_limit"
                                        placeholder="No limit"
                                        type="number"
                                    />
                                    <FieldError>{errors.print_limit}</FieldError>
                                </div>
                                <div className="grid gap-1.5">
                                    <Label htmlFor={`print-warn-${kiosk.id}`}>Warn when this many are left</Label>
                                    <Input
                                        aria-invalid={Boolean(errors.print_warn_at)}
                                        className={fieldClass}
                                        defaultValue={kiosk.print_warn_at}
                                        id={`print-warn-${kiosk.id}`}
                                        min={0}
                                        name="print_warn_at"
                                        type="number"
                                    />
                                    <FieldError>{errors.print_warn_at}</FieldError>
                                </div>
                            </section>
                            <section className="grid content-start gap-4">
                                <h3 className={sectionLabel}>SMS alerts</h3>
                                <div className="grid gap-1.5">
                                    <p className="text-sm font-medium" id={`sms-phones-${kiosk.id}`}>
                                        Phone numbers
                                    </p>
                                    {phones.length === 0 && (
                                        <p className={hint}>No numbers yet. Nobody will be texted.</p>
                                    )}
                                    {phones.map((phone, index) => (
                                        <div className="relative" key={index}>
                                            <Input
                                                aria-invalid={Boolean(errors.sms_phones)}
                                                aria-label={`Phone number ${index + 1}`}
                                                className={`${fieldClass} pr-10`}
                                                id={`sms-phone-${kiosk.id}-${index}`}
                                                onChange={(event) => changePhone(index, event.target.value)}
                                                placeholder="+995 5XX XX XX XX"
                                                type="tel"
                                                value={phone}
                                            />
                                            <button
                                                aria-label={`Remove number ${index + 1}`}
                                                className="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted-foreground hover:text-foreground"
                                                onClick={() =>
                                                    setPhones((current) => current.filter((_, i) => i !== index))
                                                }
                                                type="button"
                                            >
                                                <X aria-hidden="true" className="size-4" />
                                            </button>
                                        </div>
                                    ))}
                                    <FieldError>{errors.sms_phones}</FieldError>
                                    {phones.length < 5 && (
                                        <button
                                            className="mt-1 flex w-fit items-center gap-1.5 text-sm font-medium text-[var(--admin-accent)] hover:underline"
                                            onClick={() => setPhones((current) => [...current, ''])}
                                            type="button"
                                        >
                                            <Plus aria-hidden="true" className="size-4" /> Add number
                                        </button>
                                    )}
                                </div>
                            </section>
                        </div>
                        <div className="flex justify-end border-t border-[var(--admin-accent-border)] px-4 py-3">
                            <Button className={`${primaryClass} h-9`} disabled={processing} type="submit">
                                Save settings
                            </Button>
                        </div>
                    </>
                )}
            </Form>
        </div>
    );
}

export default function Kiosks({ kiosks, assignments }: { kiosks: Kiosk[] | null; assignments: Assignment[] | null }) {
    const { flash } = usePage();
    const [terminalKiosk, setTerminalKiosk] = useState<Kiosk | null>(null);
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
                                    <div className="flex items-center gap-3 font-semibold">
                                        <Monitor
                                            aria-hidden="true"
                                            className="size-5 shrink-0 text-[var(--admin-accent)]"
                                        />
                                        {kiosk.name}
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
                                                setTerminalKiosk((open) => (open?.id === kiosk.id ? null : kiosk))
                                            }
                                            size="sm"
                                            type="button"
                                            variant="outline"
                                        >
                                            <Terminal aria-hidden="true" /> Terminal
                                        </Button>
                                        <RebootButton kiosk={kiosk} />
                                    </div>
                                    <PaperSettings kiosk={kiosk} />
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
                    <Session key={terminalKiosk.id} kiosk={terminalKiosk} onClose={() => setTerminalKiosk(null)} />
                </div>
            )}
        </AdminLayout>
    );
}

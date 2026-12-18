import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import { Button } from '@/components/ui/button';
import { Card } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Session } from '@/terminal/Session';

interface Kiosk {
    id: number;
    name: string;
    created_at: string;
}

interface Created {
    id: number;
    name: string;
    token: string;
}

const isCreated = (value: unknown): value is Created =>
    typeof value === 'object' && value !== null && 'token' in value && 'id' in value && 'name' in value;

export default function Kiosks({ kiosks }: { kiosks: Kiosk[] }) {
    const { created } = usePage().flash;
    const form = useForm({ name: '' });
    const [terminal, setTerminal] = useState<Kiosk | null>(null);

    return (
        <>
            <Head title="Kiosks" />

            {/* Room below the list, so the open drawer never covers the last kiosks. */}
            <main
                className={
                    'min-h-dvh bg-[#f8f5f2] px-4 py-10 text-stone-950 dark:bg-[#161210] dark:text-stone-100 ' +
                    (terminal ? 'pb-[65vh]' : '')
                }
            >
                <div className="mx-auto max-w-3xl">
                    <header className="flex items-center gap-3">
                        <img alt="PhotoKiosk" height={40} src="/logo.svg" width={40} />
                        <h1 className="text-2xl font-semibold tracking-tight">Kiosks</h1>
                        <Button asChild className="ml-auto" variant="outline">
                            <Link href="/admin">Dashboard</Link>
                        </Button>
                    </header>

                    {isCreated(created) && (
                        <div
                            role="status"
                            className="mt-6 rounded-xl border border-emerald-300 bg-emerald-50 p-4 dark:border-emerald-800 dark:bg-emerald-950/40"
                        >
                            <p className="font-medium">
                                Kiosk {created.id} ({created.name}) created.
                            </p>
                            <p className="mt-1 text-sm text-stone-700 dark:text-stone-300">
                                Put this line in the kiosk&apos;s <code>.env</code> file. The token is shown only now.
                            </p>
                            <pre className="mt-3 overflow-x-auto rounded-lg bg-stone-950 p-3 font-mono text-sm text-stone-100 select-all">
                                KIOSK_TOKEN={created.token}
                            </pre>
                        </div>
                    )}

                    <Card className="mt-6 gap-0 rounded-2xl border border-stone-200 bg-white p-6 ring-0 dark:border-stone-700 dark:bg-[#211b18]">
                        <form
                            className="flex items-start gap-3"
                            onSubmit={(event) => {
                                event.preventDefault();
                                form.post('/admin/kiosks', { onSuccess: () => form.reset() });
                            }}
                        >
                            <div className="flex-1">
                                <Label htmlFor="name" className="sr-only">
                                    Kiosk name
                                </Label>
                                <Input
                                    id="name"
                                    type="text"
                                    required
                                    maxLength={100}
                                    placeholder="Kiosk name, for example Entrance"
                                    className="h-10"
                                    aria-invalid={form.errors.name ? true : undefined}
                                    value={form.data.name}
                                    onChange={(event) => form.setData('name', event.target.value)}
                                />
                                {form.errors.name && (
                                    <p className="mt-1 text-sm text-red-700 dark:text-red-300">{form.errors.name}</p>
                                )}
                            </div>
                            <Button type="submit" className="h-10 px-4" disabled={form.processing}>
                                Add kiosk
                            </Button>
                        </form>

                        {kiosks.length === 0 ? (
                            <p className="mt-6 text-sm text-stone-500 dark:text-stone-400">
                                No kiosks yet. Add the first one above.
                            </p>
                        ) : (
                            <table className="mt-6 w-full text-left text-sm">
                                <thead className="text-stone-500 dark:text-stone-400">
                                    <tr>
                                        <th className="py-2 font-medium">ID</th>
                                        <th className="py-2 font-medium">Name</th>
                                        <th className="py-2 font-medium">Created</th>
                                        <th className="py-2" />
                                    </tr>
                                </thead>
                                <tbody>
                                    {kiosks.map((kiosk) => (
                                        <tr key={kiosk.id} className="border-t border-stone-200 dark:border-stone-700">
                                            <td className="py-3 font-mono">{kiosk.id}</td>
                                            <td className="py-3">{kiosk.name}</td>
                                            <td className="py-3 text-stone-500 dark:text-stone-400">
                                                {new Date(kiosk.created_at).toLocaleDateString()}
                                            </td>
                                            <td className="py-3 text-right">
                                                <Button
                                                    type="button"
                                                    size="sm"
                                                    className="font-mono"
                                                    aria-expanded={terminal?.id === kiosk.id}
                                                    onClick={() =>
                                                        setTerminal((open) => (open?.id === kiosk.id ? null : kiosk))
                                                    }
                                                >
                                                    {'>_ Terminal'}
                                                </Button>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        )}
                    </Card>
                </div>
            </main>

            {terminal && <Session key={terminal.id} kiosk={terminal} onClose={() => setTerminal(null)} />}
        </>
    );
}

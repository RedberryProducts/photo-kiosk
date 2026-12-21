import { Form, Head, Link, usePage } from '@inertiajs/react';
import {
    CalendarDays,
    ChevronDown,
    CircleUserRound,
    LayoutDashboard,
    LogOut,
    Menu,
    Monitor,
    Users,
} from 'lucide-react';
import { DropdownMenu } from 'radix-ui';
import { type ReactNode, useState } from 'react';
import { Button } from '@/components/ui/button';
import { cn } from '@/lib/utils';

const sections = [
    { label: 'Dashboard', href: '/admin', icon: LayoutDashboard },
    { label: 'Kiosks', href: '/admin/kiosks', icon: Monitor },
    { label: 'Events', href: '/admin/events', icon: CalendarDays },
    { label: 'Users', href: '/admin/users', icon: Users },
];

export default function AdminLayout({ children, title }: { children: ReactNode; title: string }) {
    const { url, props } = usePage<{ admin: { name: string; email: string } }>();
    const [navigationOpen, setNavigationOpen] = useState(false);
    const path = url.split('?')[0];

    return (
        <div className="admin-shell min-h-dvh">
            <Head title={title} />
            <header className="sticky top-0 z-20 flex h-18 items-center justify-between gap-4 border-b border-[var(--admin-border)] bg-[var(--admin-surface)] px-4 sm:px-6">
                <div className="flex items-center gap-3">
                    <Button
                        aria-controls="admin-navigation"
                        aria-expanded={navigationOpen}
                        aria-label="Toggle navigation"
                        className="cursor-pointer lg:hidden"
                        onClick={() => setNavigationOpen((open) => !open)}
                        size="icon"
                        variant="ghost"
                    >
                        <Menu aria-hidden="true" />
                    </Button>
                    <Link className="flex items-center gap-3 rounded-xl" href="/admin">
                        <span className="grid size-10 place-items-center rounded-xl border border-[var(--admin-accent-border)] bg-[var(--admin-accent-soft)] sm:size-11">
                            <img alt="" height={28} src="/logo.svg" width={28} />
                        </span>
                        <span className="font-bold tracking-tight">PhotoKiosk</span>
                    </Link>
                </div>

                <DropdownMenu.Root>
                    <DropdownMenu.Trigger asChild>
                        <Button
                            aria-label="Account menu"
                            className="h-11 cursor-pointer gap-2 rounded-xl"
                            variant="ghost"
                        >
                            <span className="grid size-8 place-items-center rounded-full bg-[var(--admin-accent-soft)] text-[var(--admin-accent)]">
                                <CircleUserRound aria-hidden="true" className="size-5" />
                            </span>
                            <ChevronDown aria-hidden="true" className="text-[var(--admin-muted)]" />
                        </Button>
                    </DropdownMenu.Trigger>
                    <DropdownMenu.Content
                        align="end"
                        className="z-30 grid min-w-56 gap-2 rounded-xl border border-[var(--admin-border)] bg-[var(--admin-surface)] p-2 shadow-xl"
                        sideOffset={8}
                    >
                        <DropdownMenu.Label className="grid gap-1 px-2 pt-1 text-sm">
                            <strong>{props.admin.name}</strong>
                            <span className="text-[var(--admin-muted)]">{props.admin.email}</span>
                        </DropdownMenu.Label>
                        <DropdownMenu.Separator className="border-t border-[var(--admin-border)]" />
                        <Form action="/admin/logout" method="post">
                            {({ processing, submit }) => (
                                <DropdownMenu.Item
                                    className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-2 text-sm outline-none data-highlighted:bg-[var(--admin-accent-soft)]"
                                    disabled={processing}
                                    onSelect={(event) => {
                                        event.preventDefault();
                                        submit();
                                    }}
                                >
                                    <LogOut aria-hidden="true" className="size-4" />
                                    {processing ? 'Signing out…' : 'Sign out'}
                                </DropdownMenu.Item>
                            )}
                        </Form>
                    </DropdownMenu.Content>
                </DropdownMenu.Root>
            </header>

            <div className="lg:grid lg:min-h-[calc(100dvh-4.5rem)] lg:grid-cols-[15rem_minmax(0,1fr)]">
                <aside
                    className={cn(
                        'border-b border-[var(--admin-border)] bg-[var(--admin-surface)] p-4 lg:sticky lg:top-18 lg:block lg:h-[calc(100dvh-4.5rem)] lg:border-r lg:border-b-0 lg:py-6',
                        navigationOpen ? 'block' : 'hidden',
                    )}
                    id="admin-navigation"
                >
                    <nav aria-label="Admin navigation" className="grid gap-1.5">
                        {sections.map(({ label, href, icon: Icon }) => {
                            const active = path === href || (href !== '/admin' && path.startsWith(href + '/'));
                            return (
                                <Link
                                    aria-current={active ? 'page' : undefined}
                                    className={cn(
                                        'flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-semibold hover:bg-[var(--admin-accent-soft)] hover:text-[var(--admin-accent)]',
                                        active
                                            ? 'bg-[var(--admin-accent-soft)] text-[var(--admin-accent)]'
                                            : 'text-[var(--admin-muted)]',
                                    )}
                                    href={href}
                                    key={href}
                                    onClick={() => setNavigationOpen(false)}
                                >
                                    <Icon aria-hidden="true" className="size-[18px]" />
                                    {label}
                                </Link>
                            );
                        })}
                    </nav>
                </aside>
                <main className="relative isolate min-w-0 bg-[radial-gradient(ellipse_at_top_right,#ffe4d7,transparent_35rem)] px-4 py-7 sm:px-7 sm:py-9 lg:px-10 dark:bg-[radial-gradient(ellipse_at_top_right,#3d231c,transparent_35rem)]">
                    <div className="mx-auto grid max-w-6xl gap-6">{children}</div>
                </main>
            </div>
        </div>
    );
}

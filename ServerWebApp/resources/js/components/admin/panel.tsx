import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Button } from '@/components/ui/button';

export const fieldClass =
    'h-10 rounded-xl border-[var(--admin-border)] bg-[var(--admin-surface)] focus-visible:border-[var(--admin-accent)] focus-visible:ring-[var(--admin-accent)]/20 dark:bg-[var(--admin-surface)]';
export const primaryClass =
    'cursor-pointer rounded-xl border-transparent bg-[#b93825] px-4 font-semibold text-white hover:bg-[#9f2e1e] dark:bg-[#b93825] dark:text-white dark:hover:bg-[#9f2e1e]';
export const rowClass =
    'flex flex-wrap items-center justify-between gap-3 border-t border-[var(--admin-border)] px-5 py-4 sm:px-6';

export function PageHeading({
    title,
    description,
    action,
}: {
    title: string;
    description?: string;
    action?: ReactNode;
}) {
    return (
        <div className="flex flex-wrap items-end justify-between gap-4">
            <div className="grid gap-1">
                <h1 className="text-3xl font-bold tracking-tight sm:text-4xl">{title}</h1>
                {description && <p className="text-sm leading-6 text-[var(--admin-muted)]">{description}</p>}
            </div>
            {action}
        </div>
    );
}

export function Panel({ title, action, children }: { title: string; action?: ReactNode; children: ReactNode }) {
    return (
        <section className="min-w-0 rounded-2xl border border-[var(--admin-border)] bg-[var(--admin-surface)] shadow-[0_8px_22px_-18px_#3d211a55]">
            <div className="flex min-h-16 flex-wrap items-center justify-between gap-2 px-5 py-4 sm:px-6">
                <h2 className="text-base font-bold tracking-tight">{title}</h2>
                {action}
            </div>
            {children}
        </section>
    );
}

export function PanelLink({ href, children }: { href: string; children: ReactNode }) {
    return (
        <Link className="rounded-md font-semibold text-[var(--admin-accent)] hover:underline" href={href}>
            {children}
        </Link>
    );
}

export function MainBadge() {
    return <span className="rounded-full bg-[#b93825] px-3 py-1 text-xs font-semibold text-white">Main</span>;
}

export function EmptyState({ children }: { children: ReactNode }) {
    return (
        <p className="border-t border-[var(--admin-border)] px-5 py-6 text-sm text-[var(--admin-muted)] sm:px-6">
            {children}
        </p>
    );
}

export function FieldError({ children }: { children?: ReactNode }) {
    return children ? (
        <p className="text-sm text-red-700 dark:text-red-300" role="alert">
            {children}
        </p>
    ) : null;
}

export function PrimaryLink({ href, children }: { href: string; children: ReactNode }) {
    return (
        <Button asChild className={primaryClass} size="lg">
            <Link href={href}>{children}</Link>
        </Button>
    );
}

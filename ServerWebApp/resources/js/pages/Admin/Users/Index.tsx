import { usePage } from '@inertiajs/react';
import { Plus } from 'lucide-react';
import { EmptyState, PageHeading, Panel, PanelLink, PrimaryLink, rowClass } from '@/components/admin/panel';
import AdminLayout from '@/layouts/AdminLayout';
import type { AdminUser } from '@/types/admin';

export default function Users({ users }: { users: AdminUser[] }) {
    const { flash } = usePage();

    return (
        <AdminLayout title="Users">
            <PageHeading
                action={
                    <PrimaryLink href="/admin/users/create">
                        <Plus aria-hidden="true" /> Add user
                    </PrimaryLink>
                }
                description="Add administrators, update account details, and reset passwords."
                title="Users"
            />
            {typeof flash.user_notice === 'string' && (
                <p
                    className="rounded-xl border border-[var(--admin-accent-border)] bg-[var(--admin-accent-soft)] px-5 py-3 text-sm"
                    role="status"
                >
                    {flash.user_notice}
                </p>
            )}
            <Panel title="Administrators">
                {users.length ? (
                    <ul>
                        {users.map((user) => (
                            <li className={rowClass} key={user.id}>
                                <div className="grid min-w-0 gap-1 wrap-anywhere">
                                    <strong>{user.name}</strong>
                                    <span className="text-sm text-[var(--admin-muted)]">{user.email}</span>
                                </div>
                                <PanelLink href={`/admin/users/${user.id}/edit`}>
                                    Edit<span className="sr-only"> {user.name}</span>
                                </PanelLink>
                            </li>
                        ))}
                    </ul>
                ) : (
                    <EmptyState>No administrators found.</EmptyState>
                )}
            </Panel>
        </AdminLayout>
    );
}

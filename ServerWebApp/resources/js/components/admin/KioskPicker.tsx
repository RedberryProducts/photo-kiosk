import { Monitor } from 'lucide-react';
import { type Kiosk } from '@/types/admin';
import { FieldError } from './panel';

export default function KioskPicker({
    kiosks,
    selected,
    onChange,
    error,
}: {
    kiosks: Kiosk[];
    selected: number[];
    onChange: (ids: number[]) => void;
    error?: string;
}) {
    return (
        <fieldset className="grid min-w-0 gap-2">
            <legend className="mb-2 text-sm font-semibold">Available kiosks</legend>
            {kiosks.length ? (
                <div className="grid max-h-72 gap-2 overflow-y-auto rounded-xl">
                    {kiosks.map((kiosk) => (
                        <label
                            className="flex min-h-11 cursor-pointer items-center gap-3 rounded-xl border border-[var(--admin-border)] px-3 py-2 text-sm font-medium hover:bg-[var(--admin-accent-soft)]"
                            key={kiosk.id}
                        >
                            <input
                                checked={selected.includes(kiosk.id)}
                                className="size-4 shrink-0 accent-[#b93825]"
                                onChange={(event) =>
                                    onChange(
                                        event.target.checked
                                            ? [...selected, kiosk.id]
                                            : selected.filter((id) => id !== kiosk.id),
                                    )
                                }
                                type="checkbox"
                            />
                            <Monitor aria-hidden="true" className="size-4 shrink-0 text-[var(--admin-muted)]" />
                            <span className="break-all">{kiosk.name}</span>
                        </label>
                    ))}
                </div>
            ) : (
                <p className="text-sm text-[var(--admin-muted)]">There are no unassigned kiosks.</p>
            )}
            <p className="text-sm text-[var(--admin-muted)]">
                Assignments end after 72 hours or when the event ends, whichever comes first.
            </p>
            <FieldError>{error}</FieldError>
        </fieldset>
    );
}

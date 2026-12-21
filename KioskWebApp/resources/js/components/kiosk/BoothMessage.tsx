import type { BoothStatus } from '@/hooks/useKioskEngine';
import { STARTUP_PROBLEMS } from '@/kiosk/content';

const LOADING = 'Loading the booth…';

export function BoothMessage({ status, className }: { status: BoothStatus; className: string }) {
    if (status === 'ready') return null;
    if (status === 'loading') return <p className={className}>{LOADING}</p>;

    const { title, fix } = STARTUP_PROBLEMS[status.problem];

    return (
        <div role="alert" className={`${className} px-6 text-center`}>
            <p>{title}</p>
            <p className="mt-2 text-sm font-medium text-white/70">{fix}</p>
            <p className="mt-3 font-mono text-xs font-normal break-words text-white/50">{status.detail}</p>
        </div>
    );
}

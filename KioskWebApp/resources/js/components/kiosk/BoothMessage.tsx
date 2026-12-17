import type { BoothStatus } from '@/hooks/useKioskEngine';

const MESSAGES: Record<Exclude<BoothStatus, 'ready'>, string> = {
    loading: 'Loading the booth…',
    error: 'Taking a break. Back soon.',
};

export function BoothMessage({ status, className }: { status: BoothStatus; className: string }) {
    if (status === 'ready') return null;
    return <p className={className}>{MESSAGES[status]}</p>;
}

import { BLOCKED } from '@/kiosk/content';
import type { KioskSetup } from '@/kiosk/setup';

export function BlockedScreen({ setup }: { setup: KioskSetup }) {
    if (setup.status === 'ready') return null;

    return (
        <div
            role="alert"
            className="fixed inset-0 flex cursor-none flex-col items-center justify-center gap-4 bg-black px-8 text-center font-[Sora] text-[#F8E655] select-none"
        >
            <p className="text-4xl font-bold">{BLOCKED.title}</p>
            <p className="text-lg text-[#F8E655]/70">{BLOCKED.reason[setup.status]}</p>
            {setup.kiosk_id !== undefined && <p className="text-sm text-[#F8E655]/50">Kiosk #{setup.kiosk_id}</p>}
        </div>
    );
}

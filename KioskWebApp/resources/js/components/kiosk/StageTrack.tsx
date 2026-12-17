import { GUEST_STAGES } from '@/kiosk/timeline';

export function StageTrack({ active }: { active: number | null }) {
    return (
        <ol className="grid grid-cols-4 gap-1.5 sm:grid-cols-7">
            {GUEST_STAGES.map(([number, label], index) => (
                <li
                    key={number}
                    className={`flex flex-col border px-2 py-1.5 text-[11px] ${index === active ? 'border-[#F8E655] bg-[#F8E655] text-black' : 'border-[#3d391b] text-[#8f8a5c]'}`}
                >
                    <b>{number}</b>
                    <span>{label}</span>
                </li>
            ))}
        </ol>
    );
}

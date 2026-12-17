interface SessionStatusProps {
    label: string;
    time: number | null;
    progress: number;
}

export function SessionStatus({ label, time, progress }: SessionStatusProps) {
    return (
        <>
            <div className="flex items-center gap-3">
                <b className="min-w-0 flex-1 text-base">{label}</b>
                <span className="min-w-14 text-right text-[#c7c6b8] tabular-nums">
                    {time === null ? '' : `${time.toFixed(1)} s`}
                </span>
            </div>
            <div className="h-1 bg-[#2a2817]">
                <div className="h-full bg-[#F8E655]" style={{ width: `${progress * 100}%` }} />
            </div>
        </>
    );
}

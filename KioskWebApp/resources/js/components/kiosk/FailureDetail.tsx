export function FailureDetail({ text }: { text: string | null }) {
    if (!text) return null;

    return (
        <p
            role="status"
            className="absolute right-3 bottom-3 left-3 border border-[#736b31] bg-black/85 px-3 py-2 text-center font-mono text-xs break-words text-white/80"
        >
            {text}
        </p>
    );
}

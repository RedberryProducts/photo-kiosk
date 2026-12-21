const PATHS = {
    close: <path d="m5 5 14 14M5 19 19 5" />,
    copy: (
        <>
            <rect x="8" y="8" width="13" height="13" rx="1" />
            <path d="M16 5V3H3v13h2" />
        </>
    ),
    down: <path d="m6 9 6 6 6-6" />,
    next: <path d="M4 12h16m-7-7 7 7-7 7" />,
    prev: <path d="M20 12H4m7-7-7 7 7 7" />,
    save: <path d="M12 2v13m-6-6 6 6 6-6M3 16v5h18v-5" />,
    share: <path d="M12 15V2m-5 5 5-5 5 5M5 10H3v11h18V10h-2" />,
    instagram: (
        <>
            <rect x="2.5" y="2.5" width="19" height="19" rx="5" />
            <circle cx="12" cy="12" r="4.5" />
            <circle cx="17.7" cy="6.5" r="1.2" fill="currentColor" stroke="none" />
        </>
    ),
};

export type IconName = keyof typeof PATHS;

export function Icon({ name, size = 19 }: { name: IconName; size?: number }) {
    return (
        <svg
            width={size}
            height={size}
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
        >
            {PATHS[name]}
        </svg>
    );
}

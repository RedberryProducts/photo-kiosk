import { Head, usePoll } from '@inertiajs/react';

export interface LeaderboardGuest {
    guest_id: number;
    rank: number;
    photos: number;
    thumbnail: string;
}

interface Props {
    guests: LeaderboardGuest[];
}

const photosLabel = (count: number) => `${count} ${count === 1 ? 'photo' : 'photos'}`;

// The podium reads 2-1-3 from left to right, with the winner in the middle and tallest...
const PODIUM = [
    { place: 1, order: 'sm:order-2', face: 'size-36 sm:size-52', lift: 'sm:pb-16' },
    { place: 2, order: 'sm:order-1', face: 'size-28 sm:size-40', lift: 'sm:pb-6' },
    { place: 3, order: 'sm:order-3', face: 'size-28 sm:size-36', lift: 'sm:pb-0' },
];

export default function Leaderboard({ guests }: Props) {
    usePoll(3000);

    const podium = guests.slice(0, 3);
    const rest = guests.slice(3);

    return (
        <>
            <Head title="Wall of fame" />

            <main className="relative min-h-dvh overflow-hidden bg-black px-5 py-10 font-booth text-white sm:px-10">
                <div
                    aria-hidden
                    className="pointer-events-none absolute -top-40 left-1/2 size-[46rem] -translate-x-1/2 rounded-full bg-booth-yellow/10 blur-3xl"
                />

                <div className="relative mx-auto grid max-w-5xl gap-12">
                    <header className="grid justify-items-center gap-3 text-center">
                        <p className="text-sm font-semibold tracking-[0.3em] text-booth-yellow uppercase">
                            Wall of fame
                        </p>
                        <h1 className="font-display text-5xl leading-none text-balance uppercase sm:text-7xl">
                            Who can't stay out of the photos
                        </h1>
                    </header>

                    {guests.length === 0 ? (
                        <p className="text-center text-lg text-white/60">
                            Nobody yet. Step up to the booth and claim the top spot.
                        </p>
                    ) : (
                        <>
                            <ol className="flex flex-col items-center gap-8 sm:flex-row sm:items-end sm:justify-center sm:gap-10">
                                {podium.map((guest, i) => {
                                    const spot = PODIUM[i];

                                    return (
                                        <li
                                            className={`grid justify-items-center gap-3 ${spot.order} ${spot.lift}`}
                                            key={guest.guest_id}
                                        >
                                            <div className="relative">
                                                <img
                                                    alt={`Guest in place ${spot.place}`}
                                                    className={`${spot.face} rounded-full border-4 object-cover ${
                                                        spot.place === 1
                                                            ? 'border-booth-yellow shadow-[0_0_60px_-10px] shadow-booth-yellow'
                                                            : 'border-white/80'
                                                    }`}
                                                    src={guest.thumbnail}
                                                />
                                                <span
                                                    className={`absolute -right-1 -bottom-1 grid size-12 place-items-center rounded-full font-display text-3xl ${
                                                        spot.place === 1
                                                            ? 'bg-booth-yellow text-black'
                                                            : 'bg-white text-black'
                                                    }`}
                                                >
                                                    {spot.place}
                                                </span>
                                            </div>
                                            <span
                                                className={`text-2xl font-bold ${spot.place === 1 ? 'text-booth-yellow' : ''}`}
                                            >
                                                {photosLabel(guest.photos)}
                                            </span>
                                        </li>
                                    );
                                })}
                            </ol>

                            {rest.length > 0 && (
                                <ol className="mx-auto grid w-full max-w-xl gap-2" start={4}>
                                    {rest.map((guest) => (
                                        <li
                                            className="flex items-center gap-4 rounded-2xl border border-white/10 bg-white/5 px-4 py-2"
                                            key={guest.guest_id}
                                        >
                                            <span className="w-8 font-display text-3xl text-white/50">
                                                {guest.rank}
                                            </span>
                                            <img
                                                alt={`Guest in place ${guest.rank}`}
                                                className="size-12 rounded-full object-cover"
                                                src={guest.thumbnail}
                                            />
                                            <span className="ml-auto text-lg font-semibold">
                                                {photosLabel(guest.photos)}
                                            </span>
                                        </li>
                                    ))}
                                </ol>
                            )}
                        </>
                    )}
                </div>
            </main>
        </>
    );
}

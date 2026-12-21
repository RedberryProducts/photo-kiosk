import type { RoastPacket } from './content';
import type { Seed } from './roast';
import { requestRoast, roastText } from './roast';

export interface Delivery {
    a: Blob;
    b: Blob;
    packet: RoastPacket;
}

/** A guest on the event's leaderboard. */
export interface Leader {
    guest_id: number;
    rank: number;
    photos: number;
    /** The face as a data: URL. */
    thumbnail: string;
}

export interface Leaderboard {
    /** The guests on the page asked for. */
    guests: Leader[];
    /** How many guests the whole leaderboard has. */
    total: number;
    /** The guests recognized in the turn's photos, with their places. */
    inPhotos: Leader[];
    /** How many of the turn's photos the server hasn't recognized yet. */
    waiting: number;
}

export interface LeaderboardPage {
    offset: number;
    limit: number;
}

export interface Delivered {
    /** The link for the receipt's QR code. */
    url: string;
    /** The photo session the server stored the turn in, whose leaderboard the booth shows; null for a demo link. */
    session: string | null;
}

export interface Receipt {
    packet: RoastPacket;
    scores: [number, number];
    url: string;
}

export interface PrintJob {
    accepted: Promise<void>;
    delivered: Promise<void>;
}

export interface Devices {
    sensorAvailable: boolean;
    deliver(delivery: Delivery, signal: AbortSignal): Promise<Delivered>;
    /** A page of the leaderboard of a turn's photo session, shown when it ends; null when there is none to show. */
    leaderboard(session: string, page: LeaderboardPage, signal: AbortSignal): Promise<Leaderboard | null>;
    roast(seed: Seed, signal: AbortSignal): Promise<RoastPacket | null>;
    print(receipt: Receipt): PrintJob;
}

export interface Simulation {
    sensorAvailable: boolean;
    printerOnline: boolean;
    galleryFails: boolean;
    failNextCapture: boolean;
}

const wait = (ms: number, signal?: AbortSignal) =>
    new Promise<void>((resolve, reject) => {
        const timer = setTimeout(resolve, ms);
        signal?.addEventListener('abort', () => {
            clearTimeout(timer);
            reject(signal.reason);
        });
    });

export async function deliverSession({ a, b, packet }: Delivery, signal: AbortSignal): Promise<Delivered> {
    const session = crypto.randomUUID();
    const form = new FormData();
    form.append('session_id', session);
    form.append('photo_a', a, 'a.jpg');
    form.append('photo_b', b, 'b.jpg');
    form.append('roast', roastText(packet));
    const response = await fetch('/api/photo-sessions', {
        method: 'POST',
        headers: { Accept: 'application/json' },
        body: form,
        signal,
    });
    if (!response.ok) throw new Error(`Photo delivery failed with ${response.status}`);
    const { url } = (await response.json()) as { url?: unknown };
    if (typeof url !== 'string' || url === '') throw new Error('Photo delivery returned no gallery link');
    return { url, session };
}

/** A page of the leaderboard of a turn's photo session, or null when the kiosk can't get it. */
export async function fetchLeaderboard(
    session: string,
    { offset, limit }: LeaderboardPage,
    signal: AbortSignal,
): Promise<Leaderboard | null> {
    const query = new URLSearchParams({ session, offset: String(offset), limit: String(limit) });
    const response = await fetch(`/api/leaderboard?${query}`, { headers: { Accept: 'application/json' }, signal });
    if (!response.ok) return null;
    const body = (await response.json()) as { data: Leader[]; total: number; in_photos: Leader[]; waiting: number };
    return { guests: body.data, total: body.total, inPhotos: body.in_photos, waiting: body.waiting };
}

export function simulatedDevices(sim: Simulation, liveGallery = false): Devices {
    return {
        get sensorAvailable() {
            return sim.sensorAvailable;
        },
        async deliver(delivery, signal) {
            if (liveGallery && !sim.galleryFails) return deliverSession(delivery, signal);
            await wait(1200, signal);
            if (sim.galleryFails) await new Promise<never>(() => {});
            // Demo link for ?gallery=demo and the flow page: nothing serves it.
            return { url: `${location.origin}/gallery/demo-${Math.random().toString(36).slice(2, 10)}`, session: null };
        },
        leaderboard: fetchLeaderboard,
        roast: requestRoast,
        print() {
            if (!sim.printerOnline) {
                const never = new Promise<void>(() => {});
                return { accepted: never, delivered: never };
            }
            const accepted = wait(700);
            return { accepted, delivered: accepted.then(() => wait(3500)) };
        },
    };
}

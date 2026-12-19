import type { RoastPacket } from './content';
import type { Seed } from './roast';
import { requestRoast } from './roast';
import { fetchLeaderboard, uploadTurn } from './upload';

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
    /**
     * The IDs the server knows the turn's leaderboard photos by, once they're uploaded; empty when nothing was. The
     * receipt doesn't wait for the upload, so a slow or failing server never holds up the print.
     */
    photos: Promise<string[]>;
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
    /** A page of the event's leaderboard, shown when a turn ends; null when there is none to show. */
    leaderboard(photos: string[], page: LeaderboardPage, signal: AbortSignal): Promise<Leaderboard | null>;
    roast(seed: Seed, signal: AbortSignal): Promise<RoastPacket | null>;
    print(receipt: Receipt): PrintJob;
}

export interface Simulation {
    sensorAvailable: boolean;
    printerOnline: boolean;
    galleryFails: boolean;
    failNextCapture: boolean;
    /** Send the photos to ServerWebApp; off in the flow preview, so trying screens out stores nothing. */
    uploads: boolean;
}

const wait = (ms: number, signal?: AbortSignal) =>
    new Promise<void>((resolve, reject) => {
        const timer = setTimeout(resolve, ms);
        signal?.addEventListener('abort', () => {
            clearTimeout(timer);
            reject(signal.reason);
        });
    });

export function simulatedDevices(sim: Simulation): Devices {
    return {
        get sensorAvailable() {
            return sim.sensorAvailable;
        },
        async deliver(delivery, signal) {
            if (sim.galleryFails) await new Promise<never>(() => {});
            // The upload outlives the turn: a guest who walks off early still gets their photos on the server...
            const photos = sim.uploads ? uploadTurn(delivery).catch(() => null) : Promise.resolve(null);
            await wait(1200, signal);
            // Placeholder link: nothing serves /gallery yet. Waiting on ServerWebApp's gallery (#48),
            // which will return the real URL for the QR code.
            return {
                url: `${location.origin}/gallery/demo-${Math.random().toString(36).slice(2, 10)}`,
                photos: photos.then((ids) => ids ?? []),
            };
        },
        async leaderboard(photos, page, signal) {
            return photos.length ? fetchLeaderboard(photos, page, signal) : null;
        },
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

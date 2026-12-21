import type { RoastPacket } from './content';
import type { Seed } from './roast';
import { showPrintedReceipt } from './printedReceipt';
import { requestRoast } from './roast';

export interface Delivery {
    a: Blob;
    b: Blob;
    packet: RoastPacket;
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
    deliver(delivery: Delivery, signal: AbortSignal): Promise<string>;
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

export function simulatedDevices(sim: Simulation): Devices {
    return {
        get sensorAvailable() {
            return sim.sensorAvailable;
        },
        async deliver(_delivery, signal) {
            await wait(1200, signal);
            if (sim.galleryFails) await new Promise<never>(() => {});
            // Placeholder link: nothing serves /gallery yet. Waiting on ServerWebApp's photo upload and
            // gallery, which will return the real URL for the QR code.
            return `${location.origin}/gallery/demo-${Math.random().toString(36).slice(2, 10)}`;
        },
        roast: requestRoast,
        print(receipt) {
            if (!sim.printerOnline) {
                const never = new Promise<void>(() => {});
                return { accepted: never, delivered: never };
            }
            showPrintedReceipt(receipt);
            const accepted = wait(700);
            return { accepted, delivered: accepted.then(() => wait(3500)) };
        },
    };
}

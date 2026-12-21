import type { RoastPacket } from './content';
import { BUDGET } from './content';
import type { Seed } from './roast';
import type { PrintOutbox } from './printOutbox';
import { printReceipt } from './receiptPrinter';
import { requestRoast, roastText } from './roast';

export interface Delivery {
    sessionId: string;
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
    /** Called once the printer has finished the receipt for this session. */
    printed(sessionId: string): void;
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

export async function deliverSession({ sessionId, a, b, packet }: Delivery, signal: AbortSignal): Promise<string> {
    const form = new FormData();
    form.append('session_id', sessionId);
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
    return url;
}

export function simulatedDevices(
    sim: Simulation,
    liveGallery = false,
    livePrinter = false,
    printReports?: PrintOutbox,
): Devices {
    return {
        get sensorAvailable() {
            return sim.sensorAvailable;
        },
        async deliver(delivery, signal) {
            if (liveGallery && !sim.galleryFails) return deliverSession(delivery, signal);
            await wait(1200, signal);
            if (sim.galleryFails) await new Promise<never>(() => {});
            // Demo link for ?gallery=demo and the flow page: nothing serves it.
            return `${location.origin}/gallery/demo-${Math.random().toString(36).slice(2, 10)}`;
        },
        roast: requestRoast,
        print(receipt) {
            if (!sim.printerOnline) {
                const never = new Promise<void>(() => {});
                return { accepted: never, delivered: never };
            }
            // A failed print never resolves, so the booth shows the printer-offline screen after its ack budget.
            // The job's own deadline ends just before that, so a late job can't print once the booth gave up.
            const accepted = livePrinter
                ? printReceipt(receipt, AbortSignal.timeout(BUDGET.printerAckMs - 500)).catch((error: unknown) => {
                      console.error(error);
                      return new Promise<void>(() => {});
                  })
                : wait(700);
            return { accepted, delivered: accepted.then(() => wait(3500)) };
        },
        // Only a real gallery session exists on the server; demo links and the flow page have nothing to count.
        printed(sessionId) {
            if (!liveGallery || !livePrinter) return;
            try {
                printReports?.add(sessionId);
            } catch (error) {
                // Full or disabled storage must never leave the guest stuck on the print screen.
                console.error(error);
            }
        },
    };
}

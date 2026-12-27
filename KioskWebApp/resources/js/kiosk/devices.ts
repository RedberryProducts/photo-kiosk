import { DEMO_GALLERY_URL } from './content';
import type { RoastPacket } from './content';
import { BUDGET } from './content';
import type { Seed } from './roast';
import { failureText, responseFailure } from './failure';
import { printReceipt } from './receiptPrinter';
import { requestRoast, roastText } from './roast';

export interface Delivery {
    sessionId: string;
    capturedAt: string;
    a: Blob;
    b: Blob;
    packet: RoastPacket;
}

export interface Receipt {
    packet: RoastPacket;
    scores: [number, number];
    url: string;
    /**
     * The server's report number, or the kiosk's own counter for the demo link. Null prints no number: guests type
     * it into "Find my photos", so a number the server didn't give could open someone else's visit.
     */
    number: number | null;
}

/** A delivered session: its gallery link and the report number the receipt prints. */
export interface Delivered {
    printingDisabled: boolean;
    url: string;
    number: number | null;
}

export interface PrintJob {
    accepted: Promise<'printed' | 'skipped'>;
    delivered: Promise<void>;
    failure(): string | null;
}

export interface Devices {
    sensorAvailable: boolean;
    deliver(delivery: Delivery, signal: AbortSignal): Promise<Delivered>;
    roast(seed: Seed): Promise<RoastPacket | null>;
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

/** The parts of the damage report the visit's page shows under the roast. */
const DAMAGE_FIELDS = ['item_a', 'item_b', 'condition', 'repair', 'warranty', 'bright_side'] as const;

const DEMO_NUMBER_KEY = 'kiosk:receipt-number';

/** The demo gallery has no server to number visits, so its receipts count on this kiosk. */
function demoNumber(): number {
    const number = (Number(localStorage.getItem(DEMO_NUMBER_KEY)) || 0) + 1;
    localStorage.setItem(DEMO_NUMBER_KEY, String(number));
    return number;
}

export async function deliverSession(
    { a, b, packet, sessionId, capturedAt }: Delivery,
    signal: AbortSignal,
): Promise<Delivered> {
    const form = new FormData();
    form.append('session_id', sessionId);
    form.append('captured_at', capturedAt);
    form.append('photo_a', a, 'a.jpg');
    form.append('photo_b', b, 'b.jpg');
    form.append('roast', roastText(packet));
    for (const key of DAMAGE_FIELDS) form.append(`damage[${key}]`, packet[key]);
    const response = await fetch('/api/photo-sessions', {
        method: 'POST',
        headers: { Accept: 'application/json' },
        body: form,
        signal,
    });
    if (!response.ok) throw await responseFailure(response, 'Photo delivery');
    const { url, number, printing_disabled } = (await response.json()) as {
        url?: unknown;
        number?: unknown;
        printing_disabled?: unknown;
    };
    if (typeof url !== 'string' || url === '') throw new Error('Photo delivery returned no gallery link');
    return { url, printingDisabled: printing_disabled === true, number: typeof number === 'number' ? number : null };
}

export function simulatedDevices(sim: Simulation, liveGallery = false, livePrinter = false): Devices {
    return {
        get sensorAvailable() {
            return sim.sensorAvailable;
        },
        async deliver(delivery, signal) {
            if (liveGallery && !sim.galleryFails) return deliverSession(delivery, signal);
            await wait(1200, signal);
            if (sim.galleryFails) await new Promise<never>(() => {});
            if (!DEMO_GALLERY_URL) throw new Error('Set VITE_GALLERY_URL to the server gallery link');
            return { url: DEMO_GALLERY_URL, number: demoNumber(), printingDisabled: false };
        },
        roast: requestRoast,
        print(receipt) {
            if (!sim.printerOnline) {
                const never = new Promise<never>(() => {});
                return {
                    accepted: never,
                    delivered: never,
                    failure: () => 'Printer offline (simulated with ?printer=off)',
                };
            }
            let failure: string | null = null;
            // A failed print never resolves, so the booth shows the printer-offline screen after its ack budget.
            // The job's own deadline ends just before that, so a late job can't print once the booth gave up.
            const accepted = livePrinter
                ? printReceipt(receipt, AbortSignal.timeout(BUDGET.printerAckMs - 500)).catch((error: unknown) => {
                      console.error(error);
                      failure = failureText(error);
                      return new Promise<never>(() => {});
                  })
                : wait(700).then(() => 'printed' as const);
            return { accepted, delivered: accepted.then(() => wait(3500)), failure: () => failure };
        },
    };
}

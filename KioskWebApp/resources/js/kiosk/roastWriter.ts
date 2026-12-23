import type { RoastPacket } from './content';
import type { Seed } from './roast';
import { AVOID_LIMIT, roastLine, seedFor, THEMES } from './roast';

// The server takes ten roast requests a minute...
export const RETRY_MS = 7000;

/**
 * Writes the next guest's roast before they arrive, because the model can take longer than a run leaves it.
 * Every roast comes from the model, so a failed one is asked for again until it is written.
 */
export class RoastWriter {
    // A random start, so a reload doesn't always open with the same theme.
    private turn = Math.floor(Math.random() * THEMES.length ** 2);
    private recent: string[] = [];
    private packet: RoastPacket | null = null;
    private writing = false;
    private retry: ReturnType<typeof setTimeout> | undefined;
    private stopped = false;

    constructor(private write: (seed: Seed) => Promise<RoastPacket | null>) {}

    get ready(): boolean {
        return this.packet !== null;
    }

    /** Asks for the next roast, unless one is already written or on its way. */
    prepare() {
        if (this.stopped || this.packet || this.writing) return;
        clearTimeout(this.retry);
        this.writing = true;
        void this.write(seedFor(this.turn++, this.recent))
            .catch(() => null)
            .then((packet) => {
                this.packet = packet;
                this.writing = false;
                if (!packet && !this.stopped) this.retry = setTimeout(() => this.prepare(), RETRY_MS);
            });
    }

    /** Hands over the written roast and starts the next one. */
    take(): RoastPacket | null {
        const packet = this.packet;
        if (!packet) return null;
        this.packet = null;
        this.recent = [...this.recent, roastLine(packet)].slice(-AVOID_LIMIT);
        this.prepare();
        return packet;
    }

    stop() {
        this.stopped = true;
        clearTimeout(this.retry);
    }
}

import type { RoastPacket } from './content';
import { AVOID_LIMIT, roastLine } from './roast';

const TURN_KEY = 'wb.theme';
const RECENT_KEY = 'wb.recent';

function read<T>(key: string, otherwise: T): T {
    try {
        return (JSON.parse(localStorage.getItem(key) ?? 'null') as T | null) ?? otherwise;
    } catch {
        return otherwise;
    }
}

function store(key: string, value: unknown) {
    try {
        localStorage.setItem(key, JSON.stringify(value));
    } catch {
        return;
    }
}

/** Keeps the roast order and the last roasts across reloads, so a reload never starts the same jokes again. */
export class RoastMemory {
    private turn = read(TURN_KEY, 0);
    recent = read<string[]>(RECENT_KEY, []);

    nextTurn(): number {
        const turn = this.turn++;
        store(TURN_KEY, this.turn);
        return turn;
    }

    remember(packet: RoastPacket) {
        this.recent = [...this.recent, roastLine(packet)].slice(-AVOID_LIMIT);
        store(RECENT_KEY, this.recent);
    }
}

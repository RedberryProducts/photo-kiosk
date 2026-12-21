import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';

import { OUTBOX_KEY, browserStorage, createPrintOutbox, sendPrintReport } from './printOutbox';

function memoryStorage(initial: Record<string, string> = {}): Storage {
    const data = new Map(Object.entries(initial));
    return {
        get length() {
            return data.size;
        },
        clear: () => data.clear(),
        getItem: (key) => data.get(key) ?? null,
        key: (index) => [...data.keys()][index] ?? null,
        removeItem: (key) => void data.delete(key),
        setItem: (key, value) => void data.set(key, value),
    };
}

const stored = (storage: Storage): string[] => JSON.parse(storage.getItem(OUTBOX_KEY) ?? '[]') as string[];

beforeEach(() => {
    vi.useFakeTimers();
});

afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
});

describe('print outbox', () => {
    it('keeps a report until the server accepts it', async () => {
        const storage = memoryStorage();
        const send = vi.fn().mockResolvedValueOnce(false).mockResolvedValueOnce(true);
        const outbox = createPrintOutbox(storage, send);

        outbox.add('session-1');
        await outbox.flush();
        expect(stored(storage)).toEqual(['session-1']);

        await outbox.flush();
        expect(stored(storage)).toEqual([]);
    });

    it('does not store the same session twice', async () => {
        const storage = memoryStorage();
        const outbox = createPrintOutbox(storage, vi.fn().mockResolvedValue(false));

        outbox.add('x');
        outbox.add('x');

        expect(stored(storage)).toEqual(['x']);
    });

    it('flushes reports left from an earlier page load', async () => {
        const storage = memoryStorage({ [OUTBOX_KEY]: JSON.stringify(['a', 'b']) });
        const send = vi.fn().mockResolvedValue(true);

        createPrintOutbox(storage, send).start();
        await vi.advanceTimersByTimeAsync(0);

        expect(send.mock.calls.map(([id]) => id)).toEqual(['a', 'b']);
        expect(stored(storage)).toEqual([]);
    });

    it('retries on a timer until it stops', async () => {
        const storage = memoryStorage({ [OUTBOX_KEY]: JSON.stringify(['a']) });
        const send = vi.fn().mockResolvedValue(false);

        const stop = createPrintOutbox(storage, send, 30_000).start();
        await vi.advanceTimersByTimeAsync(0);
        expect(send).toHaveBeenCalledTimes(1);

        await vi.advanceTimersByTimeAsync(30_000);
        expect(send).toHaveBeenCalledTimes(2);

        stop();
        await vi.advanceTimersByTimeAsync(60_000);
        expect(send).toHaveBeenCalledTimes(2);
    });

    it('ignores a damaged outbox instead of throwing', async () => {
        const storage = memoryStorage({ [OUTBOX_KEY]: '{not json' });
        const send = vi.fn().mockResolvedValue(true);
        const outbox = createPrintOutbox(storage, send);

        await expect(outbox.flush()).resolves.toBeUndefined();
        outbox.add('x');
        expect(stored(storage)).toEqual(['x']);
    });
});

describe('sendPrintReport', () => {
    const respond = (status: number) => {
        const fetch = vi.fn(async () => new Response(null, { status }));
        vi.stubGlobal('fetch', fetch);
        return fetch;
    };

    it('posts the report to the booth relay', async () => {
        const fetch = respond(204);

        await expect(sendPrintReport('abc')).resolves.toBe(true);

        const [path, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
        expect(path).toBe('/api/photo-sessions/abc/print');
        expect(init.method).toBe('POST');
    });

    it('asks to try again when the server is unreachable or busy', async () => {
        respond(503);
        await expect(sendPrintReport('abc')).resolves.toBe(false);

        respond(429);
        await expect(sendPrintReport('abc')).resolves.toBe(false);

        vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('offline')));
        await expect(sendPrintReport('abc')).resolves.toBe(false);
    });

    it('gives up on a session the server will never accept', async () => {
        respond(404);

        await expect(sendPrintReport('abc')).resolves.toBe(true);
    });
});

describe('browserStorage', () => {
    afterEach(() => vi.unstubAllGlobals());

    it('is undefined when the browser refuses storage, so the booth still starts', () => {
        const refusing = {};
        Object.defineProperty(refusing, 'localStorage', {
            get() {
                throw new DOMException('Storage is disabled', 'SecurityError');
            },
        });

        expect(browserStorage(refusing as Window)).toBeUndefined();
    });

    it('is the window storage when the browser allows it', () => {
        const storage = memoryStorage();

        expect(browserStorage({ localStorage: storage } as Window)).toBe(storage);
    });
});

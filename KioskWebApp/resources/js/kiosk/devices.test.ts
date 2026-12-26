import { afterEach, describe, expect, it, vi } from 'vite-plus/test';

import { deliverSession } from './devices';
import { TEST_ROAST } from './roast.fixture';

const delivery = {
    sessionId: crypto.randomUUID(),
    capturedAt: '2026-12-25T12:34:56.000Z',
    a: new Blob(['a'], { type: 'image/jpeg' }),
    b: new Blob(['b'], { type: 'image/jpeg' }),
    packet: TEST_ROAST,
};

function respond(status: number, body: unknown) {
    const fetch = vi.fn(async () => new Response(JSON.stringify(body), { status }));
    vi.stubGlobal('fetch', fetch);
    return fetch;
}

afterEach(() => {
    vi.unstubAllGlobals();
});

describe('deliverSession', () => {
    it('sends both photos and the roast, and returns the gallery link and report number', async () => {
        const fetch = respond(200, { url: 'https://server.test/s/1', number: 257 });
        const signal = new AbortController().signal;

        await expect(deliverSession(delivery, signal)).resolves.toEqual({
            url: 'https://server.test/s/1',
            number: 257,
            printingDisabled: false,
        });

        const [path, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
        const form = init.body as FormData;
        expect(path).toBe('/api/photo-sessions');
        expect(init.signal).toBe(signal);
        expect(form.get('session_id')).toBe(delivery.sessionId);
        expect(form.get('captured_at')).toBe(delivery.capturedAt);
        expect((form.get('photo_a') as File).name).toBe('a.jpg');
        expect((form.get('photo_b') as File).name).toBe('b.jpg');
        expect(form.get('roast')).toBe('You said one thing.\nThen you did another.\nIn a test.');
        expect(form.get('damage[item_a]')).toBe('One thing');
        expect(form.get('damage[item_b]')).toBe('Another thing');
        expect(form.get('damage[condition]')).toBe('Only tests see this.');
        expect(form.get('damage[repair]')).toBe('Run them again.');
        expect(form.get('damage[warranty]')).toBe('Void outside tests.');
        expect(form.get('damage[bright_side]')).toBe('You keep the tests green.');
    });

    it('has no number when the server sends none', async () => {
        respond(200, { url: 'https://server.test/s/1', printing_disabled: true });

        await expect(deliverSession(delivery, new AbortController().signal)).resolves.toEqual({
            url: 'https://server.test/s/1',
            number: null,
            printingDisabled: true,
        });
    });

    it('rejects when the kiosk could not deliver', async () => {
        respond(503, { message: 'No gallery link this time.' });

        await expect(deliverSession(delivery, new AbortController().signal)).rejects.toThrow();
    });

    it('rejects a response without a link', async () => {
        respond(200, {});

        await expect(deliverSession(delivery, new AbortController().signal)).rejects.toThrow();
    });
});

import { afterEach, describe, expect, it, vi } from 'vite-plus/test';

import { FALLBACKS } from './content';
import { deliverSession } from './devices';

const delivery = {
    a: new Blob(['a'], { type: 'image/jpeg' }),
    b: new Blob(['b'], { type: 'image/jpeg' }),
    packet: FALLBACKS[0],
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
        });

        const [path, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
        const form = init.body as FormData;
        expect(path).toBe('/api/photo-sessions');
        expect(init.signal).toBe(signal);
        expect(form.get('session_id')).toMatch(/^[0-9a-f-]{36}$/);
        expect((form.get('photo_a') as File).name).toBe('a.jpg');
        expect((form.get('photo_b') as File).name).toBe('b.jpg');
        expect(form.get('roast')).toBe('You booked a meeting.\nAbout having fewer meetings.\nEvery Monday.');
    });

    it('has no number when the server sends none', async () => {
        respond(200, { url: 'https://server.test/s/1' });

        await expect(deliverSession(delivery, new AbortController().signal)).resolves.toEqual({
            url: 'https://server.test/s/1',
            number: null,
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

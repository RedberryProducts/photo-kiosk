import { afterEach, describe, expect, it, vi } from 'vite-plus/test';

import { FALLBACKS } from './content';
import { deliverSession, fetchLeaderboard } from './devices';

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
    it('sends both photos and the roast, and returns the gallery link and the session', async () => {
        const fetch = respond(200, { url: 'https://server.test/s/1' });
        const signal = new AbortController().signal;

        const delivered = await deliverSession(delivery, signal);

        const [path, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
        const form = init.body as FormData;
        expect(delivered).toEqual({ url: 'https://server.test/s/1', session: form.get('session_id') });
        expect(path).toBe('/api/photo-sessions');
        expect(init.signal).toBe(signal);
        expect(form.get('session_id')).toMatch(/^[0-9a-f-]{36}$/);
        expect((form.get('photo_a') as File).name).toBe('a.jpg');
        expect((form.get('photo_b') as File).name).toBe('b.jpg');
        expect(form.get('roast')).toBe('You booked a meeting.\nAbout having fewer meetings.\nEvery Monday.');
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

describe('fetchLeaderboard', () => {
    it("returns a page of guests and the guests in the turn's session", async () => {
        const guests = [{ guest_id: 3, rank: 11, photos: 4, thumbnail: 'data:image/png;base64,AA==' }];
        const mine = [{ guest_id: 8, rank: 9, photos: 1, thumbnail: 'data:image/png;base64,AA==' }];
        const fetch = respond(200, { data: guests, total: 11, in_photos: mine, waiting: 1 });

        await expect(
            fetchLeaderboard('session-id', { offset: 10, limit: 10 }, new AbortController().signal),
        ).resolves.toEqual({ guests, total: 11, inPhotos: mine, waiting: 1 });
        expect((fetch.mock.calls[0] as unknown as [string])[0]).toBe(
            '/api/leaderboard?session=session-id&offset=10&limit=10',
        );
    });

    it('returns null when there is no leaderboard to get', async () => {
        respond(503, {});

        await expect(
            fetchLeaderboard('session-id', { offset: 0, limit: 5 }, new AbortController().signal),
        ).resolves.toBeNull();
    });
});

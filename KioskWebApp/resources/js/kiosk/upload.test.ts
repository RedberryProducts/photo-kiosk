import { afterEach, describe, expect, it, vi } from 'vite-plus/test';

import type { RoastPacket } from './content';
import { readKioskQuery } from './simulation';
import { fetchLeaderboard, uploadTurn } from './upload';

const delivery = {
    a: new Blob(['a'], { type: 'image/jpeg' }),
    b: new Blob(['b'], { type: 'image/jpeg' }),
    packet: {} as RoastPacket,
};

const answer = (status: number, body: unknown = {}) =>
    vi.fn(async () => new Response(JSON.stringify(body), { status }));

describe('uploadTurn', () => {
    afterEach(() => vi.unstubAllGlobals());

    it('sends both photos', async () => {
        const fetch = vi.fn(async () => new Response(null, { status: 204 }));
        vi.stubGlobal('fetch', fetch);

        const ids = await uploadTurn(delivery, new AbortController().signal);

        const [path, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
        const form = init.body as FormData;
        expect(path).toBe('/api/photos');
        expect(form.get('a')).toBeInstanceOf(Blob);
        expect(form.get('b')).toBeInstanceOf(Blob);
        expect(ids).toEqual([form.get('b_id')]);
        expect(form.get('a_id')).not.toBe(form.get('b_id'));
    });

    it('says so when the kiosk has no server', async () => {
        vi.stubGlobal('fetch', answer(503));

        await expect(uploadTurn(delivery, new AbortController().signal)).resolves.toBeNull();
    });

    it('fails when the server refuses the photos', async () => {
        vi.stubGlobal('fetch', answer(502));

        await expect(uploadTurn(delivery, new AbortController().signal)).rejects.toThrow('502');
    });
});

describe('fetchLeaderboard', () => {
    afterEach(() => vi.unstubAllGlobals());

    it("returns a page of guests and the guests in the turn's photos", async () => {
        const guests = [{ guest_id: 3, rank: 11, photos: 4, thumbnail: 'data:image/png;base64,AA==' }];
        const mine = [{ guest_id: 8, rank: 9, photos: 1, thumbnail: 'data:image/png;base64,AA==' }];
        const fetch = answer(200, { data: guests, total: 11, in_photos: mine, waiting: 1 });
        vi.stubGlobal('fetch', fetch);

        const page = { offset: 10, limit: 10 };
        await expect(fetchLeaderboard(['a-id', 'b-id'], page, new AbortController().signal)).resolves.toEqual({
            guests,
            total: 11,
            inPhotos: mine,
            waiting: 1,
        });
        expect((fetch.mock.calls[0] as unknown as [string])[0]).toBe(
            '/api/leaderboard?photos=a-id%2Cb-id&offset=10&limit=10',
        );
    });

    it('returns null when there is no leaderboard to get', async () => {
        vi.stubGlobal('fetch', answer(503));

        await expect(
            fetchLeaderboard(['a-id'], { offset: 0, limit: 5 }, new AbortController().signal),
        ).resolves.toBeNull();
    });
});

describe('readKioskQuery', () => {
    it('uploads unless ?upload=off', () => {
        expect(readKioskQuery('').simulation.uploads).toBe(true);
        expect(readKioskQuery('?upload=off').simulation.uploads).toBe(false);
    });
});

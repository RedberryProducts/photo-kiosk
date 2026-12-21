import { afterEach, describe, expect, it, vi } from 'vite-plus/test';

import { FALLBACKS } from './content';
import { deliverSession, simulatedDevices } from './devices';

const sessionId = '0b9b2f4e-6c1d-4c7a-9a43-3f0e2d7c8b15';

const delivery = {
    sessionId,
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
    it('sends both photos, the roast and the session id it was given, and returns the gallery link', async () => {
        const fetch = respond(200, { url: 'https://server.test/s/1' });
        const signal = new AbortController().signal;

        await expect(deliverSession(delivery, signal)).resolves.toBe('https://server.test/s/1');

        const [path, init] = fetch.mock.calls[0] as unknown as [string, RequestInit];
        const form = init.body as FormData;
        expect(path).toBe('/api/photo-sessions');
        expect(init.signal).toBe(signal);
        expect(form.get('session_id')).toBe(sessionId);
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

describe('printed', () => {
    const sim = { sensorAvailable: true, printerOnline: true, galleryFails: false, failNextCapture: false };
    const outbox = () => ({ add: vi.fn(), flush: vi.fn(), start: vi.fn() });

    it('queues a print report when the booth delivers to a real server', () => {
        const reports = outbox();

        simulatedDevices(sim, true, true, reports).printed('x');

        expect(reports.add).toHaveBeenCalledExactlyOnceWith('x');
    });

    it('reports nothing in demo mode, with the fake printer, or on the flow page', () => {
        const reports = outbox();

        simulatedDevices(sim, false, true, reports).printed('x');
        simulatedDevices(sim, true, false, reports).printed('x');
        simulatedDevices(sim, true, true).printed('x');

        expect(reports.add).not.toHaveBeenCalled();
    });

    it('never lets a storage failure reach the guest', () => {
        const reports = outbox();
        reports.add.mockImplementation(() => {
            throw new DOMException('Quota exceeded', 'QuotaExceededError');
        });

        expect(() => simulatedDevices(sim, true, true, reports).printed('x')).not.toThrow();
    });
});

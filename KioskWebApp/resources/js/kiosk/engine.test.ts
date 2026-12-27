import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';

import type { Assets } from './assets';
import type { Camera } from './camera';
import type { RoastPacket } from './content';
import { BUDGET, COPY, TIMING } from './content';
import type { Devices } from './devices';
import { Kiosk } from './engine';
import { NORMAL_SIMULATION } from './simulation';

const PREVIEW_FRAME_MS = 50;

const ROAST: RoastPacket = {
    setup: 'You booked a meeting.',
    beat: 'About having fewer meetings.',
    punchline: 'Every Monday.',
    item_a: 'One meeting',
    item_b: 'Weekly repeat',
    condition: 'You added a meeting to remove one.',
    repair: 'Cancel it.',
    warranty: 'Void if we meet.',
    bright_side: 'You gave everyone an hour back.',
};

class FakeCanvas {
    constructor(
        public width: number,
        public height: number,
    ) {}
    getContext() {
        return fakeContext([]);
    }
    async convertToBlob() {
        return new Blob(['photo']);
    }
}

function fakeContext(texts: string[]) {
    const known: Record<string, unknown> = {
        measureText: () => ({ width: 100, actualBoundingBoxAscent: 10, actualBoundingBoxDescent: 2 }),
        fillText: (text: string) => texts.push(text),
    };
    return new Proxy(known, {
        get: (target, key: string) => (key in target ? target[key] : () => {}),
    }) as unknown as CanvasRenderingContext2D;
}

const bitmap = () => ({ width: 1200, height: 800, close() {} }) as unknown as ImageBitmap;

function booth({ still = true } = {}) {
    const texts: string[] = [];
    const shots: { finish: () => void; fail: () => void }[] = [];
    let previewing = true;
    let frameAt = 0;
    const camera: Camera = {
        live: true,
        source: () => bitmap(),
        crowns: () => [],
        track() {},
        stop() {},
    };
    if (still) {
        camera.lastFrameAt = () => frameAt;
        camera.still = () => {
            previewing = false;
            return new Promise((resolve, reject) => {
                shots.push({ finish: () => resolve(bitmap()), fail: () => reject(new Error('No focus')) });
            });
        };
    }
    const play = vi.fn();
    const assets = { image: () => bitmap(), play } as unknown as Assets;
    const deliver = vi.fn<Devices['deliver']>(() => new Promise(() => {}));
    const devices = {
        sensorAvailable: true,
        roast: async () => ROAST,
        deliver,
    } as unknown as Devices;
    const engine = new Kiosk(fakeContext(texts), assets, camera, devices, {
        reduced: true,
        sim: { ...NORMAL_SIMULATION },
        developer: false,
    });

    const run = async (seconds: number) => {
        for (let ms = 0; ms < Math.round(seconds * 1000); ms += PREVIEW_FRAME_MS) {
            await vi.advanceTimersByTimeAsync(PREVIEW_FRAME_MS);
            if (previewing) frameAt = performance.now();
            texts.length = 0;
            engine.frame(performance.now());
        }
    };

    return {
        engine,
        deliver,
        run,
        shutters: () => play.mock.calls.filter(([sound]) => sound === 'shutter').length,
        shows: (text: string) => texts.some((drawn) => drawn.toUpperCase() === text.toUpperCase()),
        shot: (index: number) => shots[index],
        resumePreview: () => (previewing = true),
    };
}

async function untilCandid(kiosk: ReturnType<typeof booth>) {
    kiosk.engine.trigger(0);
    await kiosk.run(TIMING.candid + 0.2);
}

async function untilPortrait(kiosk: ReturnType<typeof booth>) {
    await untilCandid(kiosk);
    kiosk.shot(0).finish();
    kiosk.resumePreview();
    await kiosk.run(TIMING.portrait - TIMING.candid + 0.2);
}

describe('the hold screen', () => {
    beforeEach(() => {
        vi.useFakeTimers();
        vi.stubGlobal('OffscreenCanvas', FakeCanvas);
        vi.stubGlobal('HTMLVideoElement', class {});
        vi.stubGlobal('HTMLImageElement', class {});
        vi.stubGlobal('createImageBitmap', async () => bitmap());
    });

    afterEach(() => {
        vi.unstubAllGlobals();
        vi.useRealTimers();
    });

    it('delivers a random UUIDv4 without secure-context randomUUID', async () => {
        vi.stubGlobal('crypto', { getRandomValues: crypto.getRandomValues.bind(crypto) });
        const kiosk = booth();
        await untilPortrait(kiosk);
        kiosk.shot(1).finish();
        await kiosk.run(3);
        expect(kiosk.deliver.mock.calls[0][0].sessionId).toMatch(
            /^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$/,
        );
    });

    it('leaves the release screen when randomness fails', async () => {
        vi.stubGlobal('crypto', {
            getRandomValues() {
                throw new Error('Randomness unavailable');
            },
        });
        const kiosk = booth();
        await untilPortrait(kiosk);
        kiosk.shot(1).finish();
        await kiosk.run(3);
        expect(kiosk.deliver).not.toHaveBeenCalled();
        expect(kiosk.engine.screen).toBe('queued');
        expect(kiosk.engine.failure).toContain('Randomness unavailable');
    });

    it('sends the first capture time even when delivery starts much later', async () => {
        const kiosk = booth();
        const start = Date.now();
        await untilPortrait(kiosk);
        await kiosk.run(3);
        kiosk.shot(1).finish();
        await kiosk.run(0.2);
        expect(kiosk.deliver).toHaveBeenCalledOnce();
        expect(kiosk.deliver.mock.calls[0][0].capturedAt).toBe(new Date(start + TIMING.candid * 1000).toISOString());
    });

    it('covers the preview from the moment the candid is asked for', async () => {
        const kiosk = booth();
        kiosk.engine.trigger(0);
        await kiosk.run(TIMING.candid - 0.2);
        expect(kiosk.shows(COPY.holdFace)).toBe(false);
        await kiosk.run(0.4);
        expect(kiosk.shows(COPY.holdFace)).toBe(true);
    });

    it('confirms the candid while the preview is restarting', async () => {
        const kiosk = booth();
        await untilCandid(kiosk);
        expect(kiosk.shutters()).toBe(0);
        expect(kiosk.shows(COPY.takingFirst)).toBe(true);
        kiosk.shot(0).finish();
        await kiosk.run(0.5);
        expect(kiosk.shutters()).toBe(1);
        expect(kiosk.shows(COPY.firstTaken)).toBe(true);
        expect(kiosk.shows(COPY.holdFace)).toBe(false);
        kiosk.resumePreview();
        await kiosk.run(0.2);
        expect(kiosk.shows(COPY.holdFace)).toBe(false);
    });

    it('keeps the roast off the live preview that follows the candid', async () => {
        const kiosk = booth();
        kiosk.engine.trigger(0);
        await kiosk.run(TIMING.candid - 0.2);
        expect(kiosk.shows(ROAST.punchline)).toBe(true);
        await kiosk.run(0.4);
        kiosk.shot(0).finish();
        kiosk.resumePreview();
        await kiosk.run(0.3);
        expect(kiosk.shows(COPY.holdFace)).toBe(false);
        expect(kiosk.shows(ROAST.punchline)).toBe(false);
    });

    it('starts the smile prompt immediately when a slow candid preview resumes', async () => {
        const kiosk = booth();
        await untilCandid(kiosk);
        await kiosk.run(3);
        kiosk.shot(0).finish();
        await kiosk.run(0.3);
        expect(kiosk.shows(COPY.smile)).toBe(false);
        kiosk.resumePreview();
        await kiosk.run(0.1);
        expect(kiosk.shows(COPY.smile)).toBe(true);
    });

    it('gives up waiting for a preview that never comes back', async () => {
        const kiosk = booth();
        await untilCandid(kiosk);
        kiosk.shot(0).finish();
        await kiosk.run(BUDGET.previewBackMs / 1000 + 0.2);
        expect(kiosk.shows(COPY.holdFace)).toBe(false);
        expect(kiosk.shows(COPY.smile)).toBe(true);
    });

    it('requests the portrait on the first frame after the countdown', async () => {
        const kiosk = booth();
        await untilCandid(kiosk);
        kiosk.shot(0).finish();
        kiosk.resumePreview();
        await kiosk.run(TIMING.counts[0] - kiosk.engine.elapsed()!);
        for (const digit of ['3', '2', '1']) {
            expect(kiosk.shows(digit)).toBe(true);
            await kiosk.run(0.95);
            expect(kiosk.shot(1)).toBeUndefined();
            await kiosk.run(0.05);
        }
        expect(kiosk.shot(1)).toBeDefined();
        expect(kiosk.shutters()).toBe(1);
    });

    it('covers the preview for the portrait until the photo page', async () => {
        const kiosk = booth();
        await untilPortrait(kiosk);
        expect(kiosk.shows(COPY.holdStill)).toBe(true);
        expect(kiosk.shows(COPY.takingSecond)).toBe(true);
        await kiosk.run(2);
        expect(kiosk.shutters()).toBe(1);
        kiosk.shot(1).finish();
        await kiosk.run(0.2);
        expect(kiosk.shutters()).toBe(2);
        expect(kiosk.shows(COPY.holdStill)).toBe(false);
        expect(kiosk.shows(COPY.wait)).toBe(true);
    });

    it('makes way for the failure screen and returns for the retake', async () => {
        const kiosk = booth();
        await untilPortrait(kiosk);
        kiosk.shot(1).fail();
        await kiosk.run(0.2);
        expect(kiosk.engine.screen).toBe('fail');
        expect(kiosk.shutters()).toBe(1);
        expect(kiosk.shows(COPY.holdStill)).toBe(false);
        await kiosk.run((BUDGET.messageMs + BUDGET.retryMs) / 1000 + 0.2);
        expect(kiosk.engine.screen).toBe('run');
        expect(kiosk.shows(COPY.holdStill)).toBe(true);
    });

    it('never shows with a camera that takes photos without freezing', async () => {
        const kiosk = booth({ still: false });
        await untilCandid(kiosk);
        expect(kiosk.shows(COPY.holdFace)).toBe(false);
    });
});

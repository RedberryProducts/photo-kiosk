import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';

import { bandFor, blowDetector, BREATH, toReading, watchBreath } from './breath';

describe('bandFor', () => {
    it('starts each band at its floor', () => {
        expect([0, 399, 400, 1199, 1200, 2999, 3000, 5999, 6000, 9000].map(bandFor)).toEqual([
            0, 0, 1, 1, 2, 2, 3, 3, 4, 4,
        ]);
    });
});

describe('toReading', () => {
    it('takes the raw ADC value, and nothing else', () => {
        expect(toReading({ raw: 412, adc_voltage: 0.0515, fc22_voltage: 0.103 })).toBe(412);
        for (const body of [null, 412, {}, { raw: null }, { raw: '412' }, { error: 'sensor unavailable' }])
            expect(() => toReading(body)).toThrow();
    });
});

describe('blowDetector', () => {
    /** Feeds one reading every 250 ms and returns the bands it reported. */
    const run = (readings: number[], detect = blowDetector(), idle = true) =>
        readings.map((reading, i) => detect(reading, i * 250, idle)).filter((band) => band !== null);

    it('reports one blow by its peak, not its first reading', () => {
        expect(run([100, 120, 450, 1500, 3200, 2800, 1900, 900, 600, 500, 450])).toEqual([3]);
    });

    it('ignores calm air', () => {
        expect(run([100, 399, 250, 0, 180, 120, 90, 100, 100])).toEqual([]);
    });

    it('waits for calm air before it counts another blow', () => {
        const blow = [500, 700, 700, 600, 500, 500, 500];
        expect(run([100, ...blow, ...blow])).toEqual([1]);
        expect(run([100, ...blow, 100, ...blow])).toEqual([1, 1]);
    });

    it('ignores a reading that was already high when the booth opened', () => {
        expect(run([5000, 5000, 4000, 3000, 2000, 1000, 800, 700, 600])).toEqual([]);
    });

    it('never starts a run from a blow during another run', () => {
        const detect = blowDetector();
        run([100], detect);
        run([700, 2000, 2500], detect, false);
        expect(run([2000, 1500, 1200, 1000, 900, 800, 700, 600], detect)).toEqual([]);
    });
});

describe('watchBreath', () => {
    beforeEach(() => {
        vi.useFakeTimers();
        vi.spyOn(console, 'warn').mockImplementation(() => {});
    });
    afterEach(() => {
        vi.useRealTimers();
        vi.unstubAllGlobals();
        vi.restoreAllMocks();
    });

    it('goes offline after repeated failures, asks less often, and comes back', async () => {
        const fetching = vi.fn().mockRejectedValue(new Error('refused'));
        vi.stubGlobal('fetch', fetching);
        const available: boolean[] = [];
        const stop = watchBreath({ idle: () => true, onBlow: () => {}, onAvailable: (on) => available.push(on) });

        await vi.advanceTimersByTimeAsync(BREATH.everyMs * (BREATH.failures - 1));
        expect(available).toEqual([false]);
        expect(fetching).toHaveBeenCalledTimes(BREATH.failures);
        await vi.advanceTimersByTimeAsync(BREATH.retryMs - 1);
        expect(fetching).toHaveBeenCalledTimes(BREATH.failures);

        fetching.mockImplementation(async () => Response.json({ raw: 100 }));
        await vi.advanceTimersByTimeAsync(1);
        expect(available).toEqual([false, true]);
        stop();
    });

    it('stops reading when told to', async () => {
        const fetching = vi.fn().mockImplementation(async () => Response.json({ raw: 100 }));
        vi.stubGlobal('fetch', fetching);
        const stop = watchBreath({ idle: () => true, onBlow: () => {}, onAvailable: () => {} });
        await vi.advanceTimersByTimeAsync(0);
        stop();
        await vi.advanceTimersByTimeAsync(BREATH.retryMs * 2);
        expect(fetching).toHaveBeenCalledTimes(1);
    });
});

import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';

import { bandFor, blowDetector, BREATH, toReading, watchBreath } from './breath';

describe('bandFor', () => {
    it('starts each band at its floor above the resting level', () => {
        const rises = [400, 749, 750, 2499, 2500, 7999, 8000, 15000];
        expect(rises.map((rise) => bandFor(700 + rise, 700))).toEqual([1, 1, 2, 2, 3, 3, 4, 4]);
    });

    it('calls any rise a drink, and no rise sober', () => {
        expect([770, 750, 700, 610].map((peak) => bandFor(peak, 700))).toEqual([1, 0, 0, 0]);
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
    const detecting = () => {
        const detect = blowDetector();
        let now = 0;
        return (readings: number[], idle = true) =>
            readings.map((reading) => detect(reading, (now += 250), idle)).filter((band) => band !== null);
    };
    const rest = (level: number, seconds = 4) => Array.from({ length: seconds * 4 }, (_, i) => level + (i % 3) * 5);
    const twice = (readings: number[]) => readings.flatMap((reading) => [reading, reading]);

    it('hears a real blow recorded on the kiosk', () => {
        const calm = [561, 557, 557, 552, 553, 558, 555, 553, 556, 563, 549, 547, 549, 554, 551, 559, 549];
        const blow = [2545, 10665, 15076, 13378, 11944, 12436, 15614, 16448];
        expect(detecting()([...twice(calm), ...twice(blow)])).toEqual([4]);
    });

    it('hears a sober guest, whose breath lowers the reading', () => {
        const first = [736, 744, 734, 737, 744, 740, 730, 737, 738, 726, 723, 730, 719, 610, 638, 651, 661, 667, 672];
        const second = [701, 723, 721, 726, 717, 719, 730, 733, 726, 733, 715, 606, 481, 512, 538, 559, 571];
        expect(detecting()(twice(first))).toEqual([0]);
        expect(detecting()(twice(second))).toEqual([0]);
    });

    it('hears a guest who only had a little', () => {
        const first = [736, 731, 738, 729, 736, 742, 726, 730, 914, 1080, 1097, 1128, 1123, 1089, 1067, 1052];
        const second = [993, 990, 977, 985, 987, 993, 985, 987, 1076, 1257, 1260, 1249, 1208, 1171, 1153];
        expect(detecting()(twice(first))).toEqual([1]);
        expect(detecting()(twice(second))).toEqual([1]);
    });

    it('stays quiet while the sensor settles after a strong blow', () => {
        for (const seconds of [3, 8, 20, 60]) {
            const settling = Array.from({ length: 480 }, (_, i) => {
                const jitter = 1 + 0.01 * Math.sin(i * 2.4);
                return (560 + 15000 * Math.exp(-i / 4 / seconds)) * jitter;
            });
            expect(detecting()(settling)).toEqual([]);
        }
    });

    it('reports one blow by its peak above the resting level, not its first reading', () => {
        expect(detecting()([...rest(550), 1000, 2200, 3700, 3300, 2500, 1500, 1100, 900])).toEqual([3]);
        expect(detecting()([...rest(550), 800, 1100, 1250, 1200, 1100, 1000, 900, 800])).toEqual([1]);
    });

    it('ignores calm air at any resting level, however slowly it drifts', () => {
        const drift = Array.from({ length: 400 }, (_, i) => 550 + i * 10);
        for (const readings of [rest(120, 20), rest(550, 20), rest(3000, 20), drift, drift.toReversed()])
            expect(detecting()(readings)).toEqual([]);
    });

    it('hears the next guest while the sensor is still recovering', () => {
        const feed = detecting();
        const blow = [6000, 9000, 9000, 9000, 9000, 9000, 9000];
        expect(feed([...rest(550), ...blow])).toEqual([4]);
        const recovering = Array.from({ length: 40 }, (_, i) => 8000 - i * 150);
        expect(feed(recovering)).toEqual([]);
        // From a resting level near 3000 the same peak is a smaller rise.
        expect(feed(blow)).toEqual([3]);
    });

    it('ignores a reading that was already high when the booth opened', () => {
        expect(detecting()([5000, 5000, 4000, 3000, 2000, 1000, 800, 700, ...rest(600)])).toEqual([]);
    });

    it('never starts a run from a blow during another run', () => {
        const feed = detecting();
        feed(rest(550));
        feed([2700, 9000, 12000], false);
        expect(feed([11000, 9000, 7000, 5000, 3000, 2000, 1500, 1000, 800, ...rest(600)])).toEqual([]);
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

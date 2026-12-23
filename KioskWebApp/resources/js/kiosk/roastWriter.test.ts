import { afterEach, describe, expect, it, vi } from 'vite-plus/test';

import type { RoastPacket } from './content';
import { FALLBACKS } from './fallbacks';
import type { Seed } from './roast';
import { AVOID_LIMIT, roastLine, THEMES, validPacket } from './roast';
import { TEST_ROAST } from './roast.fixture';
import { RETRY_MS, RoastWriter } from './roastWriter';

const roast = (n: number): RoastPacket => ({ ...TEST_ROAST, setup: `Roast ${n}.` });

async function settle() {
    for (let i = 0; i < 5; i++) await Promise.resolve();
}

/** A model that answers only when the test says so. */
function slowModel() {
    const seeds: Seed[] = [];
    const answers: ((packet: RoastPacket | null) => void)[] = [];
    const writer = new RoastWriter((seed) => {
        seeds.push(seed);
        return new Promise((resolve) => answers.push(resolve));
    });
    const answer = async (n: number, packet: RoastPacket | null) => {
        answers[n](packet);
        await settle();
    };
    return { writer, seeds, answer };
}

afterEach(() => vi.useRealTimers());

describe('RoastWriter', () => {
    it('has the roast ready before the guest starts, and asks for it only once', async () => {
        const { writer, seeds, answer } = slowModel();
        writer.prepare();
        await answer(0, roast(1));
        writer.prepare();
        expect(seeds).toHaveLength(1);
        expect(writer.ready).toBe(true);
        expect(writer.take()).toEqual(roast(1));
    });

    it('starts the next roast as soon as one is taken, and avoids the one just used', async () => {
        const { writer, seeds, answer } = slowModel();
        writer.prepare();
        await answer(0, roast(1));
        writer.take();
        expect(seeds).toHaveLength(2);
        expect(seeds[1].avoid).toEqual([roastLine(roast(1))]);
        expect(seeds[1].theme).not.toBe(seeds[0].theme);
    });

    it('hands over a ready-made roast when the model is late, and keeps the late one for the next guest', async () => {
        const { writer, seeds, answer } = slowModel();
        writer.prepare();
        expect(writer.ready).toBe(false);
        expect(writer.failed).toBe(false);
        expect(FALLBACKS).toContain(writer.take());
        expect(seeds).toHaveLength(1);
        await answer(0, roast(1));
        expect(writer.take()).toEqual(roast(1));
    });

    it('knows when the model failed, and shows every ready-made roast before repeating one', async () => {
        const writer = new RoastWriter(() => Promise.reject(new Error('offline')));
        const shown = new Set<RoastPacket>();
        for (let i = 0; i < FALLBACKS.length; i++) {
            writer.prepare();
            await settle();
            expect(writer.failed).toBe(true);
            shown.add(writer.take());
        }
        writer.stop();
        expect(shown.size).toBe(FALLBACKS.length);
    });

    it('has only complete ready-made roasts within the prompt’s length rules', () => {
        const words = (text: string) => text.split(/\s+/).length;
        for (const packet of FALLBACKS) {
            const { setup, beat, punchline, ...followUp } = packet;
            expect(validPacket(packet)).toBe(true);
            for (const line of [setup, beat, punchline]) expect(words(line), line).toBeLessThanOrEqual(9);
            expect(words([setup, beat, punchline].join(' '))).toBeLessThanOrEqual(25);
            for (const bullet of Object.values(followUp)) expect(words(bullet), bullet).toBeLessThanOrEqual(10);
        }
    });

    it('keeps asking after a failure until a roast is written', async () => {
        vi.useFakeTimers();
        const { writer, seeds, answer } = slowModel();
        writer.prepare();
        await answer(0, null);
        expect(seeds).toHaveLength(1);
        vi.advanceTimersByTime(RETRY_MS);
        await answer(1, null);
        vi.advanceTimersByTime(RETRY_MS);
        await answer(2, roast(3));
        expect(seeds).toHaveLength(3);
        expect(writer.take()).toEqual(roast(3));
    });

    it('asks again at once when a guest starts after a failure', async () => {
        vi.useFakeTimers();
        const { writer, seeds, answer } = slowModel();
        writer.prepare();
        await answer(0, null);
        writer.prepare();
        vi.advanceTimersByTime(RETRY_MS);
        expect(seeds).toHaveLength(2);
    });

    it('stops asking once the booth is closed', async () => {
        vi.useFakeTimers();
        const { writer, seeds, answer } = slowModel();
        writer.prepare();
        writer.stop();
        await answer(0, null);
        vi.advanceTimersByTime(RETRY_MS * 2);
        expect(seeds).toHaveLength(1);
    });

    it('can start on any theme after a reload', () => {
        const first = new Set<string>();
        for (let i = 0; i < 300; i++) {
            const { writer, seeds } = slowModel();
            writer.prepare();
            first.add(seeds[0].theme);
        }
        expect(first.size).toBe(THEMES.length);
    });

    it('sends only the latest roasts to avoid', async () => {
        const { writer, seeds, answer } = slowModel();
        writer.prepare();
        for (let i = 0; i < AVOID_LIMIT + 2; i++) {
            await answer(i, roast(i));
            writer.take();
        }
        expect(seeds.at(-1)?.avoid).toHaveLength(AVOID_LIMIT);
        expect(seeds.at(-1)?.avoid.at(-1)).toBe(roastLine(roast(AVOID_LIMIT + 1)));
    });
});

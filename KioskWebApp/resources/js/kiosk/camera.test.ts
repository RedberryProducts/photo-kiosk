import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';

import type { Camera } from './camera';
import { freezingCamera } from './camera';

const image = (name: string) => ({ name, close() {} }) as unknown as ImageBitmap;

describe('freezingCamera', () => {
    let now: string;
    let webcam: Camera;

    beforeEach(() => {
        vi.useFakeTimers();
        vi.stubGlobal('createImageBitmap', async (source: { name: string }) => image(source.name));
        now = 'first';
        webcam = { live: true, source: () => image(now), crowns: () => [], track() {}, stop() {} };
    });

    afterEach(() => {
        vi.unstubAllGlobals();
        vi.useRealTimers();
    });

    const shown = (camera: Camera) => (camera.source('pose') as unknown as { name: string }).name;

    it('freezes the preview for a shot, then goes live again after the photo is back', async () => {
        const camera = freezingCamera(webcam);
        const photo = camera.still!(new AbortController().signal);
        await vi.advanceTimersByTimeAsync(0);
        now = 'later';
        expect(shown(camera)).toBe('first');

        const frozenAt = camera.lastFrameAt!();
        await vi.advanceTimersByTimeAsync(2600);
        await photo;
        expect(shown(camera)).toBe('first');
        expect(camera.lastFrameAt!()).toBe(frozenAt);

        await vi.advanceTimersByTimeAsync(500);
        expect(shown(camera)).toBe('later');
        expect(camera.lastFrameAt!()).toBeGreaterThan(frozenAt);
    });

    it('takes the photo during the freeze, not when it starts', async () => {
        const camera = freezingCamera(webcam);
        const photo = camera.still!(new AbortController().signal);
        await vi.advanceTimersByTimeAsync(500);
        now = 'moved';
        await vi.advanceTimersByTimeAsync(3000);
        expect(((await photo) as unknown as { name: string }).name).toBe('moved');
    });

    it('closes the photo when the session ends during the shot', async () => {
        const closed: string[] = [];
        vi.stubGlobal('createImageBitmap', async (source: { name: string }) => {
            const { name } = source;
            return { name, close: () => closed.push(name) };
        });
        const session = new AbortController();
        const photo = freezingCamera(webcam).still!(session.signal);
        const outcome = expect(photo).rejects.toBe('cleared');
        await vi.advanceTimersByTimeAsync(500);
        now = 'photo';
        await vi.advanceTimersByTimeAsync(1700);
        session.abort('cleared');
        await vi.advanceTimersByTimeAsync(500);
        await outcome;
        expect(closed).toContain('photo');
    });
});

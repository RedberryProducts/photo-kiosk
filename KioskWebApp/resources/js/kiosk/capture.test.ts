import { afterEach, expect, test, vi } from 'vite-plus/test';

import { frameToBlob } from './capture';

afterEach(() => vi.unstubAllGlobals());

test('frameToBlob rejects instead of throwing when the canvas fails synchronously', async () => {
    vi.stubGlobal('document', {
        createElement() {
            throw new Error('canvas blew up');
        },
    });

    const result = frameToBlob({ videoWidth: 1920, videoHeight: 1080 } as HTMLVideoElement);

    await expect(result).rejects.toThrow('canvas blew up');
});

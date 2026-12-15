import { describe, expect, it, vi } from 'vite-plus/test';

import { openCamera } from './useCamera';

function fakeStream() {
    const tracks = [{ stop: vi.fn() }, { stop: vi.fn() }];

    return { stream: { getTracks: () => tracks } as unknown as MediaStream, tracks };
}

function fakeMedia(getUserMedia: () => Promise<MediaStream>) {
    return { getUserMedia: vi.fn(getUserMedia) } as unknown as MediaDevices;
}

const flush = () => new Promise((resolve) => setTimeout(resolve, 0));

describe('openCamera', () => {
    it('reports unavailable when permission is denied', async () => {
        const media = fakeMedia(() => Promise.reject(new DOMException('denied', 'NotAllowedError')));
        const onStream = vi.fn();
        const onUnavailable = vi.fn();

        openCamera(media, onStream, onUnavailable);
        await flush();

        expect(onUnavailable).toHaveBeenCalledOnce();
        expect(onStream).not.toHaveBeenCalled();
    });

    it('reports unavailable when there is no mediaDevices', async () => {
        const onUnavailable = vi.fn();

        openCamera(undefined, vi.fn(), onUnavailable);
        await flush();

        expect(onUnavailable).toHaveBeenCalledOnce();
    });

    it('reports unavailable when getUserMedia throws synchronously', async () => {
        const media = {
            getUserMedia: () => {
                throw new TypeError('insecure context');
            },
        } as unknown as MediaDevices;
        const onUnavailable = vi.fn();

        openCamera(media, vi.fn(), onUnavailable);
        await flush();

        expect(onUnavailable).toHaveBeenCalledOnce();
    });

    it('requests the front camera without audio', async () => {
        const { stream } = fakeStream();
        const getUserMedia = vi.fn(() => Promise.resolve(stream));

        openCamera({ getUserMedia } as unknown as MediaDevices, vi.fn(), vi.fn());
        await flush();

        expect(getUserMedia).toHaveBeenCalledWith({
            video: { facingMode: 'user', width: { ideal: 1920 }, height: { ideal: 1080 } },
            audio: false,
        });
    });

    it('stops every track when closed', async () => {
        const { stream, tracks } = fakeStream();
        const onStream = vi.fn();

        const close = openCamera(
            fakeMedia(() => Promise.resolve(stream)),
            onStream,
            vi.fn(),
        );
        await flush();
        expect(onStream).toHaveBeenCalledWith(stream);

        close();

        for (const track of tracks) {
            expect(track.stop).toHaveBeenCalledOnce();
        }
    });

    it('stops a stream that arrives after it was closed', async () => {
        const { stream, tracks } = fakeStream();
        let resolve: (stream: MediaStream) => void = () => {};
        const onStream = vi.fn();
        const onUnavailable = vi.fn();

        const close = openCamera(
            fakeMedia(() => new Promise((r) => (resolve = r))),
            onStream,
            onUnavailable,
        );
        await flush();
        close();
        resolve(stream);
        await flush();

        expect(onStream).not.toHaveBeenCalled();
        expect(onUnavailable).not.toHaveBeenCalled();
        for (const track of tracks) {
            expect(track.stop).toHaveBeenCalledOnce();
        }
    });
});

import { describe, expect, it } from 'vite-plus/test';

import { readMjpeg } from './mjpeg';

const encoder = new TextEncoder();

function part(jpeg: string) {
    return `--frame\r\nContent-Type: image/jpeg\r\nContent-Length: ${jpeg.length}\r\n\r\n${jpeg}\r\n`;
}

function streamOf(text: string, chunkSize: number) {
    const bytes = encoder.encode(text);
    return new ReadableStream<Uint8Array>({
        start(controller) {
            for (let i = 0; i < bytes.length; i += chunkSize) controller.enqueue(bytes.slice(i, i + chunkSize));
            controller.close();
        },
    });
}

async function framesOf(text: string, chunkSize: number) {
    const frames: string[] = [];
    await readMjpeg(streamOf(text, chunkSize), (jpeg) => frames.push(new TextDecoder().decode(jpeg)));
    return frames;
}

describe('readMjpeg', () => {
    it('hands over each frame of the stream', async () => {
        expect(await framesOf(part('first frame') + part('second frame'), 1024)).toEqual([
            'first frame',
            'second frame',
        ]);
    });

    it('puts frames back together across small chunks', async () => {
        expect(await framesOf(part('first frame') + part('second frame'), 3)).toEqual(['first frame', 'second frame']);
    });

    it('waits for a frame that is still arriving', async () => {
        expect(await framesOf(part('whole') + part('cut off').slice(0, -6), 4)).toEqual(['whole']);
    });
});

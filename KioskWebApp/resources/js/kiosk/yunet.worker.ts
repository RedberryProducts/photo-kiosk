import * as ort from 'onnxruntime-web/wasm';

import type { FaceBox } from './heads';
import { decodeYuNet, toYuNetInput, YUNET } from './yunet';

export type YuNetRequest =
    | { type: 'init'; model: string; wasm: { mjs: string; wasm: string } }
    | { type: 'detect'; id: number; frame: ImageBitmap };

export type YuNetReply =
    | { type: 'ready' }
    | { type: 'failed'; message: string }
    | { type: 'boxes'; id: number; boxes: FaceBox[] }
    | { type: 'error'; id: number; message: string };

let session: ort.InferenceSession | null = null;
let canvas: OffscreenCanvas | null = null;

const reply = (message: YuNetReply) => self.postMessage(message);

async function init(model: string, wasm: { mjs: string; wasm: string }) {
    try {
        ort.env.wasm.wasmPaths = wasm;
        session = await ort.InferenceSession.create(model, { executionProviders: ['wasm'] });
        reply({ type: 'ready' });
    } catch (error) {
        reply({ type: 'failed', message: String(error) });
    }
}

async function detect(id: number, frame: ImageBitmap) {
    try {
        if (!session) throw new Error('YuNet is not ready');
        const { width, height } = frame;
        if (!canvas || canvas.width !== width || canvas.height !== height) canvas = new OffscreenCanvas(width, height);
        const ctx = canvas.getContext('2d', { willReadFrequently: true });
        if (!ctx) throw new Error('Canvas unavailable');
        ctx.drawImage(frame, 0, 0);
        const { data } = ctx.getImageData(0, 0, width, height);
        const input = new ort.Tensor('float32', toYuNetInput(data, width, height), [1, 3, YUNET.size, YUNET.size]);
        const results = await session.run({ [session.inputNames[0]]: input });
        const outputs = Object.fromEntries(
            Object.entries(results).map(([key, tensor]) => [key, tensor.data as Float32Array]),
        );
        reply({ type: 'boxes', id, boxes: decodeYuNet(outputs) });
    } catch (error) {
        reply({ type: 'error', id, message: String(error) });
    } finally {
        frame.close();
    }
}

self.addEventListener('message', (event: MessageEvent<YuNetRequest>) => {
    const request = event.data;
    if (request.type === 'init') void init(request.model, request.wasm);
    else void detect(request.id, request.frame);
});

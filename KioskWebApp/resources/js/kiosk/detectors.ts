import * as ort from 'onnxruntime-web/wasm';
import ortLoaderPath from 'onnxruntime-web/ort-wasm-simd-threaded.mjs?url';
import ortBinaryPath from 'onnxruntime-web/ort-wasm-simd-threaded.wasm?url';

import type { FaceBox } from './heads';
import { decodeYuNet, toYuNetInput, YUNET } from './yunet';

export interface Detector {
    size: number;
    detect(frame: HTMLCanvasElement, ctx: CanvasRenderingContext2D): Promise<FaceBox[]>;
    close(): void;
}

const MODEL = '/wb/models/face_detection_yunet_2023mar.onnx';

export async function createDetector(): Promise<Detector> {
    ort.env.wasm.wasmPaths = { mjs: ortLoaderPath, wasm: ortBinaryPath };
    const session = await ort.InferenceSession.create(MODEL, { executionProviders: ['wasm'] });
    const name = session.inputNames[0];
    return {
        size: YUNET.size,
        async detect(frame, ctx) {
            const { data } = ctx.getImageData(0, 0, frame.width, frame.height);
            const input = new ort.Tensor('float32', toYuNetInput(data, frame.width, frame.height), [
                1,
                3,
                YUNET.size,
                YUNET.size,
            ]);
            const results = await session.run({ [name]: input });
            return decodeYuNet(
                Object.fromEntries(Object.entries(results).map(([key, tensor]) => [key, tensor.data as Float32Array])),
            );
        },
        close: () => void session.release(),
    };
}

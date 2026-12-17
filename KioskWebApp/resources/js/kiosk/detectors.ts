import ortLoaderPath from 'onnxruntime-web/ort-wasm-simd-threaded.mjs?url';
import ortBinaryPath from 'onnxruntime-web/ort-wasm-simd-threaded.wasm?url';

import type { FaceBox } from './heads';
import { startModuleWorker } from './worker';
import { YUNET } from './yunet';
import type { YuNetReply, YuNetRequest } from './yunet.worker';
import workerUrl from './yunet.worker.ts?worker&url';

export interface Detector {
    size: number;
    detect(frame: ImageBitmap): Promise<FaceBox[]>;
    close(): void;
}

const MODEL = '/wb/models/face_detection_yunet_2023mar.onnx';

const absolute = (path: string) => new URL(path, location.href).href;

export async function createDetector(): Promise<Detector> {
    const worker = startModuleWorker(workerUrl);
    const pending = new Map<number, { resolve: (boxes: FaceBox[]) => void; reject: (error: Error) => void }>();
    let next = 0;
    let failure: Error | null = null;
    const send = (request: YuNetRequest, transfer: Transferable[] = []) => {
        if (failure) {
            if (request.type === 'detect') {
                request.frame.close();
                pending.delete(request.id);
            }
            throw failure;
        }
        worker.postMessage(request, transfer);
    };

    const ready = new Promise<void>((resolve, reject) => {
        worker.addEventListener('error', (event) => {
            failure = new Error(event.message || 'YuNet worker failed');
            reject(failure);
            for (const call of pending.values()) call.reject(failure);
            pending.clear();
            worker.terminate();
        });
        worker.addEventListener('message', ({ data }: MessageEvent<YuNetReply>) => {
            if (data.type === 'ready') resolve();
            else if (data.type === 'failed') reject(new Error(data.message));
            else {
                const call = pending.get(data.id);
                pending.delete(data.id);
                if (data.type === 'boxes') call?.resolve(data.boxes);
                else call?.reject(new Error(data.message));
            }
        });
    });

    send({
        type: 'init',
        model: absolute(MODEL),
        wasm: { mjs: absolute(ortLoaderPath), wasm: absolute(ortBinaryPath) },
    });
    try {
        await ready;
    } catch (error) {
        worker.terminate();
        throw error;
    }

    return {
        size: YUNET.size,
        detect(frame) {
            const id = next++;
            return new Promise((resolve, reject) => {
                pending.set(id, { resolve, reject });
                send({ type: 'detect', id, frame }, [frame]);
            });
        },
        close() {
            worker.terminate();
            for (const call of pending.values()) call.reject(new Error('YuNet closed'));
            pending.clear();
        },
    };
}

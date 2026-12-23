import type { Detector } from './detectors';
import { createDetector } from './detectors';
import type { Head, SeenHead } from './heads';
import { holdHeads, toStageHeads } from './heads';
import { view } from './stage';

export interface HeadTracker {
    heads(): Head[];
    track(on: boolean): void;
    stop(): void;
}

const SAMPLE_MS = 200;

type Frame = HTMLVideoElement | ImageBitmap;

function frameSize(frame: Frame | null): [number, number] {
    if (!frame) return [0, 0];
    if (frame instanceof HTMLVideoElement) {
        return frame.readyState < 2 ? [0, 0] : [frame.videoWidth, frame.videoHeight];
    }
    return [frame.width, frame.height];
}

export function startHeadTracker(current: () => Frame | null): HeadTracker {
    let seen: SeenHead[] = [];
    let active = true;
    let busy = false;
    let detector: Detector | null = null;
    let stopped = false;

    createDetector()
        .then((ready) => {
            if (stopped) ready.close();
            else detector = ready;
        })
        .catch((error: unknown) => console.warn('Face detection unavailable', error));

    const sample = async () => {
        const source = current();
        const [width, height] = frameSize(source);
        if (busy || !active || !detector || !source || !width) return;
        const scale = detector.size / Math.max(width, height);
        const frame = { width: Math.round(width * scale), height: Math.round(height * scale) };
        busy = true;
        try {
            const bitmap = await createImageBitmap(source, {
                resizeWidth: frame.width,
                resizeHeight: frame.height,
                resizeQuality: 'low',
            });
            const boxes = await detector.detect(bitmap);
            if (active) seen = holdHeads(seen, toStageHeads(boxes, frame, true, view), performance.now());
        } catch (error) {
            console.warn('Face detection failed', error);
            seen = [];
            detector?.close();
            detector = null;
        } finally {
            busy = false;
        }
    };
    const timer = setInterval(() => void sample(), SAMPLE_MS);

    return {
        heads: () => seen.map(({ head }) => head),
        track(on) {
            if (!on) seen = [];
            active = on;
        },
        stop() {
            stopped = true;
            clearInterval(timer);
            detector?.close();
            detector = null;
        },
    };
}

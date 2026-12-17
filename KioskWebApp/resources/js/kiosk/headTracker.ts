import type { Detector } from './detectors';
import { createDetector } from './detectors';
import type { Head, SeenHead } from './heads';
import { holdHeads, toStageHeads } from './heads';

export interface HeadTracker {
    heads(): Head[];
    track(on: boolean): void;
    stop(): void;
}

const SAMPLE_MS = 200;

export function startHeadTracker(video: HTMLVideoElement): HeadTracker {
    let seen: SeenHead[] = [];
    let active = true;
    let busy = false;
    let detector: Detector | null = null;
    let stopped = false;
    const frame = document.createElement('canvas');
    const ctx = frame.getContext('2d', { willReadFrequently: true });

    createDetector()
        .then((ready) => {
            if (stopped) ready.close();
            else detector = ready;
        })
        .catch((error: unknown) => console.warn('Face detection unavailable', error));

    const sample = async () => {
        if (busy || !active || !detector || !ctx || video.readyState < 2 || !video.videoWidth) return;
        const scale = detector.size / Math.max(video.videoWidth, video.videoHeight);
        const width = Math.round(video.videoWidth * scale);
        const height = Math.round(video.videoHeight * scale);
        if (frame.width !== width || frame.height !== height) {
            frame.width = width;
            frame.height = height;
        }
        ctx.drawImage(video, 0, 0, width, height);
        busy = true;
        try {
            const boxes = await detector.detect(frame, ctx);
            if (active) seen = holdHeads(seen, toStageHeads(boxes, frame, true), performance.now());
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

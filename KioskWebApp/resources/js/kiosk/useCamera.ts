import { useCallback, useEffect, useRef, useState, type RefObject } from 'react';

import { frameToBlob, placeholderBlob } from './capture';

export type CameraStatus = 'off' | 'starting' | 'live' | 'unavailable';

const CONSTRAINTS: MediaStreamConstraints = {
    video: { facingMode: 'user', width: { ideal: 1920 }, height: { ideal: 1080 } },
    audio: false,
};

function stopTracks(stream: MediaStream) {
    for (const track of stream.getTracks()) {
        track.stop();
    }
}

// Never throws: a denied permission or missing camera only calls onUnavailable, so the flow goes on.
// The returned close() also stops a stream that resolves after it was called.
export function openCamera(
    media: MediaDevices | undefined,
    onStream: (stream: MediaStream) => void,
    onUnavailable: () => void,
): () => void {
    let closed = false;
    let stream: MediaStream | null = null;

    Promise.resolve()
        .then(() => {
            if (!media?.getUserMedia) {
                throw new Error('Camera API unavailable');
            }

            return media.getUserMedia(CONSTRAINTS);
        })
        .then(
            (opened) => {
                if (closed) {
                    stopTracks(opened);

                    return;
                }

                stream = opened;
                onStream(opened);
            },
            () => {
                if (!closed) {
                    onUnavailable();
                }
            },
        );

    return () => {
        closed = true;

        if (stream) {
            stopTracks(stream);
        }
    };
}

export function useCamera(active: boolean): {
    status: CameraStatus;
    videoRef: RefObject<HTMLVideoElement | null>;
    capture: () => Promise<Blob>;
} {
    const videoRef = useRef<HTMLVideoElement | null>(null);
    const [result, setResult] = useState<'live' | 'unavailable' | null>(null);

    useEffect(() => {
        if (!active) {
            return;
        }

        const close = openCamera(
            navigator.mediaDevices as MediaDevices | undefined,
            (stream) => {
                if (videoRef.current) {
                    videoRef.current.srcObject = stream;
                }

                setResult('live');
            },
            () => setResult('unavailable'),
        );

        return () => {
            close();

            if (videoRef.current) {
                videoRef.current.srcObject = null;
            }

            setResult(null);
        };
    }, [active]);

    const capture = useCallback(() => {
        const video = videoRef.current;

        if (!video || video.videoWidth === 0) {
            return placeholderBlob();
        }

        return frameToBlob(video).catch(() => placeholderBlob());
    }, []);

    return { status: active ? (result ?? 'starting') : 'off', videoRef, capture };
}

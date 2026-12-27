import { useEffect, useState } from 'react';

import { composeFramedImages } from './framedImages';
import type { FramedImages } from './framedImages';
import type { GalleryPhoto, View } from './types';

type FramedState =
    | { status: 'loading' }
    | { status: 'failed' }
    | { status: 'ready'; images: FramedImages; preview: string };

export function useFramedImages(photos: GalleryPhoto[], baseName: string, view: View, downloadsOpen: boolean) {
    const [attempt, setAttempt] = useState(0);
    const pair = useFrame(photos, baseName, 'pair', view === 'pair', attempt);
    const before = useFrame(photos, baseName, 'before', view === 'before' || downloadsOpen, attempt);
    const after = useFrame(photos, baseName, 'after', view === 'after' || downloadsOpen, attempt);
    return {
        state: { pair, before, after }[view],
        singles: {
            before: before.status === 'ready' ? before.images.photo : null,
            after: after.status === 'ready' ? after.images.photo : null,
        },
        retry: () => setAttempt((count) => count + 1),
    };
}

function useFrame(photos: GalleryPhoto[], baseName: string, view: View, enabled: boolean, attempt: number) {
    const [state, setState] = useState<FramedState>({ status: 'loading' });
    // Partial Inertia reloads can replace the array without changing either image.
    const before = photos[0]?.url;
    const after = photos[1]?.url;

    useEffect(() => {
        if (!enabled) {
            setState({ status: 'loading' });
            return;
        }
        const controller = new AbortController();
        let preview: string | undefined;
        setState({ status: 'loading' });
        composeFramedImages(before, after, baseName, view, controller.signal)
            .then((images) => {
                if (controller.signal.aborted) return;
                preview = URL.createObjectURL(images.photo);
                setState({ status: 'ready', images, preview });
            })
            .catch(() => {
                if (!controller.signal.aborted) setState({ status: 'failed' });
            });
        return () => {
            controller.abort();
            if (preview) URL.revokeObjectURL(preview);
        };
    }, [before, after, baseName, view, enabled, attempt]);

    return state;
}

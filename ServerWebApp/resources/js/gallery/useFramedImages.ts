import { useEffect, useMemo, useState } from 'react';

import { composeFramedImages } from './framedImages';
import type { FramedImages } from './framedImages';
import type { GalleryPhoto, View } from './types';

type FramedState =
    | { status: 'loading' }
    | { status: 'failed' }
    | { status: 'ready'; images: FramedImages; previews: Record<View, string> };

export function useFramedImages(photos: GalleryPhoto[], baseName: string) {
    const [state, setState] = useState<FramedState>({ status: 'loading' });
    const [attempt, setAttempt] = useState(0);
    const sources = useMemo(() => photos, [photos]);

    useEffect(() => {
        let active = true;
        let previews: string[] = [];
        setState({ status: 'loading' });

        composeFramedImages(sources, baseName)
            .then((images) => {
                if (!active) {
                    return;
                }
                const urls = {
                    pair: URL.createObjectURL(images.photo.pair),
                    before: URL.createObjectURL(images.photo.before),
                    after: URL.createObjectURL(images.photo.after),
                };
                previews = Object.values(urls);
                setState({ status: 'ready', images, previews: urls });
            })
            .catch(() => active && setState({ status: 'failed' }));

        return () => {
            active = false;
            previews.forEach((url) => URL.revokeObjectURL(url));
        };
    }, [sources, baseName, attempt]);

    return { state, retry: () => setAttempt((count) => count + 1) };
}

import { useEffect, useState } from 'react';

import { composeFramedPair, FRAMED_FILENAME } from './framedPair';
import type { SharedPhoto } from './sharePhoto';

export function useFramedPair(photos: SharedPhoto[]): SharedPhoto | null {
    const [framed, setFramed] = useState<SharedPhoto | null>(null);
    const [before, after] = photos;

    useEffect(() => {
        if (!before || !after) {
            return;
        }

        let url = '';
        let cancelled = false;

        void composeFramedPair(before, after)
            .then((blob) => {
                if (cancelled) {
                    return;
                }

                url = URL.createObjectURL(blob);
                setFramed({ url, filename: FRAMED_FILENAME });
            })
            .catch(() => setFramed(null));

        return () => {
            cancelled = true;

            if (url) {
                URL.revokeObjectURL(url);
            }
        };
    }, [before, after]);

    return framed;
}

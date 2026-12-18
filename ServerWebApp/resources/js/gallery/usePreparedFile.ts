import { useEffect, useState } from 'react';

import { photoFile } from './sharePhoto';
import type { SharedPhoto } from './sharePhoto';

export function usePreparedFile(photo: SharedPhoto): File | null {
    const [prepared, setPrepared] = useState<{ url: string; file: File } | null>(null);

    useEffect(() => {
        let cancelled = false;

        void photoFile(photo)
            .then((file) => {
                if (!cancelled) {
                    setPrepared({ url: photo.url, file });
                }
            })
            .catch(() => undefined);

        return () => {
            cancelled = true;
        };
    }, [photo]);

    return prepared?.url === photo.url ? prepared.file : null;
}

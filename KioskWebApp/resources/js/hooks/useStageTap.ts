import { useCallback } from 'react';

import type { Kiosk } from '@/kiosk/engine';
import { toStagePoint } from '@/kiosk/stage';

export function useStageTap(engine: Kiosk | null) {
    return useCallback(
        (event: React.PointerEvent<HTMLCanvasElement>) => {
            const [x, y] = toStagePoint(event.currentTarget.getBoundingClientRect(), event.clientX, event.clientY);
            engine?.tap(x, y);
        },
        [engine],
    );
}

import { useEffect } from 'react';

export function useIdleReset(enabled: boolean, ms: number, onIdle: () => void): void {
    useEffect(() => {
        if (!enabled) {
            return;
        }

        let timer = setTimeout(onIdle, ms);
        const restart = () => {
            clearTimeout(timer);
            timer = setTimeout(onIdle, ms);
        };

        window.addEventListener('pointerdown', restart);

        return () => {
            clearTimeout(timer);
            window.removeEventListener('pointerdown', restart);
        };
    }, [enabled, ms, onIdle]);
}

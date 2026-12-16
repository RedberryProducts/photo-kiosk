import { useEffect, useState } from 'react';

export function useToggleKey(key: string, initial: boolean) {
    const [on, setOn] = useState(initial);
    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if (event.key.toLowerCase() === key) setOn((value) => !value);
        };
        addEventListener('keydown', onKey);
        return () => removeEventListener('keydown', onKey);
    }, [key]);
    return on;
}

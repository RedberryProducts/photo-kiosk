import { useEffect, useState } from 'react';

const TOAST_DURATION_MS = 2300;

export function useToast() {
    const [message, setMessage] = useState('');

    useEffect(() => {
        if (!message) {
            return;
        }
        const timer = setTimeout(() => setMessage(''), TOAST_DURATION_MS);

        return () => clearTimeout(timer);
    }, [message]);

    return { message, show: setMessage };
}

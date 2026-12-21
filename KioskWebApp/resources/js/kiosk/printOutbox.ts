export const OUTBOX_KEY = 'kiosk.print-outbox';

export interface PrintOutbox {
    add(sessionId: string): void;
    flush(): Promise<void>;
    /** Flushes now and then every retry interval. Returns a function that stops the retries. */
    start(): () => void;
}

/**
 * Print reports wait in localStorage until the server accepts them, so a reload, a power cut or a long
 * Wi-Fi drop delays the count without losing prints. The server counts each session once, so repeats are safe.
 */
export function createPrintOutbox(
    storage: Storage,
    send: (sessionId: string) => Promise<boolean>,
    retryMs = 30_000,
): PrintOutbox {
    const read = (): string[] => {
        try {
            const ids: unknown = JSON.parse(storage.getItem(OUTBOX_KEY) ?? '[]');
            return Array.isArray(ids) ? ids.filter((id): id is string => typeof id === 'string') : [];
        } catch {
            return [];
        }
    };
    const write = (ids: string[]) => storage.setItem(OUTBOX_KEY, JSON.stringify(ids));

    let flushing: Promise<void> | null = null;
    const run = async () => {
        for (const id of read()) {
            if (await send(id)) write(read().filter((pending) => pending !== id));
        }
    };

    const outbox: PrintOutbox = {
        add(sessionId) {
            const ids = read();
            if (!ids.includes(sessionId)) write([...ids, sessionId]);
            void outbox.flush();
        },
        flush() {
            flushing ??= run().finally(() => {
                flushing = null;
            });
            return flushing;
        },
        start() {
            void outbox.flush();
            const timer = setInterval(() => void outbox.flush(), retryMs);
            return () => clearInterval(timer);
        },
    };

    return outbox;
}

/** Resolves true when the report is settled (accepted, or refused for good) and false when it should be retried. */
export async function sendPrintReport(sessionId: string): Promise<boolean> {
    try {
        const response = await fetch(`/api/photo-sessions/${sessionId}/print`, {
            method: 'POST',
            headers: { Accept: 'application/json' },
        });
        const refusedForGood = response.status >= 400 && response.status < 500 && ![408, 429].includes(response.status);
        return response.ok || refusedForGood;
    } catch {
        return false;
    }
}

/** The browser's storage, or undefined when policy disables it: then the booth runs and simply reports no prints. */
export function browserStorage(scope: Window = window): Storage | undefined {
    try {
        return scope.localStorage;
    } catch (error) {
        console.error(error);
        return undefined;
    }
}

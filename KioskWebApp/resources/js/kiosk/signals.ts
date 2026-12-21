/** A signal that aborts with the session or after ms, whichever comes first; call done when the request ends. */
export function abortWithin(session: AbortSignal, ms: number) {
    const controller = new AbortController();
    const stop = () => controller.abort();
    const timer = setTimeout(stop, Math.max(1, ms));
    session.addEventListener('abort', stop, { once: true });
    if (session.aborted) stop();
    return {
        signal: controller.signal,
        done: () => {
            clearTimeout(timer);
            session.removeEventListener('abort', stop);
        },
    };
}

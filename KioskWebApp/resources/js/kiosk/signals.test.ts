import { afterEach, describe, expect, it, vi } from 'vite-plus/test';

import { abortWithin } from './signals';

describe('abortWithin', () => {
    afterEach(() => vi.useRealTimers());

    it('aborts when the time runs out', () => {
        vi.useFakeTimers();
        const request = abortWithin(new AbortController().signal, 1000);

        vi.advanceTimersByTime(999);
        expect(request.signal.aborted).toBe(false);
        vi.advanceTimersByTime(1);
        expect(request.signal.aborted).toBe(true);
    });

    it('aborts with the session', () => {
        const session = new AbortController();
        const request = abortWithin(session.signal, 60_000);

        session.abort();

        expect(request.signal.aborted).toBe(true);
        request.done();
    });

    it('is aborted already when the session was', () => {
        const session = new AbortController();
        session.abort();

        expect(abortWithin(session.signal, 60_000).signal.aborted).toBe(true);
    });

    it('stops watching once the request is done', () => {
        vi.useFakeTimers();
        const session = new AbortController();
        const request = abortWithin(session.signal, 1000);

        request.done();
        vi.advanceTimersByTime(5000);
        session.abort();

        expect(request.signal.aborted).toBe(false);
    });
});

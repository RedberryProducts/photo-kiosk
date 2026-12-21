import { describe, expect, it } from 'vite-plus/test';

import { failureText, responseFailure, showsFailure } from './failure';

describe('failureText', () => {
    it('names the error and its message', () => {
        expect(failureText(new TypeError('Failed to fetch'))).toBe('TypeError: Failed to fetch');
        expect(failureText('timeout')).toBe('timeout');
    });
});

describe('responseFailure', () => {
    it('includes the status and the server reason', async () => {
        const response = new Response(
            JSON.stringify({ message: 'No gallery link this time.', error: 'NoSuchBucket' }),
            {
                status: 503,
            },
        );
        expect((await responseFailure(response, 'Photo delivery')).message).toBe(
            'Photo delivery failed with 503: No gallery link this time. NoSuchBucket',
        );
    });

    it('keeps the status when the body is not JSON', async () => {
        expect((await responseFailure(new Response('oops', { status: 502 }), 'Printing')).message).toBe(
            'Printing failed with 502',
        );
    });
});

describe('showsFailure', () => {
    it('shows details only on the fallback screens', () => {
        expect(showsFailure('queued')).toBe(true);
        expect(showsFailure('idle')).toBe(false);
    });
});

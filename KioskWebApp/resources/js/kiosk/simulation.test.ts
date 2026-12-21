import { describe, expect, it } from 'vite-plus/test';

import { readKioskQuery } from './simulation';

describe('readKioskQuery', () => {
    it('delivers to the server by default', () => {
        expect(readKioskQuery('').liveGallery).toBe(true);
    });

    it('keeps the demo gallery link with ?gallery=demo', () => {
        expect(readKioskQuery('?gallery=demo').liveGallery).toBe(false);
    });
});

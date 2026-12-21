import { describe, expect, it } from 'vite-plus/test';

import { readKioskQuery } from './simulation';

describe('readKioskQuery', () => {
    it('delivers to the server by default', () => {
        expect(readKioskQuery('').liveGallery).toBe(true);
    });

    it('keeps the demo gallery link with ?gallery=demo', () => {
        expect(readKioskQuery('?gallery=demo').liveGallery).toBe(false);
    });

    it('prints on the real printer by default', () => {
        expect(readKioskQuery('').livePrinter).toBe(true);
    });

    it('fakes the printer with ?printer=demo', () => {
        expect(readKioskQuery('?printer=demo').livePrinter).toBe(false);
    });

    it('takes photos with the webcam by default', () => {
        expect(readKioskQuery('').dslrCamera).toBe(false);
    });

    it('takes photos with the DSLR and keeps the webcam preview with ?camera=dslr', () => {
        expect(readKioskQuery('?camera=dslr')).toMatchObject({ dslrCamera: true, liveCamera: true });
    });
});

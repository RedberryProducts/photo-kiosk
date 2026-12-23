import { createElement } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vite-plus/test';

import { TEST_ROAST } from '@/kiosk/roast.fixture';

import { DamageReceipt } from './DamageReceipt';

function receipt(number: number | null): string {
    const details = {
        packet: TEST_ROAST,
        scores: [40, 60] as [number, number],
        url: 'https://server.test/s/1',
        number,
        venue: 'Zeche',
        date: new Date(2026, 11, 23, 22, 15),
    };
    return renderToStaticMarkup(createElement(DamageReceipt, { details }));
}

describe('DamageReceipt', () => {
    it('prints the report number guests search for', () => {
        expect(receipt(257)).toContain('DAMAGE REPORT #0257');
    });

    it('prints no number when the server gave none', () => {
        const html = receipt(null);
        expect(html).toContain('DAMAGE REPORT');
        expect(html).not.toMatch(/DAMAGE REPORT\s*#/);
    });
});

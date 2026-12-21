import { describe, expect, it } from 'vitest';
import { type Kiosk, paperLow } from './admin';

const kiosk = (overrides: Partial<Kiosk>): Kiosk => ({
    id: 1,
    name: 'Booth A',
    created_at: '2026-12-21T10:00:00Z',
    print_limit: 500,
    print_warn_at: 20,
    sms_phones: [],
    printed_count: 0,
    ...overrides,
});

describe('paperLow', () => {
    it('is never low without a limit', () => {
        expect(paperLow(kiosk({ print_limit: null, printed_count: 9999 }))).toBe(false);
    });

    it('is not low just before the warning point', () => {
        expect(paperLow(kiosk({ printed_count: 479 }))).toBe(false);
    });

    it('is low at the warning point and past the limit', () => {
        expect(paperLow(kiosk({ printed_count: 480 }))).toBe(true);
        expect(paperLow(kiosk({ printed_count: 600 }))).toBe(true);
    });
});

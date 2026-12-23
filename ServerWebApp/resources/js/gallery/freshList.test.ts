import { describe, expect, it } from 'vite-plus/test';

import { freshListUrl } from './freshList';

describe('freshListUrl', () => {
    const list = 'https://party.test/gallery/local-party?view=coverup&hour=22&until=1798013632046&page=2';

    it('drops the cutoff when the guest refreshes the list, keeping the rest of it', () => {
        expect(freshListUrl(list, { type: 'reload', name: list })).toBe(
            '/gallery/local-party?view=coverup&hour=22&page=2',
        );
    });

    it('keeps the cutoff on any other way in', () => {
        expect(freshListUrl(list, { type: 'navigate', name: list })).toBeNull();
        expect(freshListUrl(list, { type: 'back_forward', name: list })).toBeNull();
        expect(freshListUrl(list, undefined)).toBeNull();
    });

    it('keeps the cutoff of a list reached after another page was reloaded', () => {
        const visit = 'https://party.test/gallery/local-party/40?view=coverup&until=1798013632046';
        expect(freshListUrl(list, { type: 'reload', name: visit })).toBeNull();
    });

    it('leaves a list without a cutoff alone', () => {
        const plain = 'https://party.test/gallery/local-party';
        expect(freshListUrl(plain, { type: 'reload', name: plain })).toBeNull();
    });
});

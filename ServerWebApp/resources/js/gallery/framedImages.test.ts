import { beforeEach, describe, expect, it, vi } from 'vite-plus/test';

import { canvasFile, loadImage } from './files';
import { composeFramedImages } from './framedImages';

vi.mock('./files', () => ({
    loadImage: vi.fn(async () => ({ naturalWidth: 1800, naturalHeight: 1200 })),
    blankCanvas: () => [{}, { fillRect() {}, drawImage() {} }],
    canvasFile: vi.fn(async (_canvas, name: string) => new File([], name)),
}));

describe('gallery image preparation', () => {
    beforeEach(() => vi.clearAllMocks());

    it('encodes only the pair while browsing visits and reuses it for stories', async () => {
        const images = await composeFramedImages('a', 'b', 'visit', 'pair', new AbortController().signal);
        expect(canvasFile).toHaveBeenCalledOnce();
        expect(images.photo.name).toBe('visit-pair.jpg');
        expect(images.story).toBe(images.photo);
    });

    it('only loads the selected photo for a single view', async () => {
        const signal = new AbortController().signal;
        const images = await composeFramedImages('a', 'b', 'visit', 'after', signal);
        expect(loadImage).not.toHaveBeenCalledWith('a', signal);
        expect(images.photo.name).toBe('visit-after.jpg');
        expect(images.story.name).toBe('visit-story-after.jpg');
    });

    it('skips canvas work if the guest left during image decoding', async () => {
        const controller = new AbortController();
        const pending = composeFramedImages('a', 'b', 'visit', 'pair', controller.signal);
        controller.abort();
        await expect(pending).rejects.toMatchObject({ name: 'AbortError' });
        expect(canvasFile).not.toHaveBeenCalled();
    });
});

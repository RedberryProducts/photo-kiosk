import pairFrame from './assets/pair.svg?url';
import singleFrame from './assets/single.svg?url';
import storyFrame from './assets/story.svg?url';
import { blankCanvas, canvasFile, loadImage } from './files';
import type { GalleryPhoto, View } from './types';

const FRAME_WIDTH = 1080;
const SLOT = { x: 60, width: 960, height: 640 };

type Layout = {
    frame: string;
    height: number;
    slots: number[];
};

const PAIR: Layout = { frame: pairFrame, height: 1920, slots: [371, 1054] };
const SINGLE: Layout = { frame: singleFrame, height: 1350, slots: [435] };
const STORY: Layout = { frame: storyFrame, height: 1920, slots: [720] };

export type FramedImages = {
    photo: Record<View, File>;
    story: Record<View, File>;
};

export async function composeFramedImages(photos: GalleryPhoto[], baseName: string): Promise<FramedImages> {
    const shots = await Promise.all(photos.slice(0, 2).map((photo) => loadImage(photo.url)));

    if (shots.length === 0) {
        throw new Error('No photos to frame');
    }

    const [before, after = before] = shots;
    const hasPair = shots.length > 1;
    const name = (suffix: string) => `${baseName}-${suffix}.jpg`;

    const [pair, framedBefore, framedAfter, storyBefore, storyAfter] = await Promise.all([
        hasPair ? compose(PAIR, [before, after], name('pair')) : null,
        compose(SINGLE, [before], name('before')),
        hasPair ? compose(SINGLE, [after], name('after')) : null,
        compose(STORY, [before], name('story-before')),
        hasPair ? compose(STORY, [after], name('story-after')) : null,
    ]);

    return {
        photo: { pair: pair ?? framedBefore, before: framedBefore, after: framedAfter ?? framedBefore },
        story: { pair: pair ?? storyBefore, before: storyBefore, after: storyAfter ?? storyBefore },
    };
}

async function compose(layout: Layout, shots: HTMLImageElement[], name: string): Promise<File> {
    const frame = await loadImage(layout.frame);
    const [canvas, context] = blankCanvas(FRAME_WIDTH, layout.height);
    context.fillStyle = '#000';
    context.fillRect(0, 0, FRAME_WIDTH, layout.height);
    context.imageSmoothingQuality = 'high';
    shots.forEach((shot, index) => drawInSlot(context, shot, layout.slots[index]));
    context.drawImage(frame, 0, 0, FRAME_WIDTH, layout.height);

    return canvasFile(canvas, name);
}

function drawInSlot(context: CanvasRenderingContext2D, shot: HTMLImageElement, top: number) {
    const scale = Math.min(SLOT.width / shot.naturalWidth, SLOT.height / shot.naturalHeight);
    const width = shot.naturalWidth * scale;
    const height = shot.naturalHeight * scale;
    context.drawImage(shot, SLOT.x + (SLOT.width - width) / 2, top + (SLOT.height - height) / 2, width, height);
}

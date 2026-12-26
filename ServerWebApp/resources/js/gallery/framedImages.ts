import pairFrame from './assets/pair.svg?url';
import singleFrame from './assets/single.svg?url';
import storyFrame from './assets/story.svg?url';
import { blankCanvas, canvasFile, loadImage } from './files';
import type { View } from './types';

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

export type FramedImages = { photo: File; story: File };

export async function composeFramedImages(
    before: string | undefined,
    after: string | undefined,
    baseName: string,
    view: View,
    signal: AbortSignal,
): Promise<FramedImages> {
    if (!before) throw new Error('No photos to frame');
    if (view === 'pair' && after) {
        const shots = await Promise.all([loadImage(before, signal), loadImage(after, signal)]);
        const photo = await compose(PAIR, shots, baseName + '-pair.jpg', signal);
        return { photo, story: photo };
    }

    const side = view === 'after' && after ? 'after' : 'before';
    const shot = await loadImage(view === 'after' && after ? after : before, signal);
    const [photo, story] = await Promise.all([
        compose(SINGLE, [shot], baseName + '-' + side + '.jpg', signal),
        compose(STORY, [shot], baseName + '-story-' + side + '.jpg', signal),
    ]);
    return { photo, story };
}

async function compose(layout: Layout, shots: HTMLImageElement[], name: string, signal: AbortSignal): Promise<File> {
    const frame = await loadImage(layout.frame, signal);
    signal.throwIfAborted();
    const [canvas, context] = blankCanvas(FRAME_WIDTH, layout.height);
    context.fillStyle = '#000';
    context.fillRect(0, 0, FRAME_WIDTH, layout.height);
    context.imageSmoothingQuality = 'high';
    shots.forEach((shot, index) => drawInSlot(context, shot, layout.slots[index]));
    context.drawImage(frame, 0, 0, FRAME_WIDTH, layout.height);

    try {
        return await canvasFile(canvas, name);
    } finally {
        canvas.width = 0;
    }
}

function drawInSlot(context: CanvasRenderingContext2D, shot: HTMLImageElement, top: number) {
    const scale = Math.min(SLOT.width / shot.naturalWidth, SLOT.height / shot.naturalHeight);
    const width = shot.naturalWidth * scale;
    const height = shot.naturalHeight * scale;
    context.drawImage(shot, SLOT.x + (SLOT.width - width) / 2, top + (SLOT.height - height) / 2, width, height);
}

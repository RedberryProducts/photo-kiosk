import { STAGE } from './content';

export function fitCanvasToBox(
    canvas: HTMLCanvasElement,
    ctx: CanvasRenderingContext2D,
    width: number,
    height: number,
) {
    const scale = Math.min(width / STAGE.width, height / STAGE.height);
    const pixelRatio = devicePixelRatio || 1;
    canvas.style.width = `${STAGE.width * scale}px`;
    canvas.style.height = `${STAGE.height * scale}px`;
    canvas.width = Math.round(STAGE.width * scale * pixelRatio);
    canvas.height = Math.round(STAGE.height * scale * pixelRatio);
    ctx.setTransform(scale * pixelRatio, 0, 0, scale * pixelRatio, 0, 0);
}

export function toStagePoint(rect: DOMRect, clientX: number, clientY: number): [number, number] {
    return [((clientX - rect.left) / rect.width) * STAGE.width, ((clientY - rect.top) / rect.height) * STAGE.height];
}

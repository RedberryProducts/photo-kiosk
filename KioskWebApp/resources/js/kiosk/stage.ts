import { STAGE } from './content';

export interface View {
    x: number;
    y: number;
    width: number;
    height: number;
}

export const view: View = { x: 0, y: 0, width: STAGE.width, height: STAGE.height };

export function viewRect(): [number, number, number, number] {
    return [view.x, view.y, view.width, view.height];
}

export function fitCanvasToBox(
    canvas: HTMLCanvasElement,
    ctx: CanvasRenderingContext2D,
    width: number,
    height: number,
) {
    const scale = Math.min(width / STAGE.width, height / STAGE.height);
    const pixelRatio = devicePixelRatio || 1;
    view.width = width / scale;
    view.height = height / scale;
    view.x = (STAGE.width - view.width) / 2;
    view.y = (STAGE.height - view.height) / 2;
    canvas.style.width = `${width}px`;
    canvas.style.height = `${height}px`;
    canvas.width = Math.round(width * pixelRatio);
    canvas.height = Math.round(height * pixelRatio);
    const ratio = scale * pixelRatio;
    ctx.setTransform(ratio, 0, 0, ratio, -view.x * ratio, -view.y * ratio);
}

export function toStagePoint(rect: DOMRect, clientX: number, clientY: number): [number, number] {
    return [
        view.x + ((clientX - rect.left) / rect.width) * view.width,
        view.y + ((clientY - rect.top) / rect.height) * view.height,
    ];
}

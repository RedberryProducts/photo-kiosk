import ballImage from './assets/ball.png?url';
import logoImage from './assets/logo.svg?url';
import { GALLERY_COPY } from './copy';
import { blankCanvas, canvasFile, loadImage } from './files';
import { reportDate, reportTime } from './reportDate';
import type { DamageDetails, GalleryReport } from './types';

const WIDTH = 1080;
const HEIGHT = 1920;
const LEFT = 125;
const RIGHT = 955;
const TEXT_WIDTH = 825;
const BODY_TOP = 540;
const BODY_HEIGHT = 1000;
const LINE_HEIGHT_RATIO = 1.22;
const SECTION_GAP = 79;
const LARGEST_FONT = 36;
const SMALLEST_FONT = 16;
const RECEIPT_QUALITY = 0.96;
const INK = '#141411';
const YELLOW = '#f8e655';
const PAPER = '#f7f5ec';
const MONO = 'ui-monospace, Menlo, monospace';
const SANS = '"WB Sora", sans-serif';

type Receipt = {
    report: GalleryReport;
    roast: string[];
    damage: DamageDetails;
};

export function receiptSections({ roast, damage }: Receipt): [string, string[]][] {
    const copy = GALLERY_COPY.report;

    return [
        [copy.assessment, roast],
        [copy.breakdown, [damage.item_a, damage.item_b]],
        [copy.condition, [damage.condition]],
        [copy.repair, [damage.repair]],
        [copy.warranty, [damage.warranty]],
        [copy.goodPart, [damage.bright_side]],
    ];
}

export function reportTitle(report: GalleryReport): string {
    return report.number ? `${GALLERY_COPY.damageReport} #${report.number}` : GALLERY_COPY.damageReport;
}

export function shortDate(date: string): string {
    return date.replace(/\.(\d{2})(\d{2})$/, '.$2');
}

export async function drawDamageReceipt(receipt: Receipt, name: string): Promise<File> {
    const [ball, logo] = await Promise.all([
        loadImage(ballImage),
        loadImage(logoImage),
        document.fonts.load(`800 32px ${SANS}`),
        document.fonts.load('400 72px Soulcraft'),
    ]);
    const [canvas, context] = blankCanvas(WIDTH, HEIGHT);
    const pen = writer(context);

    context.fillStyle = '#080807';
    context.fillRect(0, 0, WIDTH, HEIGHT);
    drawPaper(context, ball);

    pen(GALLERY_COPY.report.brandTop, LEFT, 268, '400 72px Soulcraft');
    pen(GALLERY_COPY.report.brandBottom, LEFT, 337, '400 72px Soulcraft');
    context.fillStyle = INK;
    context.fillRect(LEFT, 380, RIGHT - LEFT, 78);
    pen(reportTitle(receipt.report).toUpperCase(), WIDTH / 2, 434, `800 42px ${SANS}`, YELLOW, 'center');
    const date = shortDate(reportDate(receipt.report.captured_at) ?? '');
    pen(`${receipt.report.venue.toUpperCase()} / ${date}`, LEFT, 512, `bold 32px ${MONO}`);
    pen(reportTime(receipt.report.captured_at) ?? '', RIGHT, 512, `bold 32px ${MONO}`, INK, 'right');

    drawSections(context, receiptSections(receipt));

    divider(context, 1540);
    context.save();
    context.filter = 'brightness(0)';
    context.drawImage(logo, 423, 1570, 234, 39);
    context.restore();
    GALLERY_COPY.report.toast.forEach((line, index) =>
        pen(line, WIDTH / 2, 1663 + index * 45, `700 32px ${SANS}`, INK, 'center'),
    );

    return canvasFile(canvas, name, RECEIPT_QUALITY);
}

function drawPaper(context: CanvasRenderingContext2D, ball: HTMLImageElement) {
    const tooth = 23;
    context.save();
    context.beginPath();
    context.moveTo(80, 141);
    for (let x = 80; x < 1000; x += tooth) {
        context.lineTo(x + tooth / 2, 128);
        context.lineTo(x + tooth, 141);
    }
    context.lineTo(1000, 1780);
    for (let x = 1000; x > 80; x -= tooth) {
        context.lineTo(x - tooth / 2, 1793);
        context.lineTo(x - tooth, 1780);
    }
    context.closePath();
    context.clip();
    context.fillStyle = PAPER;
    context.fillRect(0, 120, WIDTH, 1690);
    context.filter = 'grayscale(1)';
    const ballHeight = (225 * ball.naturalHeight) / ball.naturalWidth;
    context.drawImage(ball, 705, 358 - ballHeight, 225, ballHeight);
    context.restore();
}

function drawSections(context: CanvasRenderingContext2D, sections: [string, string[]][]) {
    const pen = writer(context);
    const { size, rows } = fitSections(context, sections);
    const lineHeight = size * LINE_HEIGHT_RATIO;
    const total = rows.reduce((count, [, lines]) => count + lines.length, 0);
    const spacing = (BODY_HEIGHT - total * lineHeight) / rows.length;
    let y = BODY_TOP;

    for (const [label, lines] of rows) {
        divider(context, Math.round(y));
        pen(label.toUpperCase(), LEFT, Math.round(y + spacing * 0.42), `800 29px ${SANS}`);
        let baseline = y + spacing * 0.53 + lineHeight * 0.82;
        for (const line of lines) {
            pen(line, LEFT, Math.round(baseline), `500 ${size}px ${MONO}`);
            baseline += lineHeight;
        }
        y += spacing + lines.length * lineHeight;
    }
}

function fitSections(context: CanvasRenderingContext2D, sections: [string, string[]][]) {
    for (let size = LARGEST_FONT; size > SMALLEST_FONT; size--) {
        context.font = `500 ${size}px ${MONO}`;
        const rows = sections.map(([label, parts]): [string, string[]] => [
            label,
            parts.flatMap((part) => wrap(context, part)),
        ]);
        const total = rows.reduce((count, [, lines]) => count + lines.length, 0);

        if (total * size * LINE_HEIGHT_RATIO + rows.length * SECTION_GAP <= BODY_HEIGHT) {
            return { size, rows };
        }
    }

    context.font = `500 ${SMALLEST_FONT}px ${MONO}`;

    return {
        size: SMALLEST_FONT,
        rows: sections.map(([label, parts]): [string, string[]] => [
            label,
            parts.flatMap((part) => wrap(context, part)),
        ]),
    };
}

function wrap(context: CanvasRenderingContext2D, text: string): string[] {
    const lines: string[] = [];
    let line = '';

    for (const word of text.split(' ')) {
        const next = `${line} ${word}`.trim();
        if (line && context.measureText(next).width > TEXT_WIDTH) {
            lines.push(line);
            line = word;
        } else {
            line = next;
        }
    }

    return [...lines, line];
}

function divider(context: CanvasRenderingContext2D, y: number) {
    context.save();
    context.strokeStyle = '#474741';
    context.setLineDash([10, 8]);
    context.lineWidth = 2;
    context.beginPath();
    context.moveTo(LEFT, y);
    context.lineTo(RIGHT, y);
    context.stroke();
    context.restore();
}

function writer(context: CanvasRenderingContext2D) {
    return (text: string, x: number, y: number, font: string, color = INK, align: CanvasTextAlign = 'left') => {
        context.fillStyle = color;
        context.font = font;
        context.textAlign = align;
        context.fillText(text, x, y);
    };
}

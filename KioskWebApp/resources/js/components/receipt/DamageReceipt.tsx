import QRCode from 'qrcode';
import { useMemo } from 'react';

import { RECEIPT_COPY } from '@/kiosk/content';
import type { Receipt } from '@/kiosk/devices';

// 80 mm thermal paper at 203 dpi is 576 dots wide; one CSS pixel maps to one printer dot.
export const RECEIPT_WIDTH = 576;

export interface ReceiptDetails extends Receipt {
    venue: string;
    date: Date;
}

const two = (n: number) => String(n).padStart(2, '0');
const shortDate = (d: Date) => `${two(d.getDate())}.${two(d.getMonth() + 1)}.${two(d.getFullYear() % 100)}`;
const time = (d: Date) => `${two(d.getHours())}:${two(d.getMinutes())}`;
const longDate = (d: Date) => `${two(d.getDate())}.${two(d.getMonth() + 1)}.${d.getFullYear()}`;

// Bold mono: regular Courier strokes are one dot wide and break up on thermal paper.
const MONO = { fontFamily: '"Courier New", Courier, ui-monospace, monospace', fontWeight: 700 };
const DISPLAY = { fontFamily: '"Soulcraft Tight", Soulcraft, sans-serif' };

function Rule() {
    return <hr className="my-4 border-0 border-t-2 border-dashed border-black" />;
}

function Heading({ children }: { children: React.ReactNode }) {
    return <h2 className="mb-1.5 text-[25px] leading-tight font-extrabold tracking-tight">{children}</h2>;
}

function Body({ children }: { children: React.ReactNode }) {
    return (
        <p className="text-[24px] leading-[1.2] whitespace-pre-line" style={MONO}>
            {children}
        </p>
    );
}

function Section({ title, text }: { title: string; text: string }) {
    return (
        <section className="mt-6 first:mt-0">
            <Heading>{title}</Heading>
            <Body>{text}</Body>
        </section>
    );
}

// The model's labels have no hard length limit, so a long one wraps and the leader and percentage stay on
// its last line instead of being pushed off the paper.
function LineItem({ label, value }: { label: string; value: number }) {
    return (
        <div className="flex items-end text-[23px] leading-[1.3]" style={MONO}>
            <span className="min-w-0 break-words">{label}&nbsp;</span>
            <span className="min-w-[3ch] flex-1 overflow-hidden whitespace-nowrap">{'.'.repeat(60)}</span>
            <span className="w-[4ch] shrink-0 text-right">{value}%</span>
        </div>
    );
}

function QrCode({ url, size }: { url: string; size: number }) {
    const modules = useMemo(() => QRCode.create(url, { errorCorrectionLevel: 'M' }).modules, [url]);
    const cells: React.ReactNode[] = [];
    for (let r = 0; r < modules.size; r++) {
        for (let c = 0; c < modules.size; c++) {
            if (modules.get(r, c)) cells.push(<rect key={`${r}-${c}`} x={c} y={r} width={1.02} height={1.02} />);
        }
    }

    return (
        <svg
            viewBox={`0 0 ${modules.size} ${modules.size}`}
            width={size}
            height={size}
            shapeRendering="crispEdges"
            className="mx-auto"
        >
            {cells}
        </svg>
    );
}

export function DamageReceipt({ details }: { details: ReceiptDetails }) {
    const { packet, scores, url, venue, number, date } = details;
    const broken = Math.min(100, scores[0] + scores[1]);

    return (
        <article className="bg-white px-7 pt-0 pb-10 text-black" style={{ width: RECEIPT_WIDTH }}>
            <header className="relative h-[200px] overflow-hidden">
                <h1 className="pt-7 text-[86px] leading-[0.86] tracking-tight" style={DISPLAY}>
                    {RECEIPT_COPY.title[0]}
                    <br />
                    {RECEIPT_COPY.title[1]}
                </h1>
                <img
                    src="/wb/art/ball.png"
                    alt=""
                    className="absolute -top-[78px] -right-2 w-[164px] max-w-none"
                    draggable={false}
                />
            </header>
            <div className="relative bg-black py-2 text-center text-[33px] leading-none text-white" style={DISPLAY}>
                <span style={{ fontFamily: 'Soulcraft, sans-serif' }}>
                    {RECEIPT_COPY.band}
                    {number !== null && ` #${String(number).padStart(4, '0')}`}
                </span>
            </div>

            <div className="mt-4 flex text-[22px]" style={MONO}>
                <span>
                    {venue.toUpperCase()} / {shortDate(date)}
                </span>
                <span className="ml-auto">{time(date)}</span>
            </div>
            <Rule />

            <Heading>{RECEIPT_COPY.assessment}</Heading>
            <Body>{[packet.setup, packet.beat, packet.punchline].join('\n')}</Body>
            <Rule />

            <Heading>{RECEIPT_COPY.breakdown}</Heading>
            <LineItem label={packet.item_a} value={scores[0]} />
            <LineItem label={packet.item_b} value={scores[1]} />
            <p className="mt-1 text-[66px] leading-[0.95]" style={DISPLAY}>
                {broken}% {RECEIPT_COPY.broken}
            </p>
            <div className="mt-4 h-[22px] border-2 border-black">
                <div className="h-full bg-black" style={{ width: `${broken}%` }} />
            </div>
            <p className="mt-4 text-[22px]" style={MONO}>
                {100 - broken}% {RECEIPT_COPY.intact}
            </p>
            <Rule />

            <Section title={RECEIPT_COPY.condition} text={packet.condition} />
            <Section title={RECEIPT_COPY.repair} text={packet.repair} />
            <Section title={RECEIPT_COPY.warranty} text={packet.warranty} />
            <Section title={RECEIPT_COPY.brightSide} text={packet.bright_side} />
            <Rule />

            <p className="text-center text-[27px] font-extrabold tracking-tight">{RECEIPT_COPY.scan}</p>
            <div className="my-5">
                <QrCode url={url} size={220} />
            </div>
            <p className="text-center text-[22px]" style={MONO}>
                {RECEIPT_COPY.both}
            </p>
            <Rule />

            <p className="text-center text-[22px]" style={MONO}>
                {RECEIPT_COPY.brand}&nbsp;&nbsp;&nbsp;/&nbsp;&nbsp;&nbsp;{longDate(date)}
            </p>
            <p className="mt-4 text-center text-[25px] leading-snug font-bold tracking-tight">
                {RECEIPT_COPY.signoff[0]}
                <br />
                {RECEIPT_COPY.signoff[1]}
            </p>
        </article>
    );
}

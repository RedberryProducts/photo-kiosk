import type { Assets, Sound } from './assets';
import type { Camera, Moment, Photo } from './camera';
import { capture, drawCover } from './camera';
import type { RoastPacket } from './content';
import { abortWithin } from './signals';
import { BUDGET, COPY, LAYOUT, STAGE, TIMING } from './content';
import type { Devices, Leader, Leaderboard, Simulation } from './devices';
import type { Head } from './heads';
import { pickRandom } from './heads';
import { AVOID_LIMIT, fallbackFor, seedFor } from './roast';
import type { FlowEvent, FlowState, Screen } from './flow';
import { flow, initialFlow, sessionOf } from './flow';
import type { Painter } from './draw';
import {
    art,
    ball,
    button,
    clamp,
    headline,
    line,
    logo,
    mix,
    prepareRoast,
    qr,
    smooth,
    strip,
    stripSize,
    tape,
    YELLOW,
} from './draw';

export type { Screen } from './flow';

interface Session {
    id: number;
    band: number | null;
    start: number;
    pausedAt: number | null;
    pausedTotal: number;
    prev: number;
    aim: Head | null;
    side: 1 | -1;
    turn: number;
    packet: RoastPacket;
    written: RoastPacket | null;
    roast: AbortController;
    paint: Painter | null;
    photos: { a?: Photo; b?: Photo };
    failed: 'a' | 'b' | null;
    released: boolean;
    abort: AbortController;
    url?: string;
    board?: Board;
    /** Whether the booth is still waiting for the server to recognize the turn's photos. */
    boardPending: boolean;
    /** Counts reads of the whole board, so an answer slower than a later read's doesn't replace it. */
    boardReads: number;
    /** When the pickup started offering the leaderboard. */
    offeredAt?: number;
    code: string;
}

interface Board {
    /** The turn's photo session, which the server places this round's guests by. */
    session: string;
    top: Leader[];
    inPhotos: Leader[];
    total: number;
    faces: Map<string, HTMLImageElement>;
    /** The page of the whole leaderboard on screen, or null for the top guests and this round. */
    page: number | null;
    /** The page last asked for, which a slower answer for an earlier request must not replace. */
    wanted: number | null;
    /** Counts requests for pages, so an answer to a superseded one is dropped. */
    nav: number;
    pages: Map<number, Leader[]>;
}

const BOARD_ROWS = 5;
const ROUND_ROWS = 4;
const PAGE_ROWS = 10;

/** The guests' IDs in a stable order, to tell whether two answers name the same guests. */
const guestIds = (leaders: Leader[]) =>
    leaders
        .map((leader) => leader.guest_id)
        .sort((a, b) => a - b)
        .join();

const sleep = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

async function loadFaces(faces: Map<string, HTMLImageElement>, leaders: Leader[]) {
    await Promise.all(
        leaders.map(async ({ thumbnail }) => {
            if (faces.has(thumbnail)) return;
            const img = new Image();
            img.src = thumbnail;
            faces.set(thumbnail, img);
            // A thumbnail that won't decode draws as an empty circle rather than sinking the whole board...
            await img.decode().catch(() => undefined);
        }),
    );
}

async function loadBoard(
    session: string,
    { guests, total, inPhotos }: Leaderboard,
    faces = new Map<string, HTMLImageElement>(),
): Promise<Board> {
    const top = guests.slice(0, BOARD_ROWS);
    await loadFaces(faces, [...top, ...inPhotos]);
    return { session, top, inPhotos, total, faces, page: null, wanted: null, nav: 0, pages: new Map() };
}

type Box = readonly [number, number, number, number];

const within = (x: number, y: number, [bx, by, bw, bh]: Box) => Math.abs(x - bx) < bw / 2 && Math.abs(y - by) < bh / 2;

const CUES = [
    [TIMING.turn, 'turn'],
    [TIMING.eeny, 'eeny'],
    [TIMING.meeny, 'meeny'],
    [TIMING.miney, 'miney'],
] as const;

const SOUNDS: [number, Sound][] = [
    [3, 'chain'],
    [4.06, 'chain'],
    [5.11, 'chain'],
    [TIMING.apex, 'chain'],
    [TIMING.hit, 'impact'],
    [13, 'tick'],
    [14, 'tick'],
    [15, 'tick'],
    [TIMING.portrait, 'shutter'],
];

const THEME_KEY = 'wb.theme';

function readStoredNumber(key: string) {
    try {
        return Number(localStorage.getItem(key)) || null;
    } catch {
        return null;
    }
}

function storeNumber(key: string, value: number) {
    try {
        localStorage.setItem(key, String(value));
    } catch {
        return;
    }
}

const HOLD: Partial<Record<Screen, number>> = {
    pickup: BUDGET.pickupMs,
    qr: BUDGET.qrMs,
    board: BUDGET.boardMs,
    queued: BUDGET.referenceMs,
    cleared: BUDGET.messageMs,
    fail: BUDGET.messageMs,
    retry: BUDGET.retryMs,
};

export interface KioskOptions {
    reduced: boolean;
    sim: Simulation;
    developer: boolean;
}

export class Kiosk {
    private state: FlowState = initialFlow;
    private since = performance.now();
    private session: Session | null = null;
    private sessions = 0;
    private theme = 0;
    private recent: string[] = [];
    onChange?: (screen: Screen) => void;

    constructor(
        private ctx: CanvasRenderingContext2D,
        private assets: Assets,
        public camera: Camera,
        private devices: Devices,
        public options: KioskOptions,
    ) {}

    get screen(): Screen {
        return this.state.screen;
    }

    private dispatch(event: FlowEvent) {
        const prev = this.state;
        const next = flow(prev, event);
        if (next === prev) return false;
        this.state = next;
        this.since = performance.now();
        const s = this.session;
        if (s && sessionOf(next) !== s.id) this.purge();
        if (s && prev.screen === 'retry' && next.screen === 'run' && s.failed) {
            this.resume(s);
            void this.shoot(s, s.failed);
        }
        this.onChange?.(next.screen);
        return true;
    }

    trigger(band: number | null) {
        if (this.screen !== 'idle') return;
        const now = performance.now();
        const id = ++this.sessions;
        const turn = this.nextTurn();
        this.session = {
            id,
            band,
            start: now,
            pausedAt: null,
            pausedTotal: 0,
            prev: -1,
            aim: null,
            side: Math.random() < 0.5 ? -1 : 1,
            turn,
            packet: fallbackFor(turn),
            written: null,
            roast: new AbortController(),
            paint: null,
            photos: {},
            failed: null,
            released: false,
            abort: new AbortController(),
            boardPending: false,
            boardReads: 0,
            code:
                'WB-' +
                Array.from({ length: 4 }, () => 'ACDEFGHJKMNPQRTUVWXY2346789'[Math.floor(Math.random() * 27)]).join(''),
        };
        void this.writeRoast(this.session);
        this.dispatch({ type: 'start', session: id });
    }

    /** Whether the pickup shows the button that opens the leaderboard. */
    get offersBoard() {
        return this.screen === 'pickup' && !!this.session?.board;
    }

    tap(x: number, y: number) {
        if (this.screen === 'idle') return this.trigger(null);
        if (this.offersBoard && this.session) {
            if (within(x, y, LAYOUT.boardButton)) this.dispatch({ type: 'showBoard', session: this.session.id });
            return;
        }
        const board = this.screen === 'board' ? this.session?.board : undefined;
        if (board) {
            if (board.page === null && this.pageCount(board) && within(x, y, LAYOUT.seeAll)) return this.flip(1);
            if (board.page !== null && within(x, y, LAYOUT.prev)) return this.flip(-1);
            if (board.page !== null && within(x, y, LAYOUT.next)) return this.flip(1);
        }
        const [bx, by] = LAYOUT.button;
        const onButton = Math.abs(x - bx) < 100 && Math.abs(y - by) < 50;
        if (!onButton) return;
        if (this.canDiscard()) this.discard();
        else this.dispatch({ type: 'done' });
    }

    /** Turns the leaderboard's pages; back from the first page is the top guests again. */
    flip(step: 1 | -1) {
        const s = this.session;
        const board = this.screen === 'board' ? s?.board : undefined;
        if (!s || !board) return;
        const page = (board.page ?? -1) + step;
        if (page >= this.pageCount(board) || page < -1) return;
        void this.openPage(s, board, page < 0 ? null : page);
    }

    private pageCount(board: Board) {
        return board.total > BOARD_ROWS ? Math.ceil(board.total / PAGE_ROWS) : 0;
    }

    private async openPage(s: Session, board: Board, page: number | null) {
        // Browsing keeps the leaderboard on screen...
        this.since = performance.now();
        const nav = ++board.nav;
        board.wanted = page;
        if (page === null || board.pages.has(page)) {
            board.page = page;
            return;
        }
        await this.loadPage(s, board, page, nav);
    }

    /** Reads a page; `browsing` says a guest asked for it, which keeps the leaderboard on screen. */
    private async loadPage(s: Session, board: Board, page: number, nav: number, browsing = true): Promise<void> {
        const next = await this.devices
            .leaderboard(board.session, { offset: page * PAGE_ROWS, limit: PAGE_ROWS }, s.abort.signal)
            .catch(() => null);
        const current = () => this.session === s && board.nav === nav;
        if (!next || !current()) return;
        if (guestIds(next.inPhotos) !== guestIds(board.inPhotos)) {
            // A merge after the recognition ended gave this round's guests new IDs, so every row read before it is
            // stale: the whole board is read again, and the page asked for with it...
            await this.refreshBoard(s, board.session);
            return;
        }
        if (!next.guests.length) {
            // The page is gone, as guests who proved to be one person were merged: the last page left shows instead...
            board.total = next.total;
            const last = this.pageCount(board) - 1;
            board.wanted = last >= 0 && last < page ? last : null;
            if (board.wanted !== null) return this.loadPage(s, board, board.wanted, nav, browsing);
            board.page = null;
            return;
        }
        await loadFaces(board.faces, next.guests).catch(() => undefined);
        if (!current()) return;
        board.pages.set(page, next.guests);
        board.total = next.total;
        board.page = page;
        if (browsing) this.since = performance.now();
    }

    private async refreshBoard(s: Session, session: string) {
        const read = ++s.boardReads;
        const board = await this.devices
            .leaderboard(session, { offset: 0, limit: BOARD_ROWS }, s.abort.signal)
            .catch(() => null);
        if (board?.guests.length && this.session === s) await this.updateBoard(s, session, board, read);
    }

    setService(on: boolean) {
        this.dispatch({ type: 'service', on });
    }

    elapsed() {
        return this.session ? this.clock(this.session) : null;
    }

    canDiscard() {
        const s = this.session;
        if (!s || (this.screen !== 'run' && this.screen !== 'prep')) return false;
        return this.clock(s) < TIMING.release;
    }

    discard() {
        if (this.canDiscard()) this.dispatch({ type: 'discard' });
    }

    private clock(s: Session, now = performance.now()) {
        return ((s.pausedAt ?? now) - s.start - s.pausedTotal) / 1000;
    }

    private pause(s: Session) {
        s.pausedAt ??= performance.now();
    }

    private resume(s: Session) {
        if (s.pausedAt === null) return;
        s.pausedTotal += performance.now() - s.pausedAt;
        s.pausedAt = null;
    }

    reset() {
        this.dispatch({ type: 'reset' });
    }

    private purge() {
        this.session?.abort.abort('cleared');
        this.session?.roast.abort('cleared');
        this.session?.photos.a?.bitmap.close();
        this.session?.photos.b?.bitmap.close();
        this.session = null;
    }

    private nextTurn() {
        const turn = readStoredNumber(THEME_KEY) ?? this.theme;
        this.theme = turn + 1;
        storeNumber(THEME_KEY, this.theme);
        return turn;
    }

    private async writeRoast(s: Session) {
        const seed = seedFor(s.turn, this.recent);
        const packet = await this.devices.roast(seed, s.roast.signal).catch(() => null);
        if (!packet || this.session !== s || s.roast.signal.aborted) return;
        s.written = packet;
    }

    private advance(s: Session, t: number) {
        const crossed = (v: number) => s.prev < v && v <= t;
        if (!this.options.reduced && t >= TIMING.lines[0] && t < TIMING.lines[2] + TIMING.lineDuration) {
            for (const v of TIMING.lines) {
                if (t >= v && t < v + TIMING.lineDuration && Math.floor((s.prev - v) * 15) < Math.floor((t - v) * 15)) {
                    this.assets.play('type');
                }
            }
        }
        for (const [v, sound] of SOUNDS) if (crossed(v)) this.assets.play(sound);

        if (crossed(TIMING.lockPacket)) this.lockPacket(s);
        if (crossed(TIMING.apex)) this.pickTarget(s);
        if (crossed(TIMING.candid)) void this.shoot(s, 'a');
        if (crossed(TIMING.portrait)) void this.shoot(s, 'b');
        if (t >= TIMING.release && !s.released && s.photos.a && s.photos.b) void this.release(s);
        s.prev = t;
    }

    private lockPacket(s: Session) {
        s.roast.abort('locked');
        const packet = s.written ?? fallbackFor(s.turn);
        s.packet = packet;
        s.paint = prepareRoast(this.ctx, packet);
        this.recent = [...this.recent, packet.setup].slice(-AVOID_LIMIT);
    }

    private pickTarget(s: Session) {
        s.aim = pickRandom(this.camera.crowns());
    }

    private async shoot(s: Session, slot: 'a' | 'b') {
        const moment: Moment = slot === 'a' ? 'reaction' : 'pose';
        try {
            if (this.options.sim.failNextCapture) {
                this.options.sim.failNextCapture = false;
                throw new Error('Simulated capture failure');
            }
            const photo = await capture(this.camera, moment);
            if (this.session !== s) return photo.bitmap.close();
            s.photos[slot] = photo;
            if (slot === 'b') this.dispatch({ type: 'portraitTaken', session: s.id });
        } catch {
            if (this.session !== s) return;
            this.pause(s);
            s.failed = slot;
            this.dispatch({ type: 'captureFailed', session: s.id });
        }
    }

    private async release(s: Session) {
        const { a, b } = s.photos;
        if (!a || !b) return;
        s.released = true;
        const timeout = new Promise<null>((resolve) => setTimeout(() => resolve(null), BUDGET.galleryMs));
        const delivered = await Promise.race([
            this.devices.deliver({ a: a.blob, b: b.blob, packet: s.packet }, s.abort.signal).catch(() => null),
            timeout,
        ]);
        if (!delivered) {
            this.dispatch({ type: 'galleryFailed', session: s.id });
            return;
        }
        const { url, session } = delivered;
        s.url = url;
        if (session) void this.followBoard(s, session);
        const scoreA = 5 + Math.floor(Math.random() * 11);
        const scoreB = 10 + Math.floor(Math.random() * 36);
        const job = this.devices.print({ packet: s.packet, scores: [scoreA, scoreB], url });
        const ack = new Promise<boolean>((resolve) => setTimeout(() => resolve(false), BUDGET.printerAckMs));
        const accepted = await Promise.race([job.accepted.then(() => true), ack]);
        if (!accepted) {
            this.dispatch({ type: 'printerOffline', session: s.id });
            return;
        }
        if (!this.dispatch({ type: 'printAccepted', session: s.id })) return;
        await job.delivered;
        this.dispatch({ type: 'printDelivered', session: s.id });
    }

    /**
     * Keeps the turn's leaderboard up to date while the server recognizes the posed photo, which takes a few seconds:
     * the top guests show at once and this round's guests join them when they're known.
     */
    private async followBoard(s: Session, session: string) {
        s.boardPending = true;
        try {
            const until = performance.now() + BUDGET.boardWaitMs;
            while (this.session === s && performance.now() < until) {
                // A request that hangs ends with the wait, so the pickup is never held past it...
                const request = abortWithin(s.abort.signal, until - performance.now());
                const read = ++s.boardReads;
                const board = await this.devices
                    .leaderboard(session, { offset: 0, limit: BOARD_ROWS }, request.signal)
                    .catch(() => null)
                    .finally(request.done);
                if (this.session !== s) return;
                if (board?.guests.length) await this.updateBoard(s, session, board, read);
                // A read that failed says nothing about the recognition, so only a board with nothing waiting ends it.
                if (board && !board.waiting) return;
                await sleep(1000);
            }
        } finally {
            s.boardPending = false;
        }
    }

    private async updateBoard(s: Session, session: string, board: Leaderboard, read: number) {
        const next = await loadBoard(session, board, s.board?.faces).catch(() => undefined);
        if (!next || this.session !== s || read !== s.boardReads) return;
        if (!s.board) {
            s.board = next;
            s.offeredAt = performance.now();
            return;
        }
        // Places may have moved, so pages read before this update are stale; the one on screen is read again, and
        // stays until then, so a failed read never leaves it blank...
        Object.assign(s.board, { top: next.top, inPhotos: next.inPhotos, total: next.total });
        const shown = s.board.page === null ? undefined : s.board.pages.get(s.board.page);
        s.board.pages.clear();
        if (shown && s.board.page !== null) s.board.pages.set(s.board.page, shown);
        const nav = ++s.board.nav;
        if (s.board.wanted !== null) void this.loadPage(s, s.board, s.board.wanted, nav, false);
    }

    /** When the pickup's offer of the leaderboard started counting down. */
    private offerStart() {
        return Math.max(this.since, this.session?.offeredAt ?? 0);
    }

    frame(now: number) {
        const s = this.session;
        if (s && (this.screen === 'run' || this.screen === 'prep')) this.advance(s, this.clock(s, now));
        this.camera.track(this.screen === 'idle' || (this.screen === 'run' && !!s && this.clock(s, now) < TIMING.apex));
        // The pickup waits while the turn's guests are being recognized, then offers the leaderboard in full...
        const waiting = this.screen === 'pickup' && !!s?.boardPending && !this.offersBoard;
        const hold = this.offersBoard ? BUDGET.boardOfferMs : waiting ? undefined : HOLD[this.screen];
        const from = this.offersBoard ? this.offerStart() : this.since;
        if (hold !== undefined && now - from > hold) this.dispatch({ type: 'timeout' });
        this.render(now);
    }

    private img(name: string) {
        return this.assets.image(name);
    }

    private render(now: number) {
        const { ctx } = this;
        ctx.save();
        ctx.fillStyle = '#000';
        ctx.fillRect(0, 0, STAGE.width, STAGE.height);
        const s = this.session;

        switch (this.screen) {
            case 'idle':
                if (this.devices.sensorAvailable) this.drawIdle(now);
                else this.drawRest(now, 'tap', true);
                break;
            case 'run':
            case 'prep':
                if (s) this.drawRun(s, this.clock(s, now));
                break;
            case 'print':
                if (s) this.drawPair(s, 'print');
                break;
            case 'pickup':
                this.drawPickup(now);
                break;
            case 'board':
                logo(ctx, this.img('logo'));
                tape(ctx, COPY.board, 600, 130, 62, -3);
                line(ctx, COPY.boardLine, 600, 215, 1.2);
                if (s?.board) this.drawBoard(s.board);
                this.drawDone();
                break;
            case 'qr':
                logo(ctx, this.img('logo'));
                tape(ctx, COPY.scan, 600, 170, 55, -3);
                if (s?.url) qr(ctx, s.url);
                line(ctx, COPY.both, 600, 663, 1.53);
                this.drawDone();
                break;
            case 'queued':
                this.drawRest(now, 'queued');
                if (s) this.drawCode(s.code);
                break;
            case 'fail':
                this.drawRest(now, 'fail');
                break;
            case 'service':
                this.drawRest(now, 'service');
                break;
            case 'cleared':
                this.drawRest(now, 'gone');
                break;
            case 'retry':
                this.drawCamera('pose');
                tape(ctx, COPY.retry, 600, 648, 58, -3);
                break;
        }
        if (this.options.developer) this.drawHeads();
        ctx.restore();
    }

    private drawHeads() {
        const { ctx } = this;
        ctx.save();
        ctx.lineWidth = 3;
        ctx.strokeStyle = YELLOW;
        for (const [x, y] of this.camera.crowns()) {
            ctx.beginPath();
            ctx.arc(x, y, 40, 0, Math.PI * 2);
            ctx.stroke();
        }
        ctx.restore();
    }

    private drawCamera(moment: Moment, dx = 0, alpha = 1) {
        const source = this.camera.source(moment);
        if (!source) return;
        this.ctx.save();
        this.ctx.globalAlpha = alpha;
        this.ctx.translate(dx, 0);
        drawCover(this.ctx, source, this.camera.live);
        this.ctx.restore();
    }

    private drawButton(text: string, width: number) {
        const [x, y] = LAYOUT.button;
        button(this.ctx, text, x, y, width);
    }

    private drawBoard(board: Board) {
        const { ctx } = this;
        const mine = new Set(board.inPhotos.map((leader) => leader.guest_id));
        ctx.save();
        ctx.textBaseline = 'middle';
        if (board.page === null) {
            // With nobody recognized in this turn, the top guests stand alone in the middle...
            const left = board.inPhotos.length ? 150 : 380;
            board.top.forEach((leader, i) => this.drawLeader(leader, left, 290 + i * 84, mine, board.faces));
            if (board.inPhotos.length) this.drawRound(board.inPhotos, board.faces);
            if (this.pageCount(board)) this.drawPill(`${COPY.seeAll} ${board.total} →`, LAYOUT.seeAll);
        } else {
            const guests = board.pages.get(board.page) ?? [];
            guests.forEach((leader, i) =>
                this.drawLeader(leader, i < BOARD_ROWS ? 170 : 730, 290 + (i % BOARD_ROWS) * 84, mine, board.faces, 32),
            );
            const first = Math.min(board.page * PAGE_ROWS + 1, board.total);
            const last = Math.min(first + PAGE_ROWS - 1, board.total);
            ctx.fillStyle = '#fff';
            ctx.font = '700 26px Sora';
            ctx.textAlign = 'center';
            ctx.fillText(`${first}–${last} / ${board.total}`, 600, LAYOUT.prev[1]);
            this.drawPill(board.page === 0 ? `← ${COPY.back}` : `← ${COPY.prev}`, LAYOUT.prev);
            this.drawPill(`${COPY.next} →`, LAYOUT.next, board.page + 1 < this.pageCount(board));
        }
        ctx.restore();
    }

    private drawLeader(
        leader: Leader,
        left: number,
        y: number,
        mine: Set<number>,
        faces: Map<string, HTMLImageElement>,
        size = 36,
    ) {
        const { ctx } = this;
        const yours = mine.has(leader.guest_id);
        const color = leader.rank === 1 || yours ? YELLOW : '#fff';
        ctx.fillStyle = color;
        ctx.font = '54px Soulcraft';
        ctx.textAlign = 'right';
        ctx.fillText(String(leader.rank), left, y + 4);
        this.drawFace(faces.get(leader.thumbnail), left + 70, y, 70, color, leader.rank === 1 ? 5 : 3);
        ctx.textAlign = 'left';
        ctx.font = `700 ${size}px Sora`;
        const label = this.photosLabel(leader.photos);
        ctx.fillText(label, left + 120, y);
        if (yours) {
            const after = left + 120 + ctx.measureText(label).width + 18;
            ctx.font = '700 22px Sora';
            ctx.fillText(`← ${COPY.boardYou}`, after, y);
        }
    }

    private drawRound(inPhotos: Leader[], faces: Map<string, HTMLImageElement>) {
        const { ctx } = this;
        const x = 760;
        ctx.strokeStyle = 'rgba(255,255,255,.25)';
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.moveTo(x - 60, 260);
        ctx.lineTo(x - 60, 680);
        ctx.stroke();
        ctx.fillStyle = YELLOW;
        ctx.font = '700 24px Sora';
        ctx.textAlign = 'left';
        // A round with more guests than fit shows them a few at a time...
        const groups = Math.ceil(inPhotos.length / ROUND_ROWS);
        const group = Math.floor(performance.now() / BUDGET.roundGroupMs) % groups;
        ctx.fillText(groups > 1 ? `${COPY.thisRound}  ${group + 1}/${groups}` : COPY.thisRound, x, 280);
        // ...and the place sits above the count, so a long place never runs into it.
        inPhotos.slice(group * ROUND_ROWS, (group + 1) * ROUND_ROWS).forEach((leader, i) => {
            const y = 350 + i * 96;
            this.drawFace(faces.get(leader.thumbnail), x + 38, y, 76, YELLOW, 4);
            ctx.fillStyle = YELLOW;
            ctx.font = '44px Soulcraft';
            ctx.fillText(`#${leader.rank}`, x + 92, y - 12);
            ctx.fillStyle = '#fff';
            ctx.font = '700 22px Sora';
            ctx.fillText(this.photosLabel(leader.photos), x + 92, y + 24);
        });
    }

    private drawPill(text: string, [x, y, w, h]: Box, enabled = true) {
        const { ctx } = this;
        ctx.save();
        ctx.beginPath();
        ctx.roundRect(x - w / 2, y - h / 2, w, h, h / 2);
        if (enabled) {
            ctx.fillStyle = YELLOW;
            ctx.fill();
        } else {
            ctx.strokeStyle = 'rgba(255,255,255,.25)';
            ctx.lineWidth = 2;
            ctx.stroke();
        }
        ctx.fillStyle = enabled ? '#000' : 'rgba(255,255,255,.25)';
        ctx.font = '700 24px Sora';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText(text, x, y);
        ctx.restore();
    }

    private photosLabel(count: number) {
        return `${count} ${count === 1 ? COPY.photo : COPY.photos}`;
    }

    private drawFace(
        img: HTMLImageElement | undefined,
        cx: number,
        cy: number,
        size: number,
        ring: string,
        width: number,
    ) {
        const { ctx } = this;
        ctx.save();
        ctx.beginPath();
        ctx.arc(cx, cy, size / 2, 0, Math.PI * 2);
        ctx.save();
        ctx.clip();
        // A broken image throws when drawn...
        if (img?.complete && img.naturalWidth) ctx.drawImage(img, cx - size / 2, cy - size / 2, size, size);
        ctx.restore();
        ctx.lineWidth = width;
        ctx.strokeStyle = ring;
        ctx.stroke();
        ctx.restore();
    }

    private drawDone() {
        const { ctx } = this;
        const [x, y] = LAYOUT.button;
        ctx.save();
        ctx.fillStyle = '#000';
        ctx.fillRect(x - 70, y - 28, 140, 56);
        ctx.strokeStyle = YELLOW;
        ctx.lineWidth = 2;
        ctx.strokeRect(x - 70, y - 28, 140, 56);
        ctx.fillStyle = YELLOW;
        ctx.font = '700 24px Sora';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText(COPY.done, x, y + 1);
        ctx.restore();
    }

    private idleSwing(now: number) {
        const { pivot, radius, width } = LAYOUT.idleBall;
        const a = this.options.reduced ? 0 : 0.23 * Math.sin(now / 700);
        ball(
            this.ctx,
            this.img('ball'),
            pivot[0] + radius * Math.sin(a),
            pivot[1] + radius * Math.cos(a),
            width,
            -a * 57.3,
        );
        return a;
    }

    private drawIdle(now: number) {
        const { ctx } = this;
        logo(ctx, this.img('logo'));
        this.idleSwing(now);
        const u = (now % 13195) / 580;
        if (!this.options.reduced && u < 1)
            art(ctx, this.img('flake'), 645 + 35 * u, 270 + 136 * u * u, 17, 0, u * 310, 1 - u * u);
        headline(ctx, 'idle', COPY.idle, 602, 454, 1049, 244);
        line(ctx, COPY.sub, 600, 608, 1.268);
        tape(ctx, COPY.blow, 600, 687, 53, -4);
        art(ctx, this.img('arrow'), 600, 758, 43);
    }

    private drawRest(now: number, label: 'tap' | 'queued' | 'fail' | 'service' | 'gone', sway = false) {
        const { ctx } = this;
        logo(ctx, this.img('logo'));
        if (sway) this.idleSwing(now);
        else {
            const [x, y, w] = LAYOUT.restBall;
            ball(ctx, this.img('ball'), x, y, w, 0);
        }
        tape(ctx, COPY[label], 600, 463, 61, -3);
        if (label === 'tap') line(ctx, COPY.sub, 600, 631, 1.228);
    }

    private drawCode(code: string) {
        const { ctx } = this;
        ctx.save();
        ctx.font = '700 42px Sora';
        ctx.fillStyle = YELLOW;
        ctx.textBaseline = 'alphabetic';
        const label = ctx.measureText(COPY.reference).width;
        const value = ctx.measureText(code).width;
        const gap = 38;
        const left = 600 - (label + gap + value) / 2;
        ctx.fillText(COPY.reference, left, 622);
        ctx.fillText(code, left + label + gap, 622);
        ctx.restore();
    }

    private drawPickup(now: number) {
        const { ctx } = this;
        logo(ctx, this.img('logo'));
        const u = (now - this.since) / 1000;
        const a = this.options.reduced ? 0 : 0.3 * Math.exp(-1.6 * u) * Math.cos(3.2 * u);
        const [x, y, w] = LAYOUT.pickupBall;
        const r = 273;
        ball(ctx, this.img('ball'), x + r * Math.sin(a), y - r + r * Math.cos(a), w, -a * 57.3);
        headline(ctx, 'pickup', COPY.pickup, 603, 494, 919, 272);
        art(ctx, this.img('arrow'), 600, 706, 86);
        if (this.offersBoard) this.drawBoardButton(now);
    }

    private drawBoardButton(now: number) {
        const { ctx } = this;
        const [x, y, w, h] = LAYOUT.boardButton;
        const left = Math.max(0, 1 - (now - this.offerStart()) / BUDGET.boardOfferMs);
        const pulse = this.options.reduced ? 1 : 1 + 0.03 * Math.sin(now / 160);
        ctx.save();
        ctx.translate(x, y);
        ctx.rotate((-2 * Math.PI) / 180);
        ctx.scale(pulse, pulse);
        ctx.fillStyle = YELLOW;
        ctx.beginPath();
        ctx.roundRect(-w / 2, -h / 2, w, h, h / 2);
        ctx.fill();
        // The time left to choose, draining along the bottom...
        ctx.fillStyle = 'rgba(0,0,0,.25)';
        ctx.fillRect(-w / 2 + h / 2, h / 2 - 9, (w - h) * left, 4);
        ctx.fillStyle = '#000';
        ctx.font = '700 26px Sora';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText(`${COPY.seeBoard} →`, 0, -2);
        ctx.restore();
    }

    private drawPair(s: Session, mode: 'prep' | 'print') {
        const { ctx } = this;
        logo(ctx, this.img('logo'));
        const photos = [s.photos.a, s.photos.b];
        LAYOUT.photos.forEach((box, i) => {
            const photo = photos[i];
            if (photo) drawCover(ctx, photo.bitmap, false, box);
        });
        tape(ctx, COPY.candid, 315, 474, 42.5, -5);
        tape(ctx, COPY.posed, 874, 474, 42.5, 4);
        if (mode === 'prep') line(ctx, COPY.wait, 600, 666, 1.646);
        else {
            headline(ctx, 'printing', COPY.printing, 600, 641, 907, 159);
            line(ctx, COPY.hold, 600, 766, 1.268);
        }
    }

    private crown(s: Session): Head {
        return s.aim ?? [600, 200];
    }

    private side(s: Session) {
        return s.side;
    }

    private contact(s: Session): Head {
        const [x, y] = this.crown(s);
        return [x + this.side(s) * 72, y + 90];
    }

    private drawRun(s: Session, t: number) {
        const { ctx } = this;
        const less = this.options.reduced;

        if (t >= TIMING.portrait) {
            this.drawPair(s, 'prep');
            if (!less && t < TIMING.portrait + TIMING.flash) {
                ctx.fillStyle = `rgba(255,255,255,${1 - (t - TIMING.portrait) / TIMING.flash})`;
                ctx.fillRect(0, 0, STAGE.width, STAGE.height);
            }
        } else if (t < TIMING.turn) {
            this.drawBlow(s, t);
        } else if (t < TIMING.hit) {
            this.drawCamera('look');
            this.sweep(s, t);
            const cue = CUES.filter(([v]) => t >= v).at(-1)?.[1] ?? 'turn';
            const size = stripSize(ctx, COPY[cue]);
            const scale = Math.min(620 / size.width, 115 / size.height);
            strip(ctx, COPY[cue], 600, 647, scale, cue === 'meeny' ? 4 : -4);
        } else if (t < TIMING.clear) {
            this.burst(s, t - TIMING.hit);
            if (t < TIMING.youUntil) {
                const group = s.aim === null;
                const pulse = less ? 370 : 374 + 45 * Math.sin(clamp((t - TIMING.hit) / 0.3) * Math.PI);
                const text = group ? COPY.group : COPY.you;
                strip(
                    ctx,
                    text,
                    group ? 600 : this.crown(s)[0],
                    605,
                    (group ? 810 : pulse) / stripSize(ctx, text).width,
                    -5,
                );
            } else s.paint?.(t, less);
        } else if (t < TIMING.counts[0]) {
            this.drawCamera('reaction');
            tape(ctx, COPY.anyway, 403, 556, 53, -4);
            tape(ctx, COPY.smile, 641, 640, 78, -4);
        } else {
            this.drawCamera('pose');
            tape(ctx, String(TIMING.portrait - Math.floor(t)), 604, 657, 115, -4);
        }

        if (this.canDiscard()) this.drawButton(COPY.discard, 144);
    }

    private drawBlow(s: Session, t: number) {
        const { ctx } = this;
        const less = this.options.reduced;
        this.drawCamera('blow');
        if (s.band === 4 && !less && t < TIMING.ghostUntil) this.drawCamera('blow', 50 * Math.sin(6 * t), 0.34);
        const u = smooth(t / TIMING.ballAway);
        if (t < TIMING.ballAway && !less)
            ball(ctx, this.img('ball'), 600 + 815 * u, 190 - 400 * u, 228 - 120 * u, -70 * u);
        if (t >= TIMING.sensorLine) {
            tape(ctx, s.band === null ? COPY.neutral : COPY.sensor[s.band], 600, 644, 58, -4, 1055);
        }
    }

    private swing(s: Session, t: number, high: boolean): [number, number, number, number] {
        const { pivot, radius, amplitude, ballWidth, impactWidth } = LAYOUT.pendulum;
        const dir = this.side(s);
        const [cx, cy] = this.contact(s);
        if (this.options.reduced) return [600, 94, 130, 0];
        if (t < TIMING.apex) {
            const phase = (Math.PI * 3 * (t - 3)) / (TIMING.apex - 3);
            const entry = clamp((t - 3) / 0.64);
            const theta = -dir * (amplitude + 0.35 * (1 - smooth(entry))) * Math.cos(phase);
            const wobble = high ? 10 * (1 - entry) * Math.sin(17 * t) : 0;
            return [
                pivot[0] + radius * Math.sin(theta),
                pivot[1] + radius * Math.cos(theta),
                ballWidth,
                (-theta * 180) / Math.PI + wobble,
            ];
        }
        const u = clamp((t - TIMING.apex) / (TIMING.hit - TIMING.apex));
        const q = 1 - Math.cos((Math.PI * u) / 2);
        const w = ballWidth + (impactWidth - ballWidth) * q * q;
        const angle0 = dir * amplitude;
        const angle1 = Math.asin(clamp((cx + dir * 70 - pivot[0]) / radius, -1, 1));
        const theta = mix(angle0, angle1, q);
        const endY = cy - 21;
        const y = pivot[1] + radius * Math.cos(theta) + q * q * (endY - pivot[1] - radius * Math.cos(angle1));
        return [pivot[0] + radius * Math.sin(theta), y, w, (-theta * 180) / Math.PI];
    }

    private sweep(s: Session, t: number) {
        const { ctx } = this;
        const high = s.band === 4;
        if (!this.options.reduced) {
            for (let i = 0; i < 2; i++) {
                ctx.beginPath();
                for (let j = 0; j < 12; j++) {
                    const [x, y] = this.swing(s, Math.max(3, t - (12 - j) * 0.013), false);
                    ctx.lineTo(x, y + 36 * i - 22);
                }
                ctx.lineWidth = i ? 3 : 5;
                ctx.strokeStyle = i ? 'rgba(255,255,255,.7)' : 'rgba(248,230,85,.73)';
                ctx.stroke();
            }
        }
        const [x, y, w, deg] = this.swing(s, t, high);
        ball(ctx, this.img('ball'), x, y, w, deg);
    }

    private burst(s: Session, dt: number) {
        const { ctx } = this;
        const less = this.options.reduced;
        const dir = this.side(s);
        const [x, y] = this.contact(s);
        const u = clamp(dt / TIMING.shake);
        const d = less ? 0 : (1 - u) * Math.sin(u * 23);
        ctx.save();
        ctx.translate(8 * d, 12 * d);
        this.drawCamera(dt < 0.48 ? 'look' : 'reaction');

        ctx.save();
        ctx.beginPath();
        ctx.arc(x, y, less ? 1500 : 12 + clamp(dt / 0.24) * 1400, 0, Math.PI * 2);
        ctx.clip();
        art(ctx, this.img('cracks'), x, 400 + y - 117, 1200, 800, 0, 0.85);
        ctx.restore();

        if (!less && dt < 0.12) {
            ctx.save();
            ctx.translate(x + dir * (70 - 34 * clamp(dt / 0.085)), y - 21);
            ctx.scale(1 - 0.21 * Math.sin(u * 9), 1 + 0.14 * Math.sin(u * 9));
            ball(ctx, this.img('ball'), 0, 0, LAYOUT.pendulum.impactWidth, this.swing(s, TIMING.hit, false)[3]);
            ctx.restore();
        }
        if (!less && dt >= 0.08 && dt < 0.88) {
            const p = dt - 0.08;
            for (let i = 0; i < 7; i++) {
                const a = -1.08 + i * 0.9;
                const r = (410 + 110 * (i % 3)) * p + 290 * p * p;
                art(
                    ctx,
                    this.img(`shell${i}`),
                    x + dir * (36 - 215 * p) + r * Math.cos(a),
                    y - 21 + r * Math.sin(a) * 0.93 - 214 * p + 440 * p * p,
                    192 + 125 * p,
                    0,
                    (i % 2 ? -1 : 1) * p * 236,
                    clamp(1 - (p - 0.48) / 0.26),
                );
            }
        }
        if (!less && dt < 0.36) {
            const p = clamp(dt / 0.13);
            const alpha = clamp((0.36 - dt) / 0.18);
            art(ctx, this.img('pop'), x, y, 36 + 194 * Math.sin(p * 1.57), 0, -9 + dt * 24, alpha);
            ctx.beginPath();
            ctx.arc(x, y, 8 + dt * 570, 0, Math.PI * 2);
            ctx.lineWidth = 9 * (1 - dt / 0.36);
            ctx.strokeStyle = `rgba(255,255,255,${alpha})`;
            ctx.stroke();
        }
        for (let i = 0; i < 14; i++) {
            const a = (i * Math.PI) / 7 + 0.12;
            const bx = 600 + 568 * Math.cos(a);
            const by = 351 + 318 * Math.sin(a);
            if (bx > 210 && bx < 975 && by > 125 && by < 590) continue;
            const q = less ? 1 : 1 - (1 - clamp((dt - 0.08) / (0.56 + 0.034 * (i % 3)))) ** 3;
            if (q > 0) {
                art(
                    ctx,
                    this.img(`chip${i % 4}`),
                    mix(x, bx, q),
                    mix(y, by, q) - Math.sin(q * Math.PI) * 117,
                    (65 + 21 * (i % 3)) * Math.sqrt(q),
                    0,
                    i * 72 + q * 174,
                    1 - 0.53 * clamp((dt - 0.78) / 0.45),
                );
            }
        }
        ctx.restore();
    }
}

import type { Assets, Sound } from './assets';
import type { Camera, Moment, Photo } from './camera';
import { capture, drawCover } from './camera';
import type { RoastPacket } from './content';
import { BUDGET, COPY, DOUBLE_VISION, LAYOUT, TIMING } from './content';
import type { Delivered, Devices, Simulation } from './devices';
import { failureText } from './failure';
import type { Head } from './heads';
import { pickRandom } from './heads';
import { view, viewRect } from './stage';
import { RoastWriter } from './roastWriter';
import { finalSwing, strikeOn } from './strike';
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
    underFace,
    YELLOW,
} from './draw';

function sessionUUID(): string {
    if (crypto.randomUUID) return crypto.randomUUID();
    const bytes = crypto.getRandomValues(new Uint8Array(16));
    bytes[6] = (bytes[6] & 0x0f) | 0x40;
    bytes[8] = (bytes[8] & 0x3f) | 0x80;
    const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
    return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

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
    packet: RoastPacket | null;
    waitingSince: number | null;
    paint: Painter | null;
    photos: { a?: Photo; b?: Photo };
    failed: 'a' | 'b' | null;
    hold: 'a' | 'b' | null;
    photoAt: number | null;
    capturedAt: string;
    released: boolean;
    abort: AbortController;
    url?: string;
    code: string;
}

const CUES = [
    [TIMING.turn, 'turn'],
    [TIMING.eeny, 'eeny'],
    [TIMING.meeny, 'meeny'],
    [TIMING.miney, 'miney'],
] as const;

// The ball swings there and back one and a half times before the apex...
const SWING = (TIMING.apex - TIMING.turn) / 1.5;

const SOUNDS: [number, Sound][] = [
    [3, 'chain'],
    [4.06, 'chain'],
    [5.11, 'chain'],
    [TIMING.apex, 'chain'],
    [TIMING.hit, 'impact'],
    [TIMING.counts[0], 'tick'],
    [TIMING.counts[1], 'tick'],
    [TIMING.counts[2], 'tick'],
];

const HOLD: Partial<Record<Screen, number>> = {
    pickup: BUDGET.pickupMs,
    qr: BUDGET.qrMs,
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
    private roasts: RoastWriter;
    private lastFailure: string | null = null;
    onChange?: (screen: Screen) => void;

    constructor(
        private ctx: CanvasRenderingContext2D,
        private assets: Assets,
        public camera: Camera,
        private devices: Devices,
        public options: KioskOptions,
    ) {
        this.roasts = new RoastWriter((seed) => this.devices.roast(seed));
        this.roasts.prepare();
    }

    get failure(): string | null {
        return this.lastFailure;
    }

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
        // A tap has no blow to answer, so its run opens on the ball's comeback.
        const opening = band === null ? TIMING.turn : 0;
        const now = performance.now();
        const id = ++this.sessions;
        this.lastFailure = null;
        this.session = {
            id,
            band,
            start: now - opening * 1000,
            pausedAt: null,
            pausedTotal: 0,
            prev: opening - 1,
            aim: null,
            side: Math.random() < 0.5 ? -1 : 1,
            packet: null,
            waitingSince: null,
            paint: null,
            photos: {},
            failed: null,
            hold: null,
            photoAt: null,
            capturedAt: '',
            released: false,
            abort: new AbortController(),
            code:
                'WB-' +
                Array.from({ length: 4 }, () => 'ACDEFGHJKMNPQRTUVWXY2346789'[Math.floor(Math.random() * 27)]).join(''),
        };
        this.roasts.prepare();
        this.dispatch({ type: 'start', session: id });
    }

    tap(x: number, y: number) {
        if (this.screen === 'idle') return this.trigger(null);
        const [bx, by] = LAYOUT.button;
        const onButton = Math.abs(x - bx) < 100 && Math.abs(y - by) < 50;
        if (!onButton) return;
        if (this.canDiscard()) this.discard();
        else this.dispatch({ type: 'done' });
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

    private holdForCandid(s: Session, now: number) {
        if (!this.camera.still || s.prev >= TIMING.clear) return;
        if (s.photos.a && s.photoAt !== null) {
            const live = (this.camera.lastFrameAt?.() ?? now) > s.photoAt;
            if (live || now - s.photoAt >= BUDGET.previewBackMs) {
                s.hold = null;
                this.resume(s);
                return;
            }
        }
        // Keep a slow first shot from consuming the portrait countdown.
        const holdAt = TIMING.clear - 0.001;
        if (s.pausedAt === null && this.clock(s, now) >= holdAt) s.pausedAt = s.start + s.pausedTotal + holdAt * 1000;
    }

    // Until the roast is there, the ball swings on and the booth counts "Eeny, meeny, miney" again: a whole swing back
    // is the same place in the same motion, so nothing stops or jumps. After BUDGET.roastMs, or at once when the model
    // failed, the run goes on with a ready-made roast.
    private swingUntilRoast(s: Session, now: number) {
        const late = this.clock(s, now) - TIMING.apex;
        if (s.pausedAt !== null || late < 0 || s.prev >= TIMING.apex) return;
        if (this.roasts.ready || this.roasts.failed) return;
        s.waitingSince ??= now;
        if (now - s.waitingSince > BUDGET.roastMs) return;
        const back = SWING * (Math.floor(late / SWING) + 1);
        s.pausedTotal += back * 1000;
        s.prev -= back;
    }

    private pause(s: Session) {
        s.pausedAt ??= performance.now();
    }

    private resume(s: Session) {
        if (s.pausedAt === null) return;
        s.pausedTotal += performance.now() - s.pausedAt;
        s.pausedAt = null;
    }

    close() {
        this.roasts.stop();
        this.reset();
    }

    reset() {
        this.dispatch({ type: 'reset' });
    }

    private purge() {
        this.session?.abort.abort('cleared');
        this.session?.photos.a?.bitmap.close();
        this.session?.photos.b?.bitmap.close();
        this.session = null;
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
        s.packet = this.roasts.take();
        s.paint = prepareRoast(this.ctx, s.packet);
    }

    private pickTarget(s: Session) {
        s.aim = pickRandom(this.camera.crowns());
    }

    private async shoot(s: Session, slot: 'a' | 'b') {
        const moment: Moment = slot === 'a' ? 'reaction' : 'pose';
        if (this.camera.still) s.hold = slot;
        try {
            if (this.options.sim.failNextCapture) {
                this.options.sim.failNextCapture = false;
                throw new Error('Simulated capture failure');
            }
            const capturedAt = new Date().toISOString();
            const photo = await capture(this.camera, moment, s.abort.signal);
            if (this.session !== s) return photo.bitmap.close();
            if (slot === 'a') s.capturedAt = capturedAt;
            s.photos[slot] = photo;
            s.photoAt = performance.now();
            this.assets.play('shutter');
            if (slot === 'b') s.hold = null;
            if (slot === 'b') this.dispatch({ type: 'portraitTaken', session: s.id });
        } catch (error) {
            if (this.session !== s) return;
            this.lastFailure = `Capturing photo ${slot.toUpperCase()}: ${failureText(error)}`;
            this.pause(s);
            s.hold = null;
            s.failed = slot;
            this.dispatch({ type: 'captureFailed', session: s.id });
        }
    }

    private async release(s: Session) {
        const { packet } = s;
        const { a, b } = s.photos;
        if (!packet || !a || !b) return;
        s.released = true;
        let delivered: Delivered;
        let timer: ReturnType<typeof setTimeout> | undefined;
        try {
            const delivery = this.devices.deliver(
                { a: a.blob, b: b.blob, packet, capturedAt: s.capturedAt, sessionId: sessionUUID() },
                s.abort.signal,
            );
            const timeout = new Promise<never>((_, reject) => {
                timer = setTimeout(
                    () => reject(new Error(`Photo delivery took longer than ${BUDGET.galleryMs / 1000} s`)),
                    BUDGET.galleryMs,
                );
            });
            delivered = await Promise.race([delivery, timeout]);
        } catch (error) {
            if (this.session !== s) return;
            this.lastFailure = failureText(error);
            this.dispatch({ type: 'galleryFailed', session: s.id });
            return;
        } finally {
            clearTimeout(timer);
        }
        if (this.session !== s) return;
        const { url, number } = delivered;
        s.url = url;
        if (delivered.printingDisabled) {
            this.dispatch({ type: 'printSkipped', session: s.id });
            return;
        }
        const scoreA = 5 + Math.floor(Math.random() * 11);
        const scoreB = 10 + Math.floor(Math.random() * 36);
        const job = this.devices.print({ packet, scores: [scoreA, scoreB], url, number });
        const ack = new Promise<boolean>((resolve) => setTimeout(() => resolve(false), BUDGET.printerAckMs));
        const accepted = await Promise.race([job.accepted, ack]);
        if (accepted === 'skipped') {
            this.dispatch({ type: 'printSkipped', session: s.id });
            return;
        }
        if (!accepted) {
            this.lastFailure = job.failure() ?? `The printer didn't answer within ${BUDGET.printerAckMs / 1000} s`;
            this.dispatch({ type: 'printerOffline', session: s.id });
            return;
        }
        if (!this.dispatch({ type: 'printAccepted', session: s.id })) return;
        await job.delivered;
        this.dispatch({ type: 'printDelivered', session: s.id });
    }

    frame(now: number) {
        if (this.session && this.screen === 'run') this.swingUntilRoast(this.session, now);
        const s = this.session;
        if (s && this.screen === 'run') this.holdForCandid(s, now);
        if (s && (this.screen === 'run' || this.screen === 'prep')) this.advance(s, this.clock(s, now));
        this.camera.track(this.screen === 'idle' || (this.screen === 'run' && !!s && this.clock(s, now) < TIMING.apex));
        const hold = HOLD[this.screen];
        if (hold !== undefined && now - this.since > hold) this.dispatch({ type: 'timeout' });
        this.render(now);
    }

    private img(name: string) {
        return this.assets.image(name);
    }

    private render(now: number) {
        const { ctx } = this;
        ctx.save();
        ctx.fillStyle = '#000';
        ctx.fillRect(...viewRect());
        const s = this.session;

        switch (this.screen) {
            case 'idle':
                if (this.devices.sensorAvailable) this.drawIdle(now);
                else this.drawRest(now, 'tap', true);
                break;
            case 'run':
            case 'prep':
                if (s) this.drawRun(s, now);
                break;
            case 'print':
                if (s) this.drawPair(s, 'print');
                break;
            case 'pickup':
                this.drawPickup(now);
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
        drawCover(this.ctx, source, this.camera.live, viewRect());
        this.ctx.restore();
    }

    private drawButton(text: string, width: number) {
        const [x, y] = LAYOUT.button;
        button(this.ctx, text, x, y, width);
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

    private strike(s: Session) {
        return strikeOn(this.crown(s), this.side(s));
    }

    private portraitReady(s: Session) {
        return !this.camera.still || !!s.photos.b;
    }

    private drawRun(s: Session, now: number) {
        const t = this.clock(s, now);
        const { ctx } = this;
        const less = this.options.reduced;

        if (s.hold) {
            this.drawHold(s.hold, !!s.photos.a);
        } else if (t >= TIMING.portrait && this.portraitReady(s)) {
            this.drawPair(s, 'prep');
        } else if (t < TIMING.turn) {
            this.drawBlow(s, t);
        } else if (t < TIMING.hit) {
            this.drawCamera('look');
            this.sweep(s, t);
            const spoken = CUES.filter(([v]) => t >= v).at(-1)?.[1] ?? 'turn';
            const cue = s.band === null && spoken === 'turn' ? 'eeny' : spoken;
            const size = stripSize(ctx, COPY[cue]);
            const scale = Math.min(620 / size.width, 115 / size.height);
            strip(ctx, COPY[cue], 600, 647, scale, cue === 'meeny' ? 4 : -4);
        } else if (t < TIMING.clear && s.photos.a) {
            this.drawCamera('reaction');
        } else if (t < TIMING.clear) {
            this.burst(s, t - TIMING.hit);
            if (t < TIMING.youUntil) {
                const group = s.aim === null;
                const text = group ? COPY.group : COPY.you;
                const size = stripSize(ctx, text);
                const rest = less ? 370 : 374;
                const swell = less ? 0 : 45;
                const width = group ? 810 : rest + swell * Math.sin(clamp((t - TIMING.hit) / 0.3) * Math.PI);
                const widest = rest + swell;
                const [x, y] = group
                    ? [600, 605]
                    : underFace(this.crown(s), widest, (widest * size.height) / size.width, -5, view);
                strip(ctx, text, x, y, width / size.width, -5);
            } else s.paint?.(t, less);
        } else if (t < TIMING.counts[0]) {
            this.drawCamera('reaction');
            tape(ctx, COPY.firstTaken, 435, 556, 53, -4);
            tape(ctx, COPY.smile, 641, 640, 78, -4);
        } else {
            this.drawCamera('pose');
            if (t < TIMING.portrait) tape(ctx, String(TIMING.portrait - Math.floor(t)), 604, 657, 115, -4);
        }

        const sincePhoto = s.photoAt === null ? Infinity : (now - s.photoAt) / 1000;
        if (!less && sincePhoto >= 0 && sincePhoto < TIMING.flash) {
            ctx.fillStyle = `rgba(255,255,255,${1 - sincePhoto / TIMING.flash})`;
            ctx.fillRect(...viewRect());
        }

        if (this.canDiscard()) this.drawButton(COPY.discard, 144);
    }

    private drawHold(slot: 'a' | 'b', firstTaken: boolean) {
        const { ctx } = this;
        if (slot === 'a' && firstTaken) return tape(ctx, COPY.firstTaken, 600, 400, 130, -4);
        tape(ctx, slot === 'a' ? COPY.holdFace : COPY.holdStill, 600, 370, 130, -4);
        line(ctx, slot === 'a' ? COPY.takingFirst : COPY.takingSecond, 600, 560, 1.6);
    }

    private drawBlow(s: Session, t: number) {
        const { ctx } = this;
        const less = this.options.reduced;
        this.drawCamera('blow');
        const sway = DOUBLE_VISION[s.band ?? 0];
        if (sway > 0 && !less && t < TIMING.ghostUntil) this.drawCamera('blow', sway * Math.sin(6 * t), 0.34);
        const u = smooth(t / TIMING.ballAway);
        if (t < TIMING.ballAway && !less)
            ball(ctx, this.img('ball'), 600 + 815 * u, 190 - 400 * u, 228 - 120 * u, -70 * u);
        if (s.band !== null && t >= TIMING.sensorLine) {
            tape(ctx, COPY.sensor[s.band], 600, 644, 58, -4, 1055);
        }
    }

    private swing(s: Session, t: number, high: boolean): [number, number, number, number] {
        const { pivot, radius, amplitude, ballWidth } = LAYOUT.pendulum;
        const dir = this.side(s);
        if (this.options.reduced) return [600, 94, 130, 0];
        if (t < TIMING.apex) {
            const phase = (Math.PI * 2 * (t - TIMING.turn)) / SWING;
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
        return finalSwing(this.strike(s), dir, clamp((t - TIMING.apex) / (TIMING.hit - TIMING.apex)));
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
        const {
            scale,
            contact: [x, y],
            width,
        } = this.strike(s);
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
            const ballY = y - 21 * scale;
            ctx.translate(x + dir * (70 - 34 * clamp(dt / 0.085)) * scale, ballY);
            ctx.scale(1 - 0.21 * Math.sin(u * 9), 1 + 0.14 * Math.sin(u * 9));
            ball(ctx, this.img('ball'), 0, 0, width, this.swing(s, TIMING.hit, false)[3], ballY - view.y);
            ctx.restore();
        }
        ctx.save();
        ctx.translate(x, y);
        ctx.scale(scale, scale);
        if (!less && dt >= 0.08 && dt < 0.88) {
            const p = dt - 0.08;
            for (let i = 0; i < 7; i++) {
                const a = -1.08 + i * 0.9;
                const r = (410 + 110 * (i % 3)) * p + 290 * p * p;
                art(
                    ctx,
                    this.img(`shell${i}`),
                    dir * (36 - 215 * p) + r * Math.cos(a),
                    -21 + r * Math.sin(a) * 0.93 - 214 * p + 440 * p * p,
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
            art(ctx, this.img('pop'), 0, 0, 36 + 194 * Math.sin(p * 1.57), 0, -9 + dt * 24, alpha);
            ctx.beginPath();
            ctx.arc(0, 0, 8 + dt * 570, 0, Math.PI * 2);
            ctx.lineWidth = 9 * (1 - dt / 0.36);
            ctx.strokeStyle = `rgba(255,255,255,${alpha})`;
            ctx.stroke();
        }
        ctx.restore();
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

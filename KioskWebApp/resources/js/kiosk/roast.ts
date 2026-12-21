import type { RoastPacket } from './content';
import { FALLBACKS } from './content';

export const THEMES = {
    WORK_BREAKDOWN: ['fewer meetings', 'tiny change', 'the boss', 'as discussed', 'deadline'],
    BREAK_UP: ['never again', 'deleted number', 'blocked ex', 'second date', 'single by choice'],
    BROKEN_PROMISE: ['next week', 'reading goal', 'cancelled plans', 'screen time', 'new year planner'],
    SOMETHING_ELSE: ['two drinks', 'hat', 'phone', 'pose', 'AI feedback'],
} as const;

export type Theme = keyof typeof THEMES;

// Same order as FALLBACKS, so the reserve for a turn is always from the theme the model was asked for...
const ORDER: Theme[] = ['WORK_BREAKDOWN', 'BREAK_UP', 'BROKEN_PROMISE', 'SOMETHING_ELSE'];

export const AVOID_LIMIT = 5;

export interface Seed {
    theme: Theme;
    cue: string;
    avoid: string[];
}

export function seedFor(turn: number, avoid: string[]): Seed {
    const theme = ORDER[turn % ORDER.length];
    const cues = THEMES[theme];
    return {
        theme,
        cue: cues[Math.floor(turn / ORDER.length) % cues.length],
        avoid: avoid.slice(-AVOID_LIMIT),
    };
}

export function fallbackFor(turn: number): RoastPacket {
    return FALLBACKS[turn % FALLBACKS.length];
}

const FIELDS: (keyof RoastPacket)[] = [
    'setup',
    'beat',
    'punchline',
    'item_a',
    'item_b',
    'condition',
    'repair',
    'warranty',
    'bright_side',
];

// The booth shows whatever the model wrote; it only needs every field to be there...
export function validPacket(value: unknown): value is RoastPacket {
    if (!value || typeof value !== 'object' || Array.isArray(value)) return false;
    const packet = value as Record<string, unknown>;
    return FIELDS.every((key) => typeof packet[key] === 'string' && packet[key].trim() !== '');
}

const isObject = (value: unknown): value is Record<string, unknown> =>
    !!value && typeof value === 'object' && !Array.isArray(value);

// The model may wrap the packet in { roast: ... } and nest item_a, item_b and condition under situation;
// the booth works with the flat packet either way.
export function toPacket(value: unknown): RoastPacket | null {
    const body = isObject(value) && isObject(value.roast) ? value.roast : value;
    if (!isObject(body)) return null;
    const packet = isObject(body.situation) ? { ...body.situation, ...body } : body;
    if (!validPacket(packet)) return null;
    return Object.fromEntries(FIELDS.map((key) => [key, packet[key]])) as unknown as RoastPacket;
}

export async function requestRoast(seed: Seed, signal: AbortSignal): Promise<RoastPacket | null> {
    const response = await fetch('/api/roasts', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify(seed),
        signal,
    });
    if (!response.ok) return null;
    return toPacket(await response.json());
}

// The caption the guest saw on screen, kept with their photos in the gallery.
export function roastText(packet: RoastPacket): string {
    return [packet.setup, packet.beat, packet.punchline].join('\n');
}

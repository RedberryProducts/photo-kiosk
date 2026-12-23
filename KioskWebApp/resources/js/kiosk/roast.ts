import type { RoastPacket } from './content';
import { FALLBACKS } from './content';
import { pickRandom } from './heads';

// Same order as FALLBACKS, so the reserve for a turn is always from the theme the model was asked for...
export const THEMES = ['WORK_BREAKDOWN', 'BREAK_UP', 'BROKEN_PROMISE', 'SOMETHING_ELSE'] as const;

export type Theme = (typeof THEMES)[number];

// The habits a roast can be about. The booth picks one at random, because the model has no memory of earlier guests
// and keeps choosing the same favourite when it picks for itself.
export const SCENES: Record<Theme, string[]> = {
    WORK_BREAKDOWN: [
        'looking at other jobs after a bad meeting',
        'planning to quit on Sunday, then going to work on Monday',
        'writing I hope this email finds you well',
        'leaving work until the last minute',
        'taking all day for a two-minute task',
        'pretending to listen in a meeting',
        'laughing at a joke you did not hear at work',
        'saying no problem when it is a problem',
        'practising how to quit, then not quitting',
        'agreeing to more work while trying to quit',
        'blaming Tbilisi traffic for being late to work',
    ],
    BREAK_UP: [
        'writing a message, then deleting it',
        'showing a message to friends before answering',
        'worrying about a short reply',
        'checking who viewed your story',
        'muting someone, then checking their page',
        'scrolling too far down a profile',
        'accidentally liking an old photo',
        'keeping screenshots of a chat',
        'forgetting to answer a message',
        'deleting a dating app, then downloading it again',
        'saying never again, then looking again',
    ],
    BROKEN_PROMISE: [
        'saying you are outside when you are not',
        'leaving in five minutes',
        'starting on Monday',
        'going to the gym',
        'watching only one episode',
        'promising to catch up soon',
        'promising to leave a party early, then staying late',
        'finishing it tomorrow',
        'telling the Bolt driver you are coming down',
        'telling your mother you are almost home',
    ],
    SOMETHING_ELSE: [
        'using the wrong door',
        'saying you are full, then eating more khinkali',
        'eating khinkali with a fork',
        'saying goodbye at the door for an hour',
        'telling your grandmother you already ate',
        'using the wrong door',
        'saying goodbye, then walking the same way',
        'laughing at something you did not hear',
        'being happy when plans are cancelled',
        'refusing food, then taking some',
        'waving back at someone who waved at another person',
        'forgetting a name right after hearing it',
        'opening the fridge again and again',
        'saying you too to the waiter',
        'pretending to be busy to avoid small talk',
    ],
};

export const SHAPES = ['story', 'diagnosis'] as const;

export type Shape = (typeof SHAPES)[number];

// The most the server accepts...
export const AVOID_LIMIT = 10;
const LONGEST_AVOID = 200;

export interface Seed {
    theme: Theme;
    scene: string;
    shape: Shape;
    avoid: string[];
}

// Shapes alternate from guest to guest. The theme order moves along by one each round, so every theme gets both shapes.
export function shapeFor(turn: number): Shape {
    return turn % 2 === 0 ? 'story' : 'diagnosis';
}

function themeIndex(turn: number): number {
    return (turn + Math.floor(turn / THEMES.length)) % THEMES.length;
}

export function seedFor(turn: number, avoid: string[]): Seed {
    const theme = THEMES[themeIndex(turn)];
    return {
        theme,
        scene: pickRandom(SCENES[theme]) ?? '',
        shape: shapeFor(turn),
        avoid: avoid.slice(-AVOID_LIMIT).map((roast) => roast.slice(0, LONGEST_AVOID)),
    };
}

export function fallbackFor(turn: number): RoastPacket {
    return FALLBACKS[themeIndex(turn)];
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

// The roast on one line, so the model knows the whole joke it must not repeat.
export function roastLine(packet: RoastPacket): string {
    return [packet.setup, packet.beat, packet.punchline].join(' / ');
}

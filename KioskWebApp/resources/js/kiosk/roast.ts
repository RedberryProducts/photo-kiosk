import type { RoastPacket } from './content';
import { pickRandom } from './heads';

export const THEMES = ['WORK_BREAKDOWN', 'BREAK_UP', 'BROKEN_PROMISE', 'SOMETHING_ELSE'] as const;

export type Theme = (typeof THEMES)[number];

// The starting areas system.txt lists under each theme, and nothing else. Keep both in step.
export const CUES: Record<Theme, string[]> = {
    WORK_BREAKDOWN: [
        'Taking a break before starting work',
        'Pretending to understand a meeting',
        'Saying you’ll finish something today',
        'Laughing at a joke you didn’t hear',
        'Preparing to work instead of actually working',
        'Checking the time repeatedly',
        'Forgetting why you opened a tab',
        'Saying “no worries” when something is clearly annoying',
        'Agreeing to something before understanding it',
    ],
    BREAK_UP: [
        'Asking friends what to reply',
        'Checking someone’s profile after saying you don’t care',
        'Writing and deleting messages',
        'Checking who viewed your story',
        'Pretending not to be interested',
        'Bringing up someone you said you would stop talking about',
        'Taking too long to reply on purpose',
        'Overthinking a simple message',
    ],
    BROKEN_PROMISE: [
        'Being ready in five minutes',
        'Saying you’re already on your way',
        'Leaving a party early',
        'Having just one drink',
        'Watching one more episode',
        'Going to bed early',
        'Starting something tomorrow',
        'Promising to stop checking your phone',
        'Saying you won’t order food and then ordering food',
    ],
    SOMETHING_ELSE: [
        'Taking food after saying you don’t want any',
        'Making plans and rejecting everyone’s suggestions',
        'Saying goodbye and continuing the conversation',
        'Telling a story that takes too long',
        'Laughing without knowing what happened',
        'Pretending you know a song',
        'Being relieved when plans are cancelled',
        'Taking forever to choose what to eat',
        'Repeating a story everyone has already heard',
        'Asking someone a question and immediately getting distracted',
        'Walking in the wrong direction with complete confidence',
    ],
};

// The most the server accepts...
export const AVOID_LIMIT = 10;
const LONGEST_AVOID = 200;

export interface Seed {
    theme: Theme;
    cue: string;
    avoid: string[];
}

// The order moves along by one each round, so a theme isn't tied to one shape while the model alternates them.
function themeIndex(turn: number): number {
    return (turn + Math.floor(turn / THEMES.length)) % THEMES.length;
}

export function seedFor(turn: number, avoid: string[]): Seed {
    const theme = THEMES[themeIndex(turn)];
    return {
        theme,
        cue: pickRandom(CUES[theme]) ?? '',
        avoid: avoid.slice(-AVOID_LIMIT).map((roast) => roast.slice(0, LONGEST_AVOID)),
    };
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

export async function requestRoast(seed: Seed): Promise<RoastPacket | null> {
    const response = await fetch('/api/roasts', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify(seed),
    });
    if (!response.ok) return null;
    const packet: unknown = await response.json();
    return validPacket(packet) ? packet : null;
}

// The caption the guest saw on screen, kept with their photos in the gallery.
export function roastText(packet: RoastPacket): string {
    return [packet.setup, packet.beat, packet.punchline].join('\n');
}

// The roast on one line, so the model knows the whole joke it must not repeat.
export function roastLine(packet: RoastPacket): string {
    return [packet.setup, packet.beat, packet.punchline].join(' / ');
}

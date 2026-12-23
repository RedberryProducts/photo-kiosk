import type { RoastPacket } from './content';

/** A roast for tests only; the booth shows nothing but what the model writes. */
export const TEST_ROAST: RoastPacket = {
    setup: 'You said one thing.',
    beat: 'Then you did another.',
    punchline: 'In a test.',
    item_a: 'One thing',
    item_b: 'Another thing',
    condition: 'Only tests see this.',
    repair: 'Run them again.',
    warranty: 'Void outside tests.',
    bright_side: 'You keep the tests green.',
};

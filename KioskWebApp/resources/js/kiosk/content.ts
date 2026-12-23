export const STAGE = { width: 1200, height: 800 } as const;

export const COPY = {
    idle: ['WHAT DOESN’T BREAK YOU', 'SWINGS BACK.'],
    sub: 'Take a picture and a slight beating.',
    blow: 'BLOW ME AWAY',
    sensor: [
        'Sober? At this party?',
        'Ooh, someone’s been drinking.',
        'Was that air or vodka?',
        'Aww. Too drunk to save yourselves.',
        'Great. Now I’m drunk too.',
    ],
    turn: 'My turn.',
    eeny: 'Eeny,',
    meeny: 'Meeny,',
    miney: 'Miney…',
    you: 'YOU!',
    group: 'ALL OF YOU!',
    anyway: 'Anyway.',
    smile: 'Crack a smile.',
    candid: 'THE BREAKDOWN',
    posed: 'THE COVER-UP',
    printing: ['PRINTING YOUR', '2026 DAMAGE REPORT.'],
    hold: 'Please hold it together.',
    pickup: ['PICK UP', 'THE PIECES.'],
    scan: 'SCAN FOR THE EVIDENCE',
    both: 'Both photos. All the damage.',
    tap: 'TAP TO START',
    retry: 'One more take.',
    wait: 'Getting your photos ready…',
    queued: 'Photos saved. Ask the booth team for help.',
    fail: 'We missed that one. Let’s try again.',
    service: 'Taking a break. Back soon.',
    gone: 'Session cleared.',
    discard: 'Discard',
    done: 'Done',
    reference: 'YOUR CODE',
} as const;

export const RECEIPT_COPY = {
    title: ['WRECKING', 'BALL'],
    band: 'DAMAGE REPORT',
    assessment: 'EXPERT ASSESSMENT',
    breakdown: 'DAMAGE BREAKDOWN',
    broken: 'BROKEN',
    intact: 'STILL INTACT',
    condition: 'CURRENT CONDITION',
    repair: 'REPAIR PLAN',
    warranty: 'WARRANTY',
    brightSide: 'THE GOOD PART',
    scan: 'SCAN FOR THE EVIDENCE',
    both: 'Both photos. All the damage.',
    brand: 'REDBERRY',
    signoff: ['Whatever broke you is so last year.', 'Here’s to your next big break.'],
} as const;

/** How far the guest's double sways on the blow screen, in stage pixels, by sensor band. A sober guest sees straight. */
export const DOUBLE_VISION = [0, 14, 26, 38, 50] as const;

export const TIMING = {
    ballAway: 0.52,
    sensorLine: 0.45,
    ghostUntil: 2.5,
    turn: 3,
    eeny: 3.8,
    meeny: 4.6,
    miney: 5.4,
    apex: 6.16,
    lockPacket: 6.9,
    hit: 7,
    youUntil: 7.42,
    lines: [7.42, 8.22, 9.18],
    lineDuration: 0.66,
    candid: 13.5,
    clear: 15,
    liveBeforeSmile: 1,
    counts: [16, 17, 18],
    portrait: 19,
    flash: 0.17,
    release: 21,
    shake: 0.32,
} as const;

export const BUDGET = {
    emptyFrameMs: 5000,
    galleryMs: 8000,
    shotMs: 15000,
    printerAckMs: 8000,
    pickupMs: 3000,
    qrMs: 20000,
    referenceMs: 20000,
    messageMs: 2000,
    retryMs: 2000,
} as const;

export const LAYOUT = {
    logo: [39, 33, 137, 23],
    pendulum: { pivot: [600, -536], radius: 805, amplitude: 0.702, ballWidth: 163, impactWidth: 216 },
    idleBall: { pivot: [600, -82], radius: 273, width: 228 },
    restBall: [600, 189, 250],
    pickupBall: [584, 196, 256],
    crowns: [
        [316, 214],
        [612, 161],
        [862, 215],
    ],
    tapeCenter: [600, 647],
    lines: [
        [561, 522],
        [605, 607],
        [651, 703],
    ],
    photos: [
        [48, 119, 540, 360],
        [612, 119, 540, 360],
    ],
    qr: [442, 249, 316, 316],
    button: [1093, 55],
} as const;

export interface RoastPacket {
    setup: string;
    beat: string;
    punchline: string;
    item_a: string;
    item_b: string;
    condition: string;
    repair: string;
    warranty: string;
    bright_side: string;
}

export const FALLBACKS: RoastPacket[] = [
    {
        setup: 'You booked a meeting.',
        beat: 'About having fewer meetings.',
        punchline: 'Every Monday.',
        item_a: 'One meeting',
        item_b: 'Weekly repeat',
        condition: 'You added a meeting to remove one.',
        repair: 'Cancel Monday’s meeting. Goal reached.',
        warranty: 'Void if we meet to celebrate.',
        bright_side: 'You just gave everyone an hour of Monday back.',
    },
    {
        setup: 'You deleted your ex’s number.',
        beat: 'Then you called it.',
        punchline: 'From memory.',
        item_a: 'Deleted contact',
        item_b: 'Perfect memory',
        condition: 'The number is gone. You still know it.',
        repair: 'Learn the pizza place’s number instead.',
        warranty: 'Covers one call. Pizza only.',
        bright_side: 'You remember the little things people tell you. Keep that.',
    },
    {
        setup: 'You said you’d come.',
        beat: 'We saved you a seat.',
        punchline: 'It’s wearing a coat now.',
        item_a: 'One empty seat',
        item_b: 'One warm coat',
        condition: 'The coat has met everyone.',
        repair: 'Come get your seat before dessert.',
        warranty: 'The coat gets dessert if you’re late.',
        bright_side: 'We saved the seat because we wanted you there.',
    },
    {
        setup: 'You asked AI for honesty.',
        beat: 'It answered.',
        punchline: '“Try again. Be nicer.”',
        item_a: 'Honest answer',
        item_b: 'Emergency rewrite',
        condition: 'The truth is getting a nicer version.',
        repair: 'Read the first answer once. Quietly.',
        warranty: 'Unlimited edits until you’re right.',
        bright_side: 'You can laugh at yourself. That makes the edits worth it.',
    },
];

const LOCAL_DEMO_GALLERY_URL = 'http://localhost:8001/photos/demo';

export const DEMO_GALLERY_URL: string =
    import.meta.env.VITE_GALLERY_URL || (import.meta.env.DEV ? LOCAL_DEMO_GALLERY_URL : '');

export const STARTUP_PROBLEMS = {
    denied: { title: 'The camera is switched off.', fix: 'Allow camera access for this page, then reload.' },
    busy: { title: 'The camera is busy.', fix: 'Close any other app or tab using the camera, then reload.' },
    missing: { title: 'No camera found.', fix: 'Plug the camera in, then reload.' },
    insecure: { title: 'The camera needs a secure page.', fix: 'Open the booth on localhost or over HTTPS.' },
    camera: { title: 'The camera didn’t start.', fix: 'Reconnect the camera, then reload.' },
    assets: { title: 'The booth didn’t finish loading.', fix: 'Check the connection, then reload.' },
    unknown: { title: 'Taking a break. Back soon.', fix: 'Something failed at start-up. Reload the page.' },
} as const;

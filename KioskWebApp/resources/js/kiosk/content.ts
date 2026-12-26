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
    firstTaken: 'Photo 1 taken.',
    smile: 'Crack a smile.',
    candid: 'THE BREAKDOWN',
    posed: 'THE COVER-UP',
    holdFace: 'HOLD THAT FACE.',
    holdStill: 'DON’T MOVE.',
    takingFirst: 'Taking photo 1 of 2…',
    takingSecond: 'Taking photo 2 of 2…',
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

/** How far the guest's double sways on the blow screen, in stage pixels, by sensor band. None and Low see straight. */
export const DOUBLE_VISION = [0, 0, 26, 38, 50] as const;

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
    candid: 10.75,
    clear: 11,
    counts: [12, 13, 14],
    portrait: 15,
    flash: 0.17,
    release: 17,
    shake: 0.32,
} as const;

export const BUDGET = {
    roastMs: 6000,
    emptyFrameMs: 5000,
    galleryMs: 8000,
    shotMs: 15000,
    previewBackMs: 1000,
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

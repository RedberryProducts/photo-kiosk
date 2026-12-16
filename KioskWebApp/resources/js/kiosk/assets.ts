const IMAGES: Record<string, string> = {
    ball: 'art/ball.png',
    arrow: 'art/arrow.svg',
    logo: 'art/redberry.svg',
    cracks: 'fx/cracks.svg',
    pop: 'fx/pop.svg',
    flake: 'fx/flake.svg',
    chip0: 'fx/heart-chip.png',
    chip1: 'fx/lock-chip.png',
    chip2: 'fx/mug-chip.png',
    chip3: 'fx/vase-chip.png',
    'photo-blow': 'photos/blow.jpg',
    'photo-look': 'photos/look.jpg',
    'photo-breakdown': 'photos/breakdown.jpg',
    'photo-cover-up': 'photos/cover-up.jpg',
    ...Object.fromEntries([0, 1, 2, 3, 4, 5, 6].map((i) => [`shell${i}`, `fx/shell-${i}.png`])),
};

export type Sound = 'chain' | 'impact' | 'tick' | 'shutter' | 'type';
const SOUNDS: Sound[] = ['chain', 'impact', 'tick', 'shutter', 'type'];

export interface Assets {
    image(name: string): HTMLImageElement;
    play(sound: Sound): void;
    muted: boolean;
}

async function loadImage(src: string) {
    const image = new Image();
    image.src = src;
    await image.decode();
    return image;
}

export async function loadAssets(url: (path: string) => string = (path) => `/wb/${path}`): Promise<Assets> {
    const fonts = [
        new FontFace('Sora', `url(${url('fonts/Sora.woff2')})`, { weight: '100 800' }),
        new FontFace('Soulcraft', `url(${url('fonts/Soulcraft.woff')})`),
        new FontFace('Soulcraft Tight', `url(${url('fonts/Soulcraft.woff')})`, { stretch: '0%' }),
    ];
    fonts.forEach((font) => document.fonts.add(font));

    const entries = await Promise.all(
        Object.entries(IMAGES).map(async ([name, src]) => [name, await loadImage(url(src))] as const),
    );
    await Promise.all(fonts.map((font) => font.load()));

    const images = new Map(entries);
    const sounds = new Map(SOUNDS.map((name) => [name, new Audio(url(`audio/${name}.wav`))]));

    const assets: Assets = {
        muted: false,
        image(name) {
            const image = images.get(name);
            if (!image) throw new Error(`Missing kiosk asset: ${name}`);
            return image;
        },
        play(sound) {
            const audio = sounds.get(sound);
            if (assets.muted || !audio) return;
            audio.currentTime = 0;
            audio.play().catch(() => {});
        },
    };
    return assets;
}

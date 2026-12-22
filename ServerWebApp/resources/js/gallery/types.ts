export type GalleryPhoto = {
    url: string;
    filename: string;
};

export type GalleryReport = {
    number: string | null;
    venue: string;
    captured_at: string | null;
};

export type DamageDetails = {
    item_a: string;
    item_b: string;
    condition: string;
    repair: string;
    warranty: string;
    bright_side: string;
};

export type GalleryProps = {
    photos: GalleryPhoto[];
    roast: string[];
    report: GalleryReport;
    damage: DamageDetails | null;
    galleryUrl: string | null;
    previousUrl: string | null;
    nextUrl: string | null;
};

export const VIEWS = ['pair', 'before', 'after'] as const;

export type View = (typeof VIEWS)[number];

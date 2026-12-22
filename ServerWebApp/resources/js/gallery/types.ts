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

/** A guest recognized in this visit's photos; the thumbnail is a data: URL of their face. */
export type Person = {
    guest_id: number;
    thumbnail: string;
};

/** Where the page finds a guest's photos, by face or by selfie. Null on the demo page. */
export type FindYourselfLinks = {
    guestsUrl: string;
    selfieUrl: string;
};

export type FoundPhoto = {
    id: number;
    url: string;
    captured_at: string;
};

export type GalleryProps = {
    photos: GalleryPhoto[];
    people: Person[];
    findYourself: FindYourselfLinks | null;
    roast: string[];
    report: GalleryReport;
    damage: DamageDetails | null;
    galleryUrl: string | null;
    previousUrl: string | null;
    nextUrl: string | null;
};

export const VIEWS = ['pair', 'before', 'after'] as const;

export type View = (typeof VIEWS)[number];

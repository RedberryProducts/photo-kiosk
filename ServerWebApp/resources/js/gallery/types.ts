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
    /** The whole gallery, when the visit was opened from a search. */
    fullGalleryUrl: string | null;
    previousUrl: string | null;
    nextUrl: string | null;
    faces: FacesLinks | null;
    /** The guest whose visits the page was opened from. */
    guest: number | null;
};

export const VIEWS = ['pair', 'before', 'after'] as const;

export type View = (typeof VIEWS)[number];

/** A face's box as fractions of its photo's width and height. */
export type FaceMark = { x: number; y: number; w: number; h: number };

export type VisitCard = {
    number: string;
    time: string;
    url: string;
    before: string;
    after: string;
    roast: string[];
    markBefore: FaceMark | null;
    markAfter: FaceMark | null;
    /** Set in a list by guest when the guest is only in the candid photo. */
    candidOnly: boolean;
};

/** Where the visit page finds a guest's other visits; null while the event has face search off. */
export type FacesLinks = { guestsUrl: string; exclude: number };

/** What a guest's other visits answer. */
export type GuestVisits = { total: number; visits: VisitCard[]; url: string };

export const SHOTS = ['breakdown', 'coverup'] as const;

export type Shot = (typeof SHOTS)[number];

export type ListQuery = {
    view: Shot;
    hour: number | null;
    q: string;
    guest: number | null;
    until: number;
};

export type ListSearch = { kind: 'words'; q: string } | { kind: 'face'; guest: number; portrait: string };

export type PublicGalleryProps = {
    event: { name: string; slug: string; date: string };
    query: ListQuery;
    visits: VisitCard[];
    hours: number[];
    page: number;
    pages: number;
    total: number;
    search: ListSearch | null;
    links: { base: string; find: string; selfie: string | null; clear: string };
};

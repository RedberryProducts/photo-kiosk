export interface Kiosk {
    printing_disabled: boolean;
    id: number;
    name: string;
    created_at: string;
}

export interface AdminUser {
    id: number;
    name: string;
    email: string;
}

export interface EventRecord {
    id: number;
    name: string;
    starts_at: string;
    ends_at: string;
    face_search: boolean;
    is_main: boolean;
}

export interface Assignment {
    id: number;
    kiosk_id: number;
    event_id: number;
    assigned_at: string;
    expires_at: string;
    detached_at: string | null;
    kiosk?: Kiosk | null;
    event?: EventRecord | null;
}

export function eventStatus(event: EventRecord, now: string) {
    const at = Date.parse(now);
    if (at >= Date.parse(event.ends_at)) return 'Ended';
    if (at < Date.parse(event.starts_at)) return 'Upcoming';
    return 'Ongoing';
}

export function displayDate(value: string) {
    return new Intl.DateTimeFormat('en', {
        month: 'short',
        day: 'numeric',
        year: 'numeric',
        hour: 'numeric',
        minute: '2-digit',
    }).format(new Date(value));
}

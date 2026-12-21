export interface Kiosk {
    id: number;
    name: string;
    created_at: string;
    print_limit: number | null;
    print_warn_at: number;
    sms_phones: string[];
    printed_count: number;
}

/** Mirrors `Kiosk.PaperLow` in the Go models: the printed count has reached the warning point. */
export function paperLow(kiosk: Kiosk): boolean {
    return kiosk.print_limit !== null && kiosk.printed_count >= kiosk.print_limit - kiosk.print_warn_at;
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
}

export interface Assignment {
    id: number;
    kiosk_id: number;
    event_id: number;
    assigned_at: string;
    expires_at: string;
    detached_at: string | null;
    kiosk?: Kiosk;
    event?: EventRecord;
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

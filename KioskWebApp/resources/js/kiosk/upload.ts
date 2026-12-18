import type { Delivery, Leader, Leaderboard, LeaderboardPage } from './devices';

/**
 * Sends a turn's two photos through the kiosk's server to ServerWebApp and returns the ID of the one the leaderboard
 * counts: the posed photo, taken after the countdown. Returns null when the kiosk has no server configured, so the
 * booth can still run on its own; throws when the server didn't take the photos.
 */
export async function uploadTurn(delivery: Delivery, signal: AbortSignal): Promise<string[] | null> {
    const ids = [crypto.randomUUID(), crypto.randomUUID()];
    const form = new FormData();
    form.append('a', delivery.a, 'a.jpg');
    form.append('b', delivery.b, 'b.jpg');
    form.append('a_id', ids[0]);
    form.append('b_id', ids[1]);
    form.append('captured_at', new Date().toISOString());

    const response = await fetch('/api/photos', {
        method: 'POST',
        headers: { Accept: 'application/json' },
        body: form,
        signal,
    });
    if (response.status === 503) return null;
    if (!response.ok) throw new Error(`The photos weren't uploaded: ${response.status}`);
    return [ids[1]];
}

/**
 * A page of the event's leaderboard, with the places of the guests in the given photos, or null when the kiosk
 * can't get it.
 */
export async function fetchLeaderboard(
    photos: string[],
    { offset, limit }: LeaderboardPage,
    signal: AbortSignal,
): Promise<Leaderboard | null> {
    const query = new URLSearchParams({ photos: photos.join(','), offset: String(offset), limit: String(limit) });
    const response = await fetch(`/api/leaderboard?${query}`, { headers: { Accept: 'application/json' }, signal });
    if (!response.ok) return null;
    const body = (await response.json()) as { data: Leader[]; total: number; in_photos: Leader[]; waiting: number };
    return { guests: body.data, total: body.total, inPhotos: body.in_photos, waiting: body.waiting };
}

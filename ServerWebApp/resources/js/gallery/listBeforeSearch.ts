// The list a guest was on before searching, so ending the search takes them back to it: its hour, page, shot and
// scroll, as in the handoff's prototype. It lives for the tab, in sessionStorage.

const KEY = 'wb-list-before-search';

type Saved = { path: string; url: string; scroll: number };

const GALLERY = /^\/gallery\/[^/]+$/;

function searching(params: URLSearchParams): boolean {
    return params.has('q') || params.has('guest');
}

/**
 * Called as a search leads elsewhere. On a list, that list is kept, with where the page was. On a visit, the list the
 * visit was opened from (its "Full gallery" link) is kept instead. A list that is itself a search keeps the one
 * before it.
 */
export function rememberList(scroll: number, visitList: string | null = null): void {
    try {
        const onList = GALLERY.test(location.pathname);
        const list = onList ? new URL(location.href) : visitList ? new URL(visitList, location.origin) : null;
        if (list && searching(list.searchParams)) {
            return;
        }
        if (list && GALLERY.test(list.pathname)) {
            const saved: Saved = {
                path: list.pathname,
                url: list.pathname + list.search,
                scroll: onList ? scroll : 0,
            };
            sessionStorage.setItem(KEY, JSON.stringify(saved));
        } else {
            sessionStorage.removeItem(KEY);
        }
    } catch {
        // Storage may be blocked: ending the search then opens the whole gallery.
    }
}

/** The list to go back to from a search of the gallery at path, if one was remembered. */
export function listBeforeSearch(path: string): { url: string; scroll: number } | null {
    try {
        const saved = JSON.parse(sessionStorage.getItem(KEY) ?? 'null') as Saved | null;
        return saved && saved.path === path ? saved : null;
    } catch {
        return null;
    }
}

/** Once the guest is back on a list, the one remembered is spent. */
export function forgetList(): void {
    try {
        sessionStorage.removeItem(KEY);
    } catch {
        // Nothing was kept.
    }
}

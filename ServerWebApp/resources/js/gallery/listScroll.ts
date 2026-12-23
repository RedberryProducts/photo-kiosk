// Where a guest was on a list when they opened a visit, so "Back to results" (or "Full gallery") returns them to
// the same place, as in the handoff's prototype. It lives for the tab, in sessionStorage.

const KEY = 'wb-list-scroll';

type Saved = { url: string; scroll: number };

/** The same list whatever order its query names come in. */
function same(a: string, b: string): boolean {
    const normal = (url: string) => {
        const parsed = new URL(url, location.origin);
        parsed.searchParams.sort();
        return parsed.pathname + parsed.search;
    };

    return normal(a) === normal(b);
}

/**
 * Scrolls to y, again as the cards' images arrive and the page grows, for up to two seconds: unless the guest
 * scrolls, taps or types first.
 */
function settleAt(y: number): void {
    const inputs = ['wheel', 'touchstart', 'keydown', 'mousedown'] as const;
    let stopped = false;
    const stop = () => {
        stopped = true;
        inputs.forEach((name) => window.removeEventListener(name, stop));
    };
    inputs.forEach((name) => window.addEventListener(name, stop, { passive: true }));
    const started = performance.now();
    const step = () => {
        if (stopped) {
            return;
        }
        window.scrollTo(0, y);
        if (performance.now() - started < 2000) {
            window.setTimeout(step, 100);
        } else {
            stop();
        }
    };
    requestAnimationFrame(step);
}

/** Called as a card of the list at url opens. */
export function rememberScroll(url: string): void {
    try {
        sessionStorage.setItem(KEY, JSON.stringify({ url, scroll: window.scrollY } satisfies Saved));
    } catch {
        // Storage may be blocked: the list then opens at the top.
    }
}

/** On a list's arrival: back where the guest was, if they left this very list for a visit. */
export function restoreScroll(url: string): void {
    try {
        const saved = JSON.parse(sessionStorage.getItem(KEY) ?? 'null') as Saved | null;
        sessionStorage.removeItem(KEY);
        if (saved && same(saved.url, url)) {
            settleAt(saved.scroll);
        }
    } catch {
        // Nothing was kept.
    }
}

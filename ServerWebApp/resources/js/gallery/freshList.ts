// A guest who refreshes the gallery is back for a fresh look: the list loses its cutoff (`until`), so visits
// completed since it was opened show at the top. Moving around the list keeps the cutoff, so cards never jump.

/** How the browser loaded the page: its navigation entry's type and URL. */
export type PageLoad = { type: string; name: string };

/**
 * The list's address without its cutoff when this very list was reloaded with one, and null otherwise. A list
 * reached in the tab after another page was reloaded, by a link or Back, keeps its cutoff.
 */
export function freshListUrl(href: string, load: PageLoad | undefined): string | null {
    if (load?.type !== 'reload' || load.name !== href) {
        return null;
    }
    const url = new URL(href);
    if (!url.searchParams.has('until')) {
        return null;
    }
    url.searchParams.delete('until');

    return url.pathname + url.search;
}

let checked = false;

/** freshListUrl for this page load, the first time it's asked: later visits in the tab aren't reloads. */
export function freshListAfterReload(): string | null {
    if (checked) {
        return null;
    }
    checked = true;
    const [entry] = performance.getEntriesByType('navigation') as PerformanceNavigationTiming[];

    return freshListUrl(location.href, entry);
}

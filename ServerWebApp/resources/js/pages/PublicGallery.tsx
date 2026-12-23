import '../gallery/gallery.css';
import '../gallery/publicGallery.css';
import { Head, Link, router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { Finder, type FinderStart } from '../components/gallery/Finder';
import { VisitCardLink } from '../components/gallery/VisitCard';
import { Icon } from '../components/gallery/Icon';
import { forgetList, listBeforeSearch } from '../gallery/listBeforeSearch';
import { freshListAfterReload } from '../gallery/freshList';
import { rememberScroll, restoreScroll } from '../gallery/listScroll';
import sign from '../gallery/assets/sign.svg?url';
import { useNavigating } from '../gallery/useNavigating';
import { useConnectionLost } from '../gallery/useConnectionLost';
import { ConnectionLost } from '../components/gallery/ConnectionLost';
import { GalleryNotice } from '../components/gallery/GalleryNotice';
import ball from '../gallery/assets/ball.png';
import chip1 from '../gallery/assets/chip1.png';
import chip2 from '../gallery/assets/chip2.png';
import chip3 from '../gallery/assets/chip3.png';
import chip4 from '../gallery/assets/chip4.png';
import headline from '../gallery/assets/headline.svg?url';
import logo from '../gallery/assets/logo.svg?url';
import stack from '../gallery/assets/stack.svg?url';
import { GALLERY_COPY } from '../gallery/copy';
import { type ListQuery, type PublicGalleryProps, SHOTS, type Shot } from '../gallery/types';

const COPY = GALLERY_COPY.list;
const FIRST_VISIT_POLL_MS = 20_000;

export default function PublicGallery(props: PublicGalleryProps) {
    const { event, query, visits, hours, page, pages, total, search, links } = props;
    const [finding, setFinding] = useState<FinderStart | null>(null);
    // The shot and hour show the guest's choice at once, before the list for it arrives, and a choice made while
    // another is on its way keeps both.
    const [view, setView] = useState<Shot>(query.view);
    const [hour, setHour] = useState<number | null>(query.hour);
    // Back and Forward keep this page's state, so the choice follows the URL it lands on.
    const [fromUrl, setFromUrl] = useState({ view: query.view, hour: query.hour });
    if (query.view !== fromUrl.view || query.hour !== fromUrl.hour) {
        setFromUrl({ view: query.view, hour: query.hour });
        setView(query.view);
        setHour(query.hour);
    }
    const venue = `${event.name} \u00a0 / \u00a0 ${event.date}`;

    function visit(changes: Partial<ListQuery & { page: number }>, keep = false, onSuccess?: () => void) {
        router.get(listUrl(links.base, { ...query, view, hour, page: 1, ...changes }), undefined, {
            preserveScroll: keep,
            preserveState: keep,
            replace: keep,
            onSuccess,
        });
    }

    // The list's own address, with the server's cutoff: ending a search, or coming back from a visit, returns here.
    const here = listUrl(links.base, { ...query, view, page });
    useEffect(() => {
        const fresh = freshListAfterReload();
        if (fresh) {
            router.get(fresh, undefined, { preserveScroll: true, preserveState: true, replace: true });
            return;
        }
        restoreScroll(here);
    }, []); // eslint-disable-line react-hooks/exhaustive-deps

    // The "Lost the connection." screen shows the sign, which the list doesn't: fetched now, it's there offline.
    useEffect(() => {
        new Image().src = sign;
    }, []);

    // Back on a plain list, the list remembered before a search is spent.
    const plain = search === null;
    useEffect(() => {
        if (plain) {
            forgetList();
        }
    }, [plain]);

    const connection = useConnectionLost();
    const navigating = useNavigating();
    // Before the first visit, the gallery checks for it now and then, so waiting guests see it arrive. Once the event
    // is over, a gallery with nothing left has closed instead.
    const nothing = total === 0 && search === null && query.hour === null;
    const closed = nothing && event.ended;
    const waiting = nothing && !event.ended;
    const loading = useListLoading();
    useEffect(() => {
        // It waits while the connection is lost, so it can't bring back the page left behind.
        if (!waiting || connection.lost) {
            return;
        }
        const timer = window.setInterval(() => {
            if (document.visibilityState === 'visible' && !navigating.current) {
                router.get(links.base, view === 'coverup' ? { view } : {}, {
                    preserveScroll: true,
                    preserveState: true,
                    replace: true,
                    showProgress: false,
                    // A check in the background that can't get through, or gets an error page, just tries again later.
                    onNetworkError: () => false,
                    onHttpException: () => false,
                });
            }
        }, FIRST_VISIT_POLL_MS);

        return () => window.clearInterval(timer);
    }, [waiting, connection.lost, navigating, links.base, view]);

    function selectView(shot: Shot) {
        setView(shot);
        // With another hour still on its way, this is that hour's list, which is a new page like the hour's own.
        const hourPending = hour !== query.hour;
        visit({ view: shot, page: hourPending ? 1 : page }, !hourPending);
    }

    if (connection.lost) {
        return <ConnectionLost galleryUrl={links.base} venue={venue} connection={connection} />;
    }
    if (closed) {
        return (
            <GalleryNotice
                galleryUrl={null}
                venue={venue}
                title={COPY.closedTitle}
                message={COPY.closedMessage}
                header={false}
            />
        );
    }

    return (
        <div className="wb">
            <Head title={COPY.title}>
                <meta name="theme-color" content="#000000" />
                <meta name="robots" content="noindex,nofollow" />
            </Head>

            <main className="wb-main">
                <header className="wb-header wb-list-header">
                    <img className="wb-brand" src={logo} alt="Redberry" />
                    <span className="wb-venue">{venue}</span>
                    <button type="button" onClick={() => setFinding('search')}>
                        <Icon name="find" />
                        {COPY.findPhotos}
                    </button>
                </header>

                {search ? (
                    <SearchHeading
                        search={search}
                        total={total}
                        clearUrl={links.clear}
                        base={links.base}
                        onEdit={() => setFinding('search')}
                        onSelfie={links.selfie ? () => setFinding('selfie') : null}
                    />
                ) : (
                    <Hero />
                )}

                <div className="wb-bar">
                    <div className="wb-tabs" role="group" aria-label={COPY.shotGroup}>
                        {SHOTS.map((shot) => (
                            <button
                                key={shot}
                                type="button"
                                aria-pressed={view === shot}
                                onClick={() => selectView(shot)}
                            >
                                {COPY.shots[shot]}
                            </button>
                        ))}
                    </div>
                    <label className="wb-filter">
                        <Icon name="time" size={17} />
                        <span>{hour === null ? COPY.allNight : COPY.hour(hour)}</span>
                        <Icon name="down" size={16} />
                        <select
                            aria-label={COPY.hourLabel}
                            value={hour ?? ''}
                            onChange={(change) => {
                                const picked = change.target.value === '' ? null : Number(change.target.value);
                                setHour(picked);
                                visit({ hour: picked }, false, () =>
                                    // The new list keeps the keyboard on the hours, so arrows step through them.
                                    document.querySelector<HTMLSelectElement>('.wb-filter select')?.focus(),
                                );
                            }}
                        >
                            <option value="">{COPY.allNight}</option>
                            {hours.map((hour) => (
                                <option key={hour} value={hour}>
                                    {COPY.hourRange(hour)}
                                </option>
                            ))}
                        </select>
                    </label>
                </div>

                {loading ? (
                    <section className="wb-grid" aria-label={COPY.loading} aria-busy="true">
                        {Array.from({ length: visits.length || 4 }, (_, index) => (
                            <div key={index} aria-hidden="true">
                                <div className="wb-pic">
                                    <div className="wb-pending" />
                                </div>
                                <div className="wb-placeholder" />
                                <div className="wb-placeholder" />
                            </div>
                        ))}
                    </section>
                ) : visits.length > 0 ? (
                    <section
                        className={`wb-grid${search?.kind === 'face' ? ' wb-matches' : ''}`}
                        aria-label={COPY.photos}
                        onClick={(event) => {
                            if ((event.target as Element).closest('a.wb-card')) {
                                rememberScroll(here);
                            }
                        }}
                    >
                        {visits.map((card) => (
                            <VisitCardLink key={card.number} card={card} view={view} face={search?.kind === 'face'} />
                        ))}
                    </section>
                ) : (
                    <section className="wb-grid">
                        <div className="wb-empty">
                            <h2>{waiting ? COPY.emptyNightTitle : COPY.emptyTitle}</h2>
                            <p>{query.hour !== null ? COPY.emptyHour : waiting ? COPY.emptyNight : COPY.emptySearch}</p>
                            {query.hour !== null && (
                                <button
                                    type="button"
                                    className="wb-primary"
                                    onClick={() => {
                                        setHour(null);
                                        visit({ hour: null });
                                    }}
                                >
                                    {COPY.allNightButton}
                                </button>
                            )}
                        </div>
                    </section>
                )}

                {pages > 1 && !loading && (
                    <Pages page={page} pages={pages} url={(n) => listUrl(links.base, { ...query, view, page: n })} />
                )}

                <footer className="wb-footer">
                    <span>{venue}</span>
                </footer>
            </main>

            <Finder
                start={finding}
                // A search keeps the shot the guest is looking at.
                findUrl={view === 'coverup' ? `${links.find}?view=coverup` : links.find}
                selfieUrl={links.selfie}
                initial={search?.kind === 'words' ? search.q : ''}
                // With the server's cutoff, so going back to it later shows the same cards.
                listUrl={here}
                onClose={() => setFinding(null)}
            />
        </div>
    );
}

function Hero() {
    return (
        <section className="wb-hero">
            <h1>
                <img className="wb-one" src={headline} alt={COPY.headline} />
                <img className="wb-stack" src={stack} alt={COPY.headline} />
                <span className="wb-tag">{COPY.tag}</span>
            </h1>
            <img className="wb-ball" src={ball} alt="" />
            {[chip1, chip2, chip3, chip4].map((chip, index) => (
                <img key={chip} className={`wb-chip wb-c${index + 1}`} src={chip} alt="" />
            ))}
        </section>
    );
}

function SearchHeading({
    search,
    total,
    clearUrl,
    base,
    onEdit,
    onSelfie,
}: {
    search: NonNullable<PublicGalleryProps['search']>;
    total: number;
    clearUrl: string;
    base: string;
    onEdit: () => void;
    onSelfie: (() => void) | null;
}) {
    const face = search.kind === 'face';
    // A search's results take the focus, so a keyboard or screen reader starts from what was found.
    const heading = useRef<HTMLElement>(null);
    const found = search.kind === 'face' ? search.guest : search.q;
    useEffect(() => heading.current?.focus({ preventScroll: true }), [found]);
    // Ending the search goes back to the list the guest searched from, where they were on it.
    const [before] = useState(() => listBeforeSearch(base));

    return (
        <section className="wb-list-title" ref={heading} tabIndex={-1}>
            <div className="wb-row">
                <span className="wb-small">{COPY.visits(total)}</span>
                <Link
                    href={before?.url ?? clearUrl}
                    onSuccess={() => {
                        // After Inertia puts the new page at the top.
                        if (before) {
                            requestAnimationFrame(() => scrollTo(0, before.scroll));
                        }
                    }}
                >
                    {face ? COPY.endSearch : COPY.clearSearch}
                    <Icon name="close" size={16} />
                </Link>
            </div>
            {face ? (
                <div className="wb-face-bar">
                    {search.portrait && <img className="wb-round" src={search.portrait} alt="" />}
                    <div>
                        <h1>{COPY.matches}</h1>
                        {onSelfie && (
                            <button type="button" className="wb-text" onClick={onSelfie}>
                                {COPY.anotherSelfie}
                                <Icon name="next" size={15} />
                            </button>
                        )}
                    </div>
                </div>
            ) : (
                <>
                    <h1>“{search.q}”</h1>
                    <button type="button" className="wb-text" onClick={onEdit}>
                        {COPY.editSearch}
                        <Icon name="next" size={15} />
                    </button>
                </>
            )}
        </section>
    );
}

function Pages({ page, pages, url }: { page: number; pages: number; url: (page: number) => string }) {
    const start = Math.max(1, Math.min(page - 1, pages - 2));
    const numbers = [start, start + 1, start + 2].filter((n) => n <= pages);
    const step = (target: number, children: React.ReactNode, label: string) =>
        target < 1 || target > pages ? (
            <button type="button" disabled aria-label={label}>
                {children}
            </button>
        ) : (
            <Link href={url(target)} aria-label={label}>
                {children}
            </Link>
        );

    return (
        <nav className="wb-pages" aria-label={COPY.pages}>
            {step(
                page - 1,
                <>
                    <Icon name="prev" size={16} />
                    <span>{GALLERY_COPY.previous}</span>
                </>,
                COPY.previousPage,
            )}
            <div>
                {numbers.map((n) => (
                    <Link
                        key={n}
                        href={url(n)}
                        aria-label={COPY.page(n)}
                        aria-current={n === page ? 'page' : undefined}
                    >
                        {n}
                    </Link>
                ))}
            </div>
            {step(
                page + 1,
                <>
                    <span>{GALLERY_COPY.next}</span>
                    <Icon name="next" size={16} />
                </>,
                COPY.nextPage,
            )}
        </nav>
    );
}

/** The gallery's URL for a list, with the same query names as the server's gallerylist package. */
function listUrl(base: string, list: ListQuery & { page: number }): string {
    const params = new URLSearchParams();
    if (list.view === 'coverup') {
        params.set('view', 'coverup');
    }
    if (list.hour !== null) {
        params.set('hour', String(list.hour));
    }
    if (list.q) {
        params.set('q', list.q);
    }
    if (list.guest !== null) {
        params.set('guest', String(list.guest));
    }
    params.set('until', String(list.until));
    if (list.page > 1) {
        params.set('page', String(list.page));
    }

    return `${base}?${params}`;
}

/** Whether another page, hour or search of this list is on its way: its cards show as empty slots until it arrives. */
function useListLoading(): boolean {
    const [loading, setLoading] = useState(false);

    useEffect(() => {
        const offStart = router.on('start', (event) => {
            const { visit } = event.detail;
            if (visit.async || visit.url.pathname !== window.location.pathname) {
                return;
            }
            const now = new URLSearchParams(window.location.search);
            // Another shot swaps the thumbnails in place instead.
            if (['page', 'hour', 'q', 'guest'].some((name) => visit.url.searchParams.get(name) !== now.get(name))) {
                setLoading(true);
            }
        });
        const offFinish = router.on('finish', (event) => {
            if (!event.detail.visit.async) {
                setLoading(false);
            }
        });

        return () => {
            offStart();
            offFinish();
        };
    }, []);

    return loading;
}

import '../gallery/gallery.css';
import '../gallery/publicGallery.css';
import { Head, Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { FindPhotos } from '../components/gallery/FindPhotos';
import { Icon } from '../components/gallery/Icon';
import ball from '../gallery/assets/ball.png';
import chip1 from '../gallery/assets/chip1.png';
import chip2 from '../gallery/assets/chip2.png';
import chip3 from '../gallery/assets/chip3.png';
import chip4 from '../gallery/assets/chip4.png';
import headline from '../gallery/assets/headline.svg?url';
import logo from '../gallery/assets/logo.svg?url';
import stack from '../gallery/assets/stack.svg?url';
import { GALLERY_COPY } from '../gallery/copy';
import {
    type FaceMark,
    type ListQuery,
    type PublicGalleryProps,
    SHOTS,
    type Shot,
    type VisitCard,
} from '../gallery/types';

const COPY = GALLERY_COPY.list;

export default function PublicGallery(props: PublicGalleryProps) {
    const { event, query, visits, hours, page, pages, total, search, links } = props;
    const [finding, setFinding] = useState(false);
    const [view, setView] = useState<Shot>(query.view);
    const venue = `${event.name}  /  ${event.date}`;

    function visit(changes: Partial<ListQuery & { page: number }>, keep = false) {
        router.get(listUrl(links.base, { ...query, view, page: 1, ...changes }), undefined, {
            preserveScroll: keep,
            preserveState: keep,
            replace: keep,
        });
    }

    function selectView(shot: Shot) {
        setView(shot);
        visit({ view: shot, page }, true);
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
                    <button type="button" onClick={() => setFinding(true)}>
                        <Icon name="find" />
                        {COPY.findPhotos}
                    </button>
                </header>

                {search ? (
                    <SearchHeading
                        search={search}
                        total={total}
                        clearUrl={links.clear}
                        onEdit={() => setFinding(true)}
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
                        <span>{query.hour === null ? COPY.allNight : COPY.hour(query.hour)}</span>
                        <Icon name="down" size={16} />
                        <select
                            aria-label={COPY.hourLabel}
                            value={query.hour ?? ''}
                            onChange={(change) =>
                                visit({ hour: change.target.value === '' ? null : Number(change.target.value) })
                            }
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

                {visits.length > 0 ? (
                    <div className={`wb-grid${search?.kind === 'face' ? ' wb-matches' : ''}`} aria-label={COPY.photos}>
                        {visits.map((card) => (
                            <Card key={card.number} card={card} view={view} face={search?.kind === 'face'} />
                        ))}
                    </div>
                ) : (
                    <div className="wb-empty">
                        <h2>{COPY.emptyTitle}</h2>
                        <p>{query.hour === null ? COPY.emptyNight : COPY.emptyHour}</p>
                        {query.hour !== null && (
                            <button type="button" className="wb-primary" onClick={() => visit({ hour: null })}>
                                {COPY.allNightButton}
                            </button>
                        )}
                    </div>
                )}

                {pages > 1 && (
                    <Pages page={page} pages={pages} url={(n) => listUrl(links.base, { ...query, view, page: n })} />
                )}

                <footer className="wb-footer">
                    <span>{venue}</span>
                </footer>
            </main>

            <FindPhotos
                open={finding}
                findUrl={links.find}
                initial={search?.kind === 'words' ? search.q : ''}
                onClose={() => setFinding(false)}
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
    onEdit,
}: {
    search: NonNullable<PublicGalleryProps['search']>;
    total: number;
    clearUrl: string;
    onEdit: () => void;
}) {
    const face = search.kind === 'face';

    return (
        <section className="wb-list-title">
            <div className="wb-row">
                <span className="wb-small">{COPY.visits(total)}</span>
                <Link href={clearUrl}>
                    {face ? COPY.endSearch : COPY.clearSearch}
                    <Icon name="close" size={16} />
                </Link>
            </div>
            {face ? (
                <div className="wb-face-bar">
                    {search.portrait && <img className="wb-round" src={search.portrait} alt="" />}
                    <h1>{COPY.matches}</h1>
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

function Card({ card, view, face }: { card: VisitCard; view: Shot; face: boolean }) {
    const image = view === 'breakdown' ? card.before : card.after;
    const mark = view === 'breakdown' ? card.markBefore : card.markAfter;
    const [setup, ...rest] = card.roast;
    const punchline = rest.pop();

    return (
        <Link className="wb-card" href={card.url} aria-label={COPY.open(`#${card.number}`, card.time)}>
            <div className="wb-pic">
                <div className="wb-crop">
                    <img src={image} alt="" loading="lazy" />
                </div>
                {face && mark && <Mark mark={mark} />}
                {face && !mark && view === 'coverup' && card.markBefore && (
                    <span className="wb-where">{COPY.inBreakdown}</span>
                )}
            </div>
            <div className="wb-card-meta">
                <span className="wb-number">#{card.number}</span>
                <span className="wb-time">{card.time}</span>
                <Icon name="next" size={17} />
            </div>
            {setup && (
                <p className="wb-caption">
                    {[setup, ...rest].map((line, index) => (
                        <span key={index}>
                            {line}
                            <br />
                        </span>
                    ))}
                    {punchline && <b>{punchline}</b>}
                </p>
            )}
        </Link>
    );
}

function Mark({ mark }: { mark: FaceMark }) {
    const size = Math.max(mark.w, mark.h * (2 / 3)) * 1.5;

    return (
        <span
            className="wb-mark"
            aria-hidden="true"
            style={{
                left: `${(mark.x + mark.w / 2) * 100}%`,
                top: `${(mark.y + mark.h / 2) * 100}%`,
                width: `${size * 100}%`,
            }}
        />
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

import { useCallback, useEffect, useState } from 'react';

import { rememberList } from '../../gallery/listBeforeSearch';
import { GALLERY_COPY } from '../../gallery/copy';
import type { FacesLinks, GuestVisits, Person } from '../../gallery/types';
import { Icon } from './Icon';
import { VisitCardLink } from './VisitCard';

const COPY = GALLERY_COPY.faces;

type Found = { status: 'loading' } | { status: 'failed' } | { status: 'ready'; visits: GuestVisits };

/**
 * "Which one are you?": the faces of this visit, posed photo first. Picking one shows that guest's other visits.
 * A visit with one face, or one opened from a guest's visits, picks for them.
 */
export function WhichOneAreYou({
    people,
    links,
    guest,
    listUrl,
    onSelfie,
}: {
    people: Person[];
    links: FacesLinks;
    guest: number | null;
    /** The list this visit was opened from, which ending a search from here goes back to. */
    listUrl: string | null;
    onSelfie: () => void;
}) {
    const fixed = people.find((person) => person.guest_id === guest) ?? (people.length === 1 ? people[0] : null);
    const [chosen, setChosen] = useState<Person | null>(fixed);

    if (people.length === 0) {
        return (
            <section className="wb-extra" aria-label={COPY.region}>
                <p className="wb-empty-msg">
                    {GALLERY_COPY.selfie.noFaceHere}
                    <button type="button" onClick={onSelfie}>
                        {GALLERY_COPY.selfie.trySelfie}
                        <Icon name="next" />
                    </button>
                </p>
            </section>
        );
    }

    return (
        <section className="wb-extra" aria-label={COPY.region}>
            {!fixed && (
                <>
                    <h2>{COPY.title}</h2>
                    <p className="wb-note">{COPY.intro}</p>
                    <div className="wb-portraits">
                        {people.map((person, index) => (
                            <button
                                key={person.guest_id}
                                type="button"
                                className="wb-person"
                                aria-label={COPY.person(index, people.length)}
                                aria-pressed={chosen?.guest_id === person.guest_id}
                                onClick={() => setChosen(person)}
                            >
                                <img src={person.thumbnail} alt="" />
                            </button>
                        ))}
                    </div>
                </>
            )}
            <div aria-live="polite">
                {chosen && (
                    <MoreFromYourNight
                        key={chosen.guest_id}
                        person={chosen}
                        links={links}
                        listUrl={listUrl}
                        onSelfie={onSelfie}
                    />
                )}
            </div>
        </section>
    );
}

function MoreFromYourNight({
    person,
    links,
    listUrl,
    onSelfie,
}: {
    person: Person;
    links: FacesLinks;
    listUrl: string | null;
    onSelfie: () => void;
}) {
    const [found, setFound] = useState<Found>({ status: 'loading' });
    const load = useCallback(async () => {
        setFound({ status: 'loading' });
        try {
            const response = await fetch(`${links.guestsUrl}/${person.guest_id}/visits?exclude=${links.exclude}`, {
                headers: { Accept: 'application/json' },
            });
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}`);
            }
            setFound({ status: 'ready', visits: (await response.json()) as GuestVisits });
        } catch {
            setFound({ status: 'failed' });
        }
    }, [person.guest_id, links]);

    useEffect(() => {
        void load();
    }, [load]);

    const visits = found.status === 'ready' ? found.visits : null;

    return (
        <>
            <div className="wb-face-bar">
                <img className="wb-round" src={person.thumbnail} alt="" />
                <div>
                    <h2>{COPY.more}</h2>
                    {visits && visits.total > 0 && <span className="wb-small">{COPY.others(visits.total)}</span>}
                </div>
            </div>
            {found.status === 'loading' && (
                <div className="wb-empty-msg" role="status">
                    {COPY.loading}
                    <div className="wb-loader" />
                </div>
            )}
            {found.status === 'failed' && (
                <div className="wb-empty-msg">
                    {COPY.failed}
                    <button type="button" onClick={() => void load()}>
                        {COPY.tryAgain}
                    </button>
                </div>
            )}
            {visits && visits.total === 0 && (
                <div className="wb-empty-msg">
                    {COPY.none}
                    <button type="button" onClick={onSelfie}>
                        {GALLERY_COPY.finder.selfie}
                    </button>
                </div>
            )}
            {visits && visits.total > 0 && (
                <>
                    <div className="wb-related">
                        {visits.visits.map((card) => (
                            <VisitCardLink key={card.number} card={card} view="coverup" face />
                        ))}
                    </div>
                    {visits.total > visits.visits.length && (
                        <a
                            className="wb-secondary wb-see-all"
                            href={visits.url}
                            onClick={() => rememberList(0, listUrl)}
                        >
                            {COPY.seeAll(visits.total + 1)}
                            <Icon name="next" />
                        </a>
                    )}
                </>
            )}
        </>
    );
}

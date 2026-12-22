import { useRef } from 'react';

import { GALLERY_COPY } from '../../gallery/copy';
import type { FindYourselfLinks, Person } from '../../gallery/types';
import type { FindState } from '../../gallery/useFindYourself';
import { useFindYourself } from '../../gallery/useFindYourself';

const COPY = GALLERY_COPY.find;

type Props = {
    people: Person[];
    links: FindYourselfLinks;
};

export function FindYourself({ people, links }: Props) {
    const find = useFindYourself(links);
    const selfieInput = useRef<HTMLInputElement>(null);
    const busy = find.state.status === 'loading' || find.state.status === 'searching';

    return (
        <section className="wb-find" aria-labelledby="wb-find-title">
            <h2 id="wb-find-title">{COPY.title}</h2>

            {people.length > 0 && (
                <>
                    <p>{COPY.intro}</p>
                    <div className="wb-people">
                        {people.map((person, index) => (
                            <button
                                key={person.guest_id}
                                type="button"
                                aria-label={COPY.person(index)}
                                aria-pressed={find.choice?.kind === 'person' && find.choice.guestId === person.guest_id}
                                onClick={() => find.pickPerson(person.guest_id)}
                            >
                                <img src={person.thumbnail} alt="" />
                            </button>
                        ))}
                    </div>
                </>
            )}

            <p className="wb-note">{COPY.selfieHint}</p>
            <button
                type="button"
                className="wb-secondary wb-selfie"
                disabled={busy}
                onClick={() => selfieInput.current?.click()}
            >
                {COPY.selfie}
            </button>
            <input
                ref={selfieInput}
                className="wb-sr-only"
                type="file"
                accept="image/jpeg,image/png"
                capture="user"
                tabIndex={-1}
                aria-hidden="true"
                onChange={(event) => {
                    const file = event.currentTarget.files?.[0];
                    event.currentTarget.value = '';
                    if (file) {
                        find.searchSelfie(file);
                    }
                }}
            />

            <div className="wb-status" role="status">
                {message(find.state)}
            </div>

            {find.state.status === 'found' && (
                <ul className="wb-found">
                    {find.state.photos.map((photo) => (
                        <li key={photo.id}>
                            <a href={photo.url} target="_blank" rel="noreferrer">
                                <img src={photo.url} alt={COPY.photo} loading="lazy" />
                            </a>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}

function message(state: FindState) {
    switch (state.status) {
        case 'idle':
            return null;
        case 'loading':
            return COPY.loading;
        case 'searching':
            return COPY.searching;
        case 'found':
            return COPY.found(state.photos.length);
        case 'none':
            return COPY.none;
        case 'noFace':
            return COPY.noFace;
        case 'notFound':
            return COPY.notFound;
        case 'busy':
            return COPY.busy;
        case 'invalid':
            return COPY.invalid;
        case 'failed':
            return COPY.failed;
    }
}

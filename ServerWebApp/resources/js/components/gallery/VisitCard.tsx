import '../../gallery/publicGallery.css';
import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { GALLERY_COPY } from '../../gallery/copy';
import type { FaceMark, Shot, VisitCard } from '../../gallery/types';
import { Icon } from './Icon';

const COPY = GALLERY_COPY.list;

/** A visit's card. With face set, the card circles the guest the list is about, or says they're in the other shot. */
export function VisitCardLink({ card, view, face }: { card: VisitCard; view: Shot; face: boolean }) {
    const image = view === 'breakdown' ? card.before : card.after;
    const mark = view === 'breakdown' ? card.markBefore : card.markAfter;
    // Which photo failed, so switching the shot shows the other photo again.
    const [failedImage, setFailedImage] = useState<string | null>(null);
    const [tries, setTries] = useState(0);
    const failed = failedImage === image;
    const lines = [...card.roast];
    const punchline = lines.pop();

    return (
        <div className="wb-card-slot">
            <Link className="wb-card" href={card.url} aria-label={COPY.open(`#${card.number}`, card.time)}>
                <div className="wb-pic">
                    {!failed && (
                        <div className="wb-crop">
                            <img
                                src={tries > 0 ? `${image}&retry=${tries}` : image}
                                alt=""
                                loading="lazy"
                                onError={() => setFailedImage(image)}
                            />
                        </div>
                    )}
                    {face && view === 'coverup' && card.candidOnly ? (
                        <span className="wb-where">{COPY.inBreakdown}</span>
                    ) : (
                        face && mark && !failed && <Mark mark={mark} />
                    )}
                </div>
                <div className="wb-card-meta">
                    <span className="wb-number">#{card.number}</span>
                    <span className="wb-time">{card.time}</span>
                    <Icon name="next" size={17} />
                </div>
                {punchline && (
                    <p className="wb-caption">
                        {lines.map((line, index) => (
                            <span key={index}>
                                {line}
                                <br />
                            </span>
                        ))}
                        <b>{punchline}</b>
                    </p>
                )}
            </Link>
            {failed && (
                // Over the photo, but outside the link: a button can't sit inside one.
                <div className="wb-failed">
                    {COPY.photoUnavailable}
                    <button
                        type="button"
                        onClick={() => {
                            setFailedImage(null);
                            setTries((n) => n + 1);
                        }}
                    >
                        {COPY.retry}
                    </button>
                </div>
            )}
        </div>
    );
}

function Mark({ mark }: { mark: FaceMark }) {
    // The photos are 3:2, so a face's height counts for two thirds of the card's width. The ring hugs the head: a
    // little wider than the face the detector found, which leaves out the hair.
    const size = Math.max(mark.w, mark.h * (2 / 3)) * 1.25;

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

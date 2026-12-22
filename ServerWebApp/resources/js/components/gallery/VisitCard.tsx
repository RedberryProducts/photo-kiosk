import '../../gallery/publicGallery.css';
import { Link } from '@inertiajs/react';

import { GALLERY_COPY } from '../../gallery/copy';
import type { FaceMark, Shot, VisitCard } from '../../gallery/types';
import { Icon } from './Icon';

const COPY = GALLERY_COPY.list;

/** A visit's card. With face set, the card circles the guest the list is about, or says they're in the other shot. */
export function VisitCardLink({ card, view, face }: { card: VisitCard; view: Shot; face: boolean }) {
    const image = view === 'breakdown' ? card.before : card.after;
    const mark = view === 'breakdown' ? card.markBefore : card.markAfter;
    const lines = [...card.roast];
    const punchline = lines.pop();

    return (
        <Link className="wb-card" href={card.url} aria-label={COPY.open(`#${card.number}`, card.time)}>
            <div className="wb-pic">
                <div className="wb-crop">
                    <img src={image} alt="" loading="lazy" />
                </div>
                {face && view === 'coverup' && card.candidOnly ? (
                    <span className="wb-where">{COPY.inBreakdown}</span>
                ) : (
                    face && mark && <Mark mark={mark} />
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
    );
}

function Mark({ mark }: { mark: FaceMark }) {
    // The photos are 3:2, so a face's height counts for two thirds of the card's width.
    const size = Math.max(mark.w, mark.h * (2 / 3)) * 1.6;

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

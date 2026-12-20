import ball from './ball.png?url';
import logo from './redberry.svg?url';
import './events.css';
import { Head } from '@inertiajs/react';
import { ArrowLeft, ArrowUpRight, ChevronLeft, ChevronRight, X } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

type EventInfo = { id: number; name: string; starts_at: string; ends_at: string };
type Photo = { id: number; url: string; captured_at: string };
type Page = { id: number; photos: Photo[]; next_page_url: string };

const day = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeZone: 'Asia/Tbilisi' });
const button =
    'inline-flex min-h-12 items-center justify-center gap-2 rounded-full border border-white/30 px-5 font-semibold hover:bg-white/10 disabled:opacity-35';

export default function Index({ events }: { events: EventInfo[] | null }) {
    const [selected, select] = useState<EventInfo | null>(null);
    return (
        <main className="event-gallery min-h-dvh bg-[#101010] text-white">
            <Head title={selected?.name ?? 'Event galleries'} />
            <div className="mx-auto max-w-6xl px-5 pb-16 sm:px-10">
                <header className="flex items-center justify-between gap-3 border-b border-white/20 py-6 text-sm font-bold tracking-widest text-[#f8e655]">
                    <img src={logo} alt="Redberry" width="110" height="19" />{' '}
                    <span className="text-xs">PHOTO KIOSK</span>
                </header>
                {selected ? (
                    <div className="pt-8">
                        <Gallery event={selected} back={() => select(null)} />
                    </div>
                ) : (
                    <>
                        <section className="relative isolate flex min-h-56 items-center overflow-hidden py-12 sm:min-h-80">
                            <img
                                src={ball}
                                alt=""
                                className="absolute -top-12 right-0 -z-10 h-[115%] origin-top -rotate-12 object-contain sm:right-[8%]"
                            />
                            <h1 className="text-[clamp(2.25rem,8vw,6rem)] leading-[0.98] font-extrabold tracking-tighter uppercase">
                                Event
                                <br />
                                <span className="text-[#f8e655]">Galleries</span>
                            </h1>
                        </section>
                        {!events?.length && <p className="border-t border-white/20 py-8">No events yet.</p>}
                        <div className="grid gap-4 lg:grid-cols-2">
                            {events?.map((event) => {
                                const date = new Date(event.starts_at);
                                const parts = day.formatToParts(date);
                                return (
                                    <button
                                        key={event.id}
                                        onClick={() => select(event)}
                                        className="event-ticket group flex min-h-32 items-stretch rounded-xl bg-[#f8e655] text-left text-black transition-colors hover:bg-white focus-visible:bg-white focus-visible:ring-4 focus-visible:ring-black focus-visible:ring-inset"
                                    >
                                        <span className="flex w-24 shrink-0 flex-col items-center justify-center border-r-2 border-dashed border-black/30">
                                            <span className="text-4xl font-extrabold">
                                                {parts.find((part) => part.type === 'day')?.value}
                                            </span>
                                            <span className="text-sm font-bold tracking-widest uppercase">
                                                {parts.find((part) => part.type === 'month')?.value}
                                            </span>
                                        </span>
                                        <span className="flex min-w-0 flex-1 flex-col justify-center gap-1 p-4 sm:p-6">
                                            <span className="font-mono text-xs tracking-widest">
                                                {parts.find((part) => part.type === 'year')?.value}
                                            </span>
                                            <span className="text-xl leading-tight font-bold wrap-anywhere sm:text-2xl">
                                                {event.name}
                                            </span>
                                        </span>
                                        <ArrowUpRight
                                            className="mr-4 size-7 shrink-0 self-center motion-safe:transition-transform group-hover:rotate-45"
                                            aria-hidden
                                        />
                                    </button>
                                );
                            })}
                        </div>
                    </>
                )}
            </div>
        </main>
    );
}

function Gallery({ event, back }: { event: EventInfo; back: () => void }) {
    const first = '/events/' + event.id;
    const [photos, setPhotos] = useState<Photo[]>([]);
    const [next, setNext] = useState(first);
    const [busy, setBusy] = useState(true);
    const [failed, setFailed] = useState(false);
    const [active, setActive] = useState(0);
    const dialog = useRef<HTMLDialogElement>(null);
    const touch = useRef(0);
    const request = useRef<AbortController | null>(null);

    async function load(path: string) {
        if (!path || request.current) return;
        const controller = new AbortController();
        request.current = controller;
        setBusy(true);
        setFailed(false);
        try {
            const response = await fetch(path, { signal: controller.signal, headers: { Accept: 'application/json' } });
            if (!response.ok) throw new Error('Gallery unavailable');
            const page: Page = await response.json();
            if (page.id !== event.id || !Array.isArray(page.photos)) throw new Error('Unexpected gallery');
            if (controller.signal.aborted) return;
            setPhotos((previous) => [...previous, ...page.photos]);
            setNext(page.next_page_url);
        } catch {
            if (!controller.signal.aborted) setFailed(true);
        } finally {
            if (!controller.signal.aborted) {
                request.current = null;
                setBusy(false);
            }
        }
    }

    useEffect(() => {
        void load(first);
        return () => {
            request.current?.abort();
            request.current = null;
        };
    }, [first]);

    function move(step: number) {
        const index = active + step;
        if (index >= 0 && index < photos.length) setActive(index);
    }
    const current = photos[active];
    const more = next && (
        <button className={button} disabled={busy} onClick={() => void load(next)}>
            {busy ? 'Loading…' : failed ? 'Retry' : 'Load more'}
        </button>
    );

    return (
        <>
            <button className={button} onClick={back}>
                <ArrowLeft size={18} />
                All events
            </button>
            <h1 className="mt-8 text-4xl font-bold wrap-anywhere sm:text-6xl">{event.name}</h1>
            <p className="mt-3 mb-8 text-white/70">
                {day.formatRange(new Date(event.starts_at), new Date(event.ends_at))}
            </p>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4">
                {photos.map((photo, i) => (
                    <button
                        key={photo.id}
                        className="aspect-square overflow-hidden rounded-xl bg-white/10 hover:ring-2 hover:ring-[#f8e655]"
                        onClick={() => {
                            setActive(i);
                            dialog.current?.showModal();
                        }}
                    >
                        <img
                            src={photo.url}
                            loading="lazy"
                            className="size-full object-cover"
                            alt={event.name + ' photo ' + (i + 1)}
                        />
                    </button>
                ))}
            </div>
            <div className="mt-8 text-center" aria-live="polite">
                {failed && <p>Could not load photos.</p>}
                {!busy && !failed && !photos.length && <p>No photos yet.</p>}
                {more}
            </div>
            <dialog
                ref={dialog}
                aria-label={event.name}
                className="m-auto w-full max-w-5xl bg-transparent p-3 text-white backdrop:bg-black/95"
                onKeyDown={(e) => {
                    if (e.key === 'ArrowRight') move(1);
                    if (e.key === 'ArrowLeft') move(-1);
                }}
            >
                {current && (
                    <>
                        <div className="flex items-center justify-between py-2">
                            <span aria-live="polite">
                                {active + 1} / {photos.length}
                                {next ? '+' : ''}
                            </span>
                            <button aria-label="Close" className={button} onClick={() => dialog.current?.close()}>
                                <X />
                            </button>
                        </div>
                        <img
                            className="h-[68dvh] w-full touch-pan-y object-contain"
                            src={current.url}
                            alt={event.name + ' photo ' + (active + 1)}
                            onTouchStart={(e) => {
                                touch.current = e.touches[0].clientX;
                            }}
                            onTouchEnd={(e) => {
                                const delta = touch.current - e.changedTouches[0].clientX;
                                if (Math.abs(delta) > 50) move(Math.sign(delta));
                            }}
                        />
                        <div className="mt-3 flex items-center justify-center gap-4">
                            <button
                                aria-label="Previous photo"
                                className={button}
                                disabled={!active}
                                onClick={() => move(-1)}
                            >
                                <ChevronLeft />
                            </button>
                            {active === photos.length - 1 && next ? (
                                more
                            ) : (
                                <button
                                    aria-label="Next photo"
                                    className={button}
                                    disabled={active === photos.length - 1}
                                    onClick={() => move(1)}
                                >
                                    <ChevronRight />
                                </button>
                            )}
                        </div>
                    </>
                )}
            </dialog>
        </>
    );
}

import ball from './ball.png?url';
import logo from './redberry.svg?url';
import './events.css';
import { Head, Link } from '@inertiajs/react';
import { ArrowUpRight } from 'lucide-react';

type EventInfo = { id: number; name: string; slug: string; starts_at: string };

const day = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeZone: 'Asia/Tbilisi' });

export default function Index({ events }: { events: EventInfo[] | null }) {
    return (
        <main className="event-gallery min-h-dvh bg-[#101010] text-white">
            <Head title="Event galleries" />
            <div className="mx-auto max-w-6xl px-5 pb-16 sm:px-10">
                <header className="flex items-center justify-between gap-3 border-b border-white/20 py-6 text-sm font-bold tracking-widest text-[#f8e655]">
                    <img src={logo} alt="Redberry" width="110" height="19" />{' '}
                    <span className="text-xs">PHOTO KIOSK</span>
                </header>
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
                            <Link
                                key={event.id}
                                href={`/gallery/${encodeURIComponent(event.slug)}`}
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
                            </Link>
                        );
                    })}
                </div>
            </div>
        </main>
    );
}

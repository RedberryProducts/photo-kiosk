export function PanelSection({ title, children }: { title: string; children: React.ReactNode }) {
    return (
        <section>
            <h2 className="mb-1.5 text-[11px] tracking-widest text-[#c7c6b8] uppercase">{title}</h2>
            <div className="flex flex-wrap gap-1.5">{children}</div>
        </section>
    );
}

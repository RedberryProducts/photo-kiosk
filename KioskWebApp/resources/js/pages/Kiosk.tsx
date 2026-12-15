import { Stage } from '@/kiosk/components/Stage';

interface Props {
    party: {
        tagline: string;
        photoCaption: string;
    };
}

export default function Kiosk({ party }: Props) {
    return (
        <Stage>
            <div className="absolute inset-0 bg-tape">
                <span className="absolute bottom-10 left-[72px] font-type text-[17px] text-ink">{party.tagline}</span>
            </div>
        </Stage>
    );
}

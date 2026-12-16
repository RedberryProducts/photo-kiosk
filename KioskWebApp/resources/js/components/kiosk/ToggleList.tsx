import type { Toggle } from '@/hooks/useFlowControls';

import { PanelButton } from './PanelButton';

export function ToggleList({ toggles }: { toggles: Toggle[] }) {
    return toggles.map(({ label, on, flip }) => (
        <PanelButton key={label} pressed={on} onClick={flip}>
            {label}
        </PanelButton>
    ));
}

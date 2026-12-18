export type SetupStatus = 'ready' | 'unregistered' | 'unconfigured' | 'offline';

export interface KioskSetup {
    status: SetupStatus;
    kiosk_id?: number;
}

export function isBlocked(setup: KioskSetup) {
    return setup.status !== 'ready';
}

export type Screen =
    | 'idle'
    | 'run'
    | 'prep'
    | 'print'
    | 'pickup'
    | 'board'
    | 'qr'
    | 'queued'
    | 'fail'
    | 'retry'
    | 'cleared'
    | 'service';

export type FlowState =
    | { screen: 'idle' | 'cleared' | 'service' }
    | { screen: 'run' | 'prep' | 'retry'; session: number; retried: boolean }
    | { screen: 'fail'; session: number; retried: boolean; retry: boolean }
    | { screen: 'print' | 'pickup' | 'board' | 'qr' | 'queued'; session: number };

export type FlowEvent =
    | { type: 'start'; session: number }
    | { type: 'discard' }
    | { type: 'done' }
    | { type: 'portraitTaken'; session: number }
    | { type: 'captureFailed'; session: number }
    | { type: 'galleryFailed'; session: number }
    | { type: 'printerOffline'; session: number }
    | { type: 'printAccepted'; session: number }
    | { type: 'printDelivered'; session: number }
    | { type: 'showBoard'; session: number }
    | { type: 'timeout' }
    | { type: 'service'; on: boolean }
    | { type: 'reset' };

export const initialFlow: FlowState = { screen: 'idle' };

const IDLE: FlowState = initialFlow;

export function sessionOf(state: FlowState): number | null {
    return 'session' in state ? state.session : null;
}

function isFromEndedSession(state: FlowState, event: FlowEvent) {
    return 'session' in event && event.type !== 'start' && event.session !== sessionOf(state);
}

export function flow(state: FlowState, event: FlowEvent): FlowState {
    if (isFromEndedSession(state, event)) return state;

    switch (event.type) {
        case 'reset':
            return IDLE;
        case 'service':
            if (event.on) return { screen: 'service' };
            return state.screen === 'service' ? IDLE : state;
        case 'start':
            return state.screen === 'idle' ? { screen: 'run', session: event.session, retried: false } : state;
    }

    switch (state.screen) {
        case 'run':
        case 'prep':
            switch (event.type) {
                case 'discard':
                    return { screen: 'cleared' };
                case 'portraitTaken':
                    return state.screen === 'run' ? { ...state, screen: 'prep' } : state;
                case 'captureFailed':
                    return { screen: 'fail', session: state.session, retried: state.retried, retry: !state.retried };
                case 'galleryFailed':
                    return { screen: 'queued', session: state.session };
                case 'printerOffline':
                    return { screen: 'qr', session: state.session };
                case 'printAccepted':
                    return { screen: 'print', session: state.session };
            }
            return state;
        case 'fail':
            if (event.type !== 'timeout') return state;
            return state.retry ? { screen: 'retry', session: state.session, retried: true } : IDLE;
        case 'retry':
            return event.type === 'timeout' ? { screen: 'run', session: state.session, retried: true } : state;
        case 'print':
            return event.type === 'printDelivered' ? { screen: 'pickup', session: state.session } : state;
        case 'pickup':
            if (event.type === 'showBoard') return { screen: 'board', session: state.session };
            return event.type === 'timeout' ? IDLE : state;
        case 'qr':
        case 'board':
            return event.type === 'done' || event.type === 'timeout' ? IDLE : state;
        case 'queued':
        case 'cleared':
            return event.type === 'timeout' ? IDLE : state;
        case 'idle':
        case 'service':
            return state;
    }
}

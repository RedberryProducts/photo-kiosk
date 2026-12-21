import type { Screen } from './flow';

const FAILURE_SCREENS: Screen[] = ['queued', 'fail', 'qr'];

export function failureText(error: unknown): string {
    if (error instanceof Error) return `${error.name}: ${error.message}`;
    return String(error);
}

export async function responseFailure(response: Response, action: string): Promise<Error> {
    const body = (await response.json().catch(() => ({}))) as { message?: unknown; error?: unknown };
    const reason = [body.message, body.error].filter((part) => typeof part === 'string' && part !== '').join(' ');
    return new Error(`${action} failed with ${response.status}${reason ? `: ${reason}` : ''}`);
}

export function showsFailure(screen: Screen): boolean {
    return FAILURE_SCREENS.includes(screen);
}

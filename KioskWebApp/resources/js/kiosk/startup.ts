export type StartupStep = 'assets' | 'camera' | 'engine';

export type StartupProblem = 'denied' | 'busy' | 'missing' | 'insecure' | 'camera' | 'assets' | 'unknown';

const CAMERA_ERRORS: Record<string, StartupProblem> = {
    NotAllowedError: 'denied',
    SecurityError: 'denied',
    NotReadableError: 'busy',
    AbortError: 'busy',
    NotFoundError: 'missing',
    OverconstrainedError: 'missing',
};

export function startupProblem(step: StartupStep, error: unknown, secure = isSecureContext): StartupProblem {
    if (step === 'assets') return 'assets';
    if (step === 'engine') return 'unknown';
    if (!secure) return 'insecure';
    const name = error instanceof Error ? error.name : '';
    return CAMERA_ERRORS[name] ?? 'camera';
}

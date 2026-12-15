import { Component, type ReactNode } from 'react';

interface Props {
    fallback: (reset: () => void) => ReactNode;
    children: ReactNode;
}

// The kiosk has no keyboard and no reload button, so a render error must fall back to a usable screen.
export class ErrorBoundary extends Component<Props, { failed: boolean }> {
    state = { failed: false };

    static getDerivedStateFromError() {
        return { failed: true };
    }

    reset = () => this.setState({ failed: false });

    render() {
        return this.state.failed ? this.props.fallback(this.reset) : this.props.children;
    }
}

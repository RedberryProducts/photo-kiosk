import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { configureEcho } from '@laravel/echo-react';

if (import.meta.env.VITE_REVERB_APP_KEY) {
    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
        authEndpoint: '/api/kiosk/subscription',
    });
}

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F8E655',
    },
});

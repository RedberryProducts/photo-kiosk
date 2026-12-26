import { fileURLToPath } from 'node:url';
import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { loadEnv } from 'vite';
import { defineConfig, lazyPlugins } from 'vite-plus';

const { APP_URL, SERVER_HOST } = loadEnv('development', process.cwd(), ['APP_URL', 'SERVER_HOST']);

export default defineConfig({
    resolve: {
        alias: { '@': fileURLToPath(new URL('./resources/js', import.meta.url)) },
    },
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
    ]),
    server: {
        host: SERVER_HOST || 'localhost',
        hmr: { host: new URL(APP_URL || 'http://localhost').hostname },
        port: 5174,
        strictPort: true,
        watch: { ignored: ['**/storage/**'] },
    },
});

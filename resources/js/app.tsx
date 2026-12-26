import '../css/app.css';
import './bootstrap';

import { createInertiaApp } from '@inertiajs/react';
import { resolvePageComponent } from 'laravel-vite-plugin/inertia-helpers';
import { createRoot, hydrateRoot } from 'react-dom/client';
import type { ComponentType } from 'react';

const appName = (import.meta.env.VITE_APP_NAME as string | undefined) ?? 'Laravel';

void createInertiaApp({
    title: (title) => `${title} - ${appName}`,
    resolve: (name) =>
        // @inertiajs/react v3's ComponentResolver type omits `Promise<{ default: T }>`
        // even though its runtime (resolveComponent in dist/index.js) explicitly
        // unwraps `.default` — verified against the shipped dist. Safe, narrow cast.
        resolvePageComponent(
            `./Pages/${name}.tsx`,
            import.meta.glob<{ default: ComponentType }>('./Pages/**/*.tsx'),
        ) as unknown as Promise<ComponentType>,
    setup({ el, App, props }) {
        if (import.meta.env.SSR) {
            hydrateRoot(el, <App {...props} />);
            return;
        }

        createRoot(el).render(<App {...props} />);
    },
    progress: {
        color: '#4B5563',
    },
});

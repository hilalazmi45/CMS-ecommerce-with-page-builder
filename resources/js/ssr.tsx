import { createInertiaApp } from '@inertiajs/react';
import createServer from '@inertiajs/react/server';
import { resolvePageComponent } from 'laravel-vite-plugin/inertia-helpers';
import ReactDOMServer from 'react-dom/server';
import { RouteName } from 'ziggy-js';
import { route } from '../../vendor/tightenco/ziggy';
import type { ComponentType } from 'react';

const appName = (import.meta.env.VITE_APP_NAME as string | undefined) ?? 'Laravel';

// Without this, one visitor's aborted request stops the whole SSR process.
process.on('unhandledRejection', (error) => console.error('SSR request failed:', error));

createServer((page) =>
    createInertiaApp({
        page,
        render: ReactDOMServer.renderToString,
        // Inertia prints <title> children unescaped on the server.
        title: (title) => `${title.replace(/</g, '&lt;')} - ${appName}`,
        resolve: (name) =>
            // @inertiajs/react v3's ComponentResolver type omits `Promise<{ default: T }>`
            // even though its runtime (resolveComponent in dist/index.js) explicitly
            // unwraps `.default` — verified against the shipped dist. Safe, narrow cast.
            resolvePageComponent(
                `./Pages/${name}.tsx`,
                import.meta.glob<{ default: ComponentType }>('./Pages/**/*.tsx'),
            ) as unknown as Promise<ComponentType>,
        setup: ({ App, props }) => {
            /* eslint-disable */
            // `global.route<RouteName>` (an instantiation-expression assignment
            // target) is Ziggy's documented SSR idiom, but Vite 8's Rolldown/oxc
            // transform rejects it as an invalid assignment LHS. Drop the inline
            // generic — @ts-expect-error already covers the untyped `global.route`.
            // @ts-expect-error
            global.route = (name: RouteName, params, absolute) =>
                route(name, params as any, absolute, {
                    ...page.props.ziggy,
                    location: new URL(page.props.ziggy.location),
                });
            /* eslint-enable */

            return <App {...props} />;
        },
    }),
    // The default is 0.0.0.0, which exposes render and shutdown to the network.
    { host: '127.0.0.1' },
);

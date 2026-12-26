import { defineConfig } from 'vite';
import laravel from 'laravel-vite-plugin';
import react from '@vitejs/plugin-react';
import tailwindcss from '@tailwindcss/vite';
import path from 'node:path';

export default defineConfig({
    plugins: [
        laravel({
            input: 'resources/js/app.tsx',
            ssr: 'resources/js/ssr.tsx',
            refresh: true,
        }),
        react(),
        tailwindcss(),
    ],
    resolve: {
        alias: {
            '@': path.resolve(__dirname, './resources/js'),
        },
    },
    build: {
        rollupOptions: {
            output: {
                /**
                 * D5 — Manual chunk splitting.
                 *
                 * Goals:
                 * - Heavy admin builder editor (dnd-kit, editor panels) must NOT
                 *   land in the storefront entry bundle.
                 * - Core framework packages are split into stable vendor chunks so
                 *   they can be cached independently across deploys.
                 *
                 * Uses Rolldown's native `advancedChunks.groups` (regex `test`
                 * matched against each module's absolute id) instead of the
                 * legacy Rollup-style `manualChunks` function — under Vite 8's
                 * Rolldown-powered build, a plain manualChunks function was
                 * confirmed (by inspecting the actual build output) to silently
                 * fail to produce separate vendor chunks for modules only
                 * reachable via dynamic import (i.e. every Page component here).
                 * Groups are matched in order; first match wins.
                 */
                advancedChunks: {
                    groups: [
                        { name: 'vendor-react', test: /node_modules[\\/]react(-dom)?[\\/]/ },
                        { name: 'vendor-inertia', test: /node_modules[\\/]@inertiajs[\\/]react[\\/]/ },
                        { name: 'vendor-dnd', test: /node_modules[\\/]@dnd-kit[\\/]/ },
                        { name: 'builder-editor', test: /\/resources\/js\/Pages\/Admin\/PageBuilder\// },
                        { name: 'storefront-renderer', test: /\/resources\/js\/pageBuilder\/render\// },
                    ],
                },
            },
        },
    },
});

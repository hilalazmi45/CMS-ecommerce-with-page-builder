/**
 * useCtaBarVisibility — shows a mobile sticky call-to-action bar once the
 * inline CTA buttons have scrolled out of view.
 *
 * Mirrors the sentinel + IntersectionObserver pattern used by
 * `useStickyHeader`, but returns a boolean instead of toggling a CSS class so
 * the caller can conditionally render the bar in React.
 *
 * SSR-safe: IntersectionObserver is only created inside a useEffect
 * (client-only); `showBar` starts `false` so the server render and first
 * client render match (no hydration mismatch) and only flips after mount.
 *
 * Usage:
 *   const { sentinelRef, showBar } = useCtaBarVisibility();
 *   <div>...inline CTA buttons...</div>
 *   <div ref={sentinelRef} aria-hidden="true" />
 *   {showBar && <div className="fixed inset-x-0 bottom-0 md:hidden">...</div>}
 */

import { useEffect, useRef, useState } from 'react';

export interface CtaBarVisibility {
    sentinelRef: React.RefObject<HTMLDivElement | null>;
    showBar: boolean;
}

export function useCtaBarVisibility(): CtaBarVisibility {
    const sentinelRef = useRef<HTMLDivElement | null>(null);
    const [showBar, setShowBar] = useState(false);

    useEffect(() => {
        // Guard: IntersectionObserver is browser-only.
        if (typeof IntersectionObserver === 'undefined') return;

        const sentinel = sentinelRef.current;
        if (!sentinel) return;

        const observer = new IntersectionObserver(
            ([entry]) => {
                if (!entry) return;
                setShowBar(!entry.isIntersecting);
            },
            {
                threshold: 0,
                rootMargin: '0px',
            },
        );

        observer.observe(sentinel);
        return () => observer.disconnect();
    }, []);

    return { sentinelRef, showBar };
}

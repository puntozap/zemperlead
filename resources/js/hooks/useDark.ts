import { useSyncExternalStore } from 'react';

function subscribe(notify: () => void) {
    const observer = new MutationObserver(notify);
    observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] });

    return () => observer.disconnect();
}

/** Whether the page is in dark mode. Every component that asks sees a change at once, wherever it was made. */
export function useDark() {
    return useSyncExternalStore(
        subscribe,
        () => document.documentElement.classList.contains('dark'),
        () => true,
    );
}

import { useEffect, useState } from 'react';

/** State that survives reloads: in localStorage, or in sessionStorage to last only while the tab is open. */
export function useStored<T>(key: string, initial: () => T, scope: 'local' | 'session' = 'local') {
    const store = () => (scope === 'local' ? window.localStorage : window.sessionStorage);

    const [value, setValue] = useState<T>(() => {
        try {
            const raw = store().getItem(key);

            return raw === null ? initial() : (JSON.parse(raw) as T);
        } catch {
            return initial();
        }
    });

    useEffect(() => {
        try {
            store().setItem(key, JSON.stringify(value));
        } catch {
            // Storage can be full or blocked; the state still works for this visit.
        }
    }, [key, value]);

    return [value, setValue] as const;
}

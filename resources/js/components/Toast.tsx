import { usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { useBusy } from './Busy';
import Icon from './Icon';

const VISIBLE_MS = 5000;

/** The confirmation a save leaves behind (the page's flashed "toast"), shown for a few seconds. */
export default function Toast() {
    const { toast } = usePage().flash;
    const message = typeof toast === 'string' ? toast : null;
    const [shown, setShown] = useState<string | null>(null);
    const waiting = useBusy() !== null;

    // The confirmation of a change that restarts the server starts counting when the "Configurando…" screen goes.
    useEffect(() => {
        if (!message || waiting) return;

        setShown(message);
        const timer = window.setTimeout(() => setShown(null), VISIBLE_MS);

        return () => window.clearTimeout(timer);
    }, [message, waiting]);

    if (!shown) return null;

    return (
        <div
            role="status"
            aria-live="polite"
            className="toast fixed top-12 right-16 z-50 flex max-w-sm items-start gap-3 overflow-hidden rounded-lg bg-accent-500 px-4 py-3 text-sm font-medium text-(--accent-ink)"
            style={{ animation: 'toast-in 0.25s ease-out, toast-glow 1.6s ease-in-out infinite' }}
        >
            <span className="mt-1 size-2.5 shrink-0 rounded-full bg-white/90" aria-hidden="true" />
            <span className="min-w-0 flex-1">{shown}</span>
            <button
                type="button"
                onClick={() => setShown(null)}
                aria-label="Cerrar aviso"
                className="-my-1 -mr-2 grid size-6 place-items-center rounded hover:bg-white/20"
            >
                <Icon name="close" className="size-4" />
            </button>
            <span
                className="toast-bar absolute inset-x-0 bottom-0 h-0.5 origin-left bg-white/60"
                style={{ animation: `toast-bar ${VISIBLE_MS}ms linear forwards` }}
                aria-hidden="true"
            />
        </div>
    );
}

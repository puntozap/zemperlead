import { router } from '@inertiajs/react';
import { useSyncExternalStore } from 'react';

type Options = NonNullable<Parameters<typeof router.post>[2]>;

let message: string | null = null;
const listeners = new Set<() => void>();

function set(next: string | null) {
    message = next;
    listeners.forEach((listener) => listener());
}

export const busy = {
    show: (text: string) => set(text),
    hide: () => set(null),
};

const sleep = (ms: number) => new Promise((resolve) => window.setTimeout(resolve, ms));

/** Whether the server answers right now. A server that is shutting down may hang, so it gets two seconds. */
async function up() {
    try {
        return (await fetch('/up', { cache: 'no-store', signal: AbortSignal.timeout(2000) })).ok;
    } catch {
        return false;
    }
}

/**
 * Writing a migration makes the dev watcher rebuild and restart the server a moment later. First see it go down
 * (for up to six seconds; if it never does, nothing restarted), then wait until it answers again.
 */
async function waitForRestart() {
    const began = Date.now();
    let down = false;
    while (!down && Date.now() - began < 6000) {
        if (await up()) await sleep(300);
        else down = true;
    }
    if (!down) return;

    while (Date.now() - began < 90000) {
        if ((await up()) && (await up())) return;
        await sleep(500);
    }
}

async function restarting() {
    busy.show('Reiniciando el servidor…');
    await waitForRestart();
    busy.hide();
}

/**
 * Sends a change that touches every company's database and writes a migration, with the "Configurando…" screen
 * up until the work is done and the server is back from its restart. `send` makes the visit with the options given.
 */
export function configuring(send: (options: Options) => void, text = 'Configurando la base de datos…') {
    busy.show(text);
    send({
        onSuccess: () => void restarting(),
        onError: () => busy.hide(),
        onHttpException: () => busy.hide(),
        onNetworkError: () => {
            void restarting().then(() => router.visit('/database'));

            return false;
        },
    });
}

/** The text of the "Configurando…" screen while it is up, else null. */
export function useBusy() {
    return useSyncExternalStore(
        (listener) => {
            listeners.add(listener);

            return () => listeners.delete(listener);
        },
        () => message,
    );
}

export function BusyOverlay() {
    const text = useBusy();

    if (!text) return null;

    return (
        <div
            role="alert"
            aria-live="assertive"
            className="fixed inset-0 z-[60] grid place-items-center bg-zinc-950/60 backdrop-blur-sm"
        >
            <div className="flex max-w-xs flex-col items-center gap-4 rounded-xl border border-zinc-200 bg-white px-8 py-7 text-center shadow-2xl dark:border-zinc-700 dark:bg-zinc-800">
                <span
                    className="size-9 animate-spin rounded-full border-[3px] border-zinc-300 border-t-accent-500 dark:border-zinc-600 dark:border-t-accent-500"
                    aria-hidden="true"
                />
                <p className="text-sm font-medium text-zinc-900 dark:text-zinc-100">{text}</p>
                <p className="text-xs text-zinc-500">Esto puede tardar unos segundos. No cierres la ventana.</p>
            </div>
        </div>
    );
}

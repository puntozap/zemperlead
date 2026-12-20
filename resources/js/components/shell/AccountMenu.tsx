import { Form } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import type { AuthUser } from '../../types';

/** The account button at the foot of the rail: who is signed in, and how to sign out. */
export default function AccountMenu({ user }: { user: AuthUser }) {
    const [open, setOpen] = useState(false);
    const box = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!open) return;

        const close = (event: MouseEvent | KeyboardEvent) => {
            if (event instanceof KeyboardEvent) {
                if (event.key === 'Escape') setOpen(false);
            } else if (!box.current?.contains(event.target as Node)) {
                setOpen(false);
            }
        };
        document.addEventListener('mousedown', close);
        document.addEventListener('keydown', close);

        return () => {
            document.removeEventListener('mousedown', close);
            document.removeEventListener('keydown', close);
        };
    }, [open]);

    return (
        <div ref={box} className="relative">
            <button
                type="button"
                aria-label="Cuenta"
                aria-expanded={open}
                title={user.name}
                onClick={() => setOpen(!open)}
                className="on-accent flex size-8 items-center justify-center rounded-full bg-accent-500 text-xs font-semibold"
            >
                {user.name.trim().charAt(0).toUpperCase() || '?'}
            </button>

            {open && (
                <div className="absolute right-0 bottom-11 z-50 w-60 md:right-auto md:bottom-0 md:left-11 rounded-lg border border-zinc-200 bg-white p-2 shadow-xl dark:border-zinc-700 dark:bg-zinc-800">
                    <div className="px-2 py-1.5">
                        <p className="truncate text-sm font-medium text-zinc-900 dark:text-zinc-100">{user.name}</p>
                        <p className="truncate text-xs text-zinc-500">{user.email}</p>
                    </div>
                    <Form action="/auth/logout" method="post">
                        <button
                            type="submit"
                            className="mt-1 w-full rounded-md px-2 py-1.5 text-left text-sm text-zinc-700 hover:bg-zinc-100 dark:text-zinc-300 dark:hover:bg-zinc-700"
                        >
                            Cerrar sesión
                        </button>
                    </Form>
                </div>
            )}
        </div>
    );
}

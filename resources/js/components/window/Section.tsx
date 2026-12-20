import { useState, type ReactNode } from 'react';

import Icon from '../Icon';

/** A card of the right-hand column that folds away, like the panels of the Taller. */
export default function Section({
    title,
    children,
    defaultOpen = true,
}: {
    title: string;
    children: ReactNode;
    defaultOpen?: boolean;
}) {
    const [open, setOpen] = useState(defaultOpen);

    return (
        <section className="rounded-lg border border-zinc-200 bg-white dark:border-zinc-700/70 dark:bg-zinc-800">
            <button
                type="button"
                aria-expanded={open}
                onClick={() => setOpen(!open)}
                className="flex h-9 w-full items-center gap-1.5 px-3 text-left"
            >
                <Icon
                    name="chevron"
                    className={`size-3.5 text-zinc-500 transition-transform ${open ? '' : '-rotate-90'}`}
                />
                <span className="panel-title">{title}</span>
            </button>
            {open && <div className="flex flex-col gap-3 px-3 pb-3">{children}</div>}
        </section>
    );
}

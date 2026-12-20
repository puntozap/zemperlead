import type { ReactNode } from 'react';

interface Props {
    title: string;
    /** Controls for the options bar, after the title: filters, search, the main button. */
    actions?: ReactNode;
    /** Collapsible sections for the column on the right (see Section). */
    aside?: ReactNode;
    /** Pinned under the column: the page's main action, which must never scroll out of sight. */
    footer?: ReactNode;
    children: ReactNode;
}

/**
 * The window every menu item opens, as in the Taller: an options bar with a dot in the item's color, the title and
 * its controls; the work area; and, when a page needs one, a column of sections with the main action pinned below.
 */
export default function Window({ title, actions, aside, footer, children }: Props) {
    return (
        <div className="flex h-full min-h-0 flex-col">
            <header className="shell-line flex min-h-[52px] shrink-0 flex-wrap items-center gap-x-3 gap-y-2 border-b bg-zinc-50 px-4 py-2 sm:flex-nowrap sm:py-0 dark:bg-zinc-900">
                <span className="size-2.5 shrink-0 rounded-full bg-accent-500" aria-hidden="true" />
                <h1 className="shrink-0 text-base font-semibold text-zinc-900 dark:text-zinc-50">{title}</h1>
                {actions && (
                    <>
                        <span
                            className="hidden h-5 w-px shrink-0 bg-zinc-200 sm:block dark:bg-zinc-700"
                            aria-hidden="true"
                        />
                        <div className="thin-scroll flex min-w-0 basis-full flex-wrap items-center gap-2 sm:flex-1 sm:basis-auto sm:flex-nowrap sm:overflow-x-auto sm:py-1">
                            {actions}
                        </div>
                    </>
                )}
            </header>

            <div className="thin-scroll flex min-h-0 flex-1 flex-col overflow-y-auto lg:flex-row lg:overflow-hidden">
                <div className="thin-scroll min-w-0 p-4 sm:p-6 lg:flex-1 lg:overflow-y-auto">{children}</div>

                {aside && (
                    <aside className="shell-line shrink-0 border-t bg-zinc-50 lg:flex lg:w-80 lg:flex-col lg:border-t-0 lg:border-l dark:bg-zinc-900">
                        <div className="thin-scroll flex flex-col gap-3 p-3 lg:flex-1 lg:overflow-y-auto">{aside}</div>
                        {footer && <div className="shell-line flex flex-col gap-2 border-t p-3">{footer}</div>}
                    </aside>
                )}
            </div>
        </div>
    );
}

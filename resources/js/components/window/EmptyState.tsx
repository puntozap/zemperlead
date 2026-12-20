import type { ReactNode } from 'react';

/** What a window shows before it has anything: what it is for, and the button that starts it. */
export default function EmptyState({
    title,
    description,
    children,
}: {
    title: string;
    description: string;
    children?: ReactNode;
}) {
    return (
        <div className="mx-auto flex max-w-md flex-col items-center gap-3 py-16 text-center">
            <h2 className="text-lg font-semibold text-zinc-900 dark:text-zinc-50">{title}</h2>
            <p className="text-sm text-zinc-500">{description}</p>
            {children && <div className="mt-2 flex flex-col items-center gap-2">{children}</div>}
        </div>
    );
}

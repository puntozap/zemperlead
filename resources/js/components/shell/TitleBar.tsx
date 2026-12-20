import { usePage } from '@inertiajs/react';

import { findActive, pathOf } from '../../lib/menu';
import type { SharedProps } from '../../types';
import Icon from '../Icon';

interface Props {
    leftOpen: boolean;
    rightOpen: boolean;
    onLeft: () => void;
    onRight: () => void;
}

/** The thin bar on top: where you are, and the buttons that show or hide the side panels. */
export default function TitleBar({ leftOpen, rightOpen, onLeft, onRight }: Props) {
    const { url, props } = usePage<SharedProps>();
    const { root, link } = findActive(props.menu, pathOf(url));
    const crumbs = [props.tenant?.name ?? props.name, root && root !== link ? root.label : null, link?.label].filter(
        Boolean,
    );

    return (
        <header className="shell shell-line flex h-9 shrink-0 items-center justify-between border-b px-3">
            <div className="flex min-w-0 items-center gap-2 text-xs">
                <span className="on-accent rounded bg-accent-500 px-1.5 py-0.5 text-[10px] font-semibold uppercase">
                    {props.tenant ? 'Empresa' : 'Central'}
                </span>
                <ol className="flex min-w-0 items-center gap-1.5 truncate">
                    {crumbs.map((crumb, index) => (
                        <li key={index} className="flex items-center gap-1.5 truncate">
                            {index > 0 && <span className="text-zinc-400">›</span>}
                            <span className={index === crumbs.length - 1 ? 'text-zinc-900 dark:text-zinc-100' : ''}>
                                {crumb}
                            </span>
                        </li>
                    ))}
                </ol>
            </div>

            <div className="flex items-center gap-0.5">
                <button
                    type="button"
                    onClick={onLeft}
                    aria-pressed={leftOpen}
                    aria-label="Panel izquierdo"
                    title="Panel izquierdo (Ctrl+B)"
                    className="shell-button size-7"
                >
                    <Icon name="panel-left" className="size-[18px]" />
                </button>
                <button
                    type="button"
                    onClick={onRight}
                    aria-pressed={rightOpen}
                    aria-label="Panel derecho"
                    title="Panel derecho (Ctrl+Alt+B)"
                    className="shell-button size-7"
                >
                    <Icon name="panel-right" className="size-[18px]" />
                </button>
            </div>
        </header>
    );
}

import { Link } from '@inertiajs/react';
import type { KeyboardEvent, PointerEvent } from 'react';

import { safeColor } from '../../lib/color';
import { findActive } from '../../lib/menu';
import type { MenuNode } from '../../types';
import Icon from '../Icon';

export const PANEL_MIN = 180;
export const PANEL_MAX = 480;
export const PANEL_DEFAULT = 240;

const clamp = (width: number) => Math.min(PANEL_MAX, Math.max(PANEL_MIN, Math.round(width)));

interface Props {
    group: MenuNode;
    path: string;
    width: number;
    onResize: (width: number) => void;
    onClose: () => void;
}

/** The links of the selected group, like the side bar of VS Code. */
export default function SidePanel({ group, path, width, onResize, onClose }: Props) {
    const current = findActive([group], path).link;

    function startDrag(event: PointerEvent<HTMLDivElement>) {
        event.currentTarget.setPointerCapture(event.pointerId);
    }

    function drag(event: PointerEvent<HTMLDivElement>) {
        if (!event.currentTarget.hasPointerCapture(event.pointerId)) return;

        // The panel starts right after the 56px rail.
        onResize(clamp(event.clientX - event.currentTarget.parentElement!.getBoundingClientRect().left));
    }

    function endDrag(event: PointerEvent<HTMLDivElement>) {
        event.currentTarget.releasePointerCapture(event.pointerId);
    }

    function resizeByKey(event: KeyboardEvent<HTMLDivElement>) {
        const step = event.shiftKey ? 40 : 10;
        if (event.key === 'ArrowLeft') onResize(clamp(width - step));
        else if (event.key === 'ArrowRight') onResize(clamp(width + step));
        else return;

        event.preventDefault();
    }

    return (
        <aside
            aria-label={group.label}
            style={{ width }}
            className="shell shell-line absolute top-0 bottom-14 left-0 z-30 flex max-w-[80vw] md:bottom-0 md:left-14 shrink-0 flex-col border-r shadow-xl lg:relative lg:left-auto lg:shadow-none"
        >
            <div className="flex h-9 items-center justify-between pr-2 pl-4">
                <h2 className="panel-title truncate">{group.label}</h2>
                <button type="button" onClick={onClose} aria-label="Ocultar panel" className="shell-button size-6">
                    <Icon name="close" className="size-4" />
                </button>
            </div>

            <nav className="thin-scroll flex flex-col gap-0.5 overflow-y-auto px-2 pb-3">
                {(group.children ?? []).map((link) => {
                    const active = link.id === current?.id;

                    return (
                        <Link
                            key={link.id}
                            href={link.url ?? '#'}
                            aria-current={active ? 'page' : undefined}
                            style={{ borderLeftColor: active ? safeColor(link.color) : 'transparent' }}
                            className={`flex items-center gap-2.5 rounded-md border-l-[3px] px-2.5 py-2 text-sm font-medium transition-colors ${
                                active
                                    ? 'bg-zinc-200/70 text-zinc-900 dark:bg-zinc-800 dark:text-zinc-100'
                                    : 'text-zinc-600 hover:bg-zinc-200/50 hover:text-zinc-900 dark:text-zinc-400 dark:hover:bg-zinc-800/70 dark:hover:text-zinc-100'
                            }`}
                        >
                            <Icon name={link.icon} className="size-[18px]" />
                            {link.label}
                        </Link>
                    );
                })}
            </nav>

            <div
                role="separator"
                aria-orientation="vertical"
                aria-label="Ancho del panel"
                aria-valuemin={PANEL_MIN}
                aria-valuemax={PANEL_MAX}
                aria-valuenow={width}
                tabIndex={0}
                title="Arrastra para cambiar el ancho (doble clic: restablecer)"
                onPointerDown={startDrag}
                onPointerMove={drag}
                onPointerUp={endDrag}
                onPointerCancel={endDrag}
                onDoubleClick={() => onResize(PANEL_DEFAULT)}
                onKeyDown={resizeByKey}
                className="absolute inset-y-0 -right-1 hidden w-2 cursor-col-resize touch-none transition-colors hover:bg-accent-500/50 focus-visible:bg-accent-500/50 focus-visible:outline-none active:bg-accent-500 lg:block"
            />
        </aside>
    );
}

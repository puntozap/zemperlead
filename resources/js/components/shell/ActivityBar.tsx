import { Link } from '@inertiajs/react';
import type { CSSProperties } from 'react';

import { inkOn, safeColor } from '../../lib/color';
import type { AuthUser, MenuNode } from '../../types';
import Icon from '../Icon';
import ThemeToggle from '../ThemeToggle';
import AccountMenu from './AccountMenu';

interface Props {
    roots: MenuNode[];
    /** The root whose panel is showing, and whether that panel is open. */
    selectedId: number | null;
    panelOpen: boolean;
    /** The root that holds the current page. */
    currentId: number | null;
    user: AuthUser;
    onGroup: (group: MenuNode) => void;
    onLink: (link: MenuNode) => void;
}

/** The rail: a tile for each root item of the menu, in the item's own color and filled while its window is open. */
export default function ActivityBar({ roots, selectedId, panelOpen, currentId, user, onGroup, onLink }: Props) {
    return (
        <nav
            aria-label="Secciones"
            className="shell shell-line flex h-14 w-full shrink-0 items-center justify-between border-t md:h-auto md:w-14 md:flex-col md:items-stretch md:border-t-0 md:border-r"
        >
            <div className="scrollbar-hidden flex min-w-0 flex-1 items-center gap-2.5 overflow-x-auto px-3 py-2 md:flex-none md:flex-col md:overflow-x-visible md:overflow-y-auto md:px-0 md:py-3">
                {roots.map((root) => {
                    const color = safeColor(root.color);
                    const isGroup = !root.url;
                    const selected = isGroup
                        ? root.id === selectedId && panelOpen
                        : root.id === currentId && !panelOpen;
                    const tile = `relative flex size-10 shrink-0 items-center justify-center rounded-[10px] border-[1.5px] transition-colors hover:border-(--tile) ${
                        selected
                            ? ''
                            : 'border-zinc-300 bg-white text-zinc-500 hover:text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:hover:text-zinc-100'
                    }`;
                    const style = {
                        '--tile': color,
                        ...(selected ? { backgroundColor: color, borderColor: color, color: inkOn(color) } : {}),
                    } as CSSProperties;
                    const mark = selected && (
                        <span
                            className="absolute -top-2 left-2.5 h-[3px] w-5 rounded-b md:top-2.5 md:-left-[9px] md:h-5 md:w-[3px] md:rounded-r md:rounded-b-none"
                            style={{ backgroundColor: color }}
                            aria-hidden="true"
                        />
                    );

                    return isGroup ? (
                        <button
                            key={root.id}
                            type="button"
                            title={root.label}
                            aria-label={root.label}
                            aria-expanded={selected}
                            onClick={() => onGroup(root)}
                            style={style}
                            className={tile}
                        >
                            {mark}
                            <Icon name={root.icon} className="size-5" />
                        </button>
                    ) : (
                        <Link
                            key={root.id}
                            href={root.url ?? '#'}
                            title={root.label}
                            aria-label={root.label}
                            aria-current={selected ? 'page' : undefined}
                            onClick={() => onLink(root)}
                            style={style}
                            className={tile}
                        >
                            {mark}
                            <Icon name={root.icon} className="size-5" />
                        </Link>
                    );
                })}
            </div>

            <div className="flex shrink-0 items-center gap-1 px-2 md:flex-col md:px-0 md:pb-2">
                <ThemeToggle />
                <AccountMenu user={user} />
            </div>
        </nav>
    );
}

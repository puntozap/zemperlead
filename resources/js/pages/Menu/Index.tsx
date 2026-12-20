import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useState, type DragEvent } from 'react';

import { useCan } from '../../components/Can';
import Icon from '../../components/Icon';
import EmptyState from '../../components/window/EmptyState';
import SearchBox from '../../components/window/SearchBox';
import Segmented from '../../components/window/Segmented';
import Window from '../../components/window/Window';
import { resolveColor } from '../../lib/color';
import { move, toSlots, type Slot, type Zone } from '../../lib/menuOrder';
import type { MenuItem, SharedProps } from '../../types';

type Filter = 'all' | 'visible' | 'hidden';

export default function Index({ items }: { items: MenuItem[] }) {
    const can = useCan();
    const { theme } = usePage<SharedProps>().props;
    const errors = usePage().props.errors as Record<string, string>;
    const [filter, setFilter] = useState<Filter>('all');
    const [query, setQuery] = useState('');
    const [slots, setSlots] = useState<Slot[]>(() => toSlots(items));
    const [dragId, setDragId] = useState<number | null>(null);
    const [over, setOver] = useState<{ id: number; zone: Zone } | null>(null);

    // The server's order wins whenever it answers.
    useEffect(() => setSlots(toSlots(items)), [items]);

    const byId = new Map(items.map((item) => [item.id, item]));
    const matches = (item: MenuItem) =>
        item.label.toLowerCase().includes(query.trim().toLowerCase()) &&
        (filter === 'all' || (filter === 'visible') === item.active);
    const roots = slots.filter((slot) => slot.parent_id === null).map((slot) => byId.get(slot.id)!);
    const childrenOf = (parent: MenuItem) =>
        slots.filter((slot) => slot.parent_id === parent.id).map((slot) => byId.get(slot.id)!);
    // A group stays in the list when one of its children matches.
    const shownRoots = roots.filter((root) => matches(root) || childrenOf(root).some(matches));
    // With a filter on, part of the menu is hidden, so dropping would be a guess.
    const draggable = can('menu', 'edit') && filter === 'all' && query.trim() === '';

    function move_(item: MenuItem, direction: 'up' | 'down') {
        router.put(`/menu/${item.id}/order`, { direction }, { preserveScroll: true });
    }

    function destroy(item: MenuItem, hasChildren: boolean) {
        const warning = hasChildren ? ' Sus ítems también se eliminarán.' : '';
        if (confirm(`¿Eliminar «${item.label}»?${warning}`)) {
            router.delete(`/menu/${item.id}`, { preserveScroll: true });
        }
    }

    /** Which part of the row the pointer is over, if dropping there is allowed. */
    function zoneAt(event: DragEvent<HTMLElement>, target: MenuItem): Zone | null {
        if (dragId === null) return null;

        const rect = event.currentTarget.getBoundingClientRect();
        const ratio = (event.clientY - rect.top) / rect.height;
        const isGroup = target.url === null && target.parent_id === null;
        const zone: Zone = isGroup && ratio >= 0.25 && ratio <= 0.75 ? 'inside' : ratio < 0.5 ? 'before' : 'after';

        return move(slots, items, dragId, target.id, zone) ? zone : null;
    }

    function drop(target: MenuItem, zone: Zone | null) {
        const next = dragId !== null && zone ? move(slots, items, dragId, target.id, zone) : null;
        setDragId(null);
        setOver(null);
        if (!next) return;

        setSlots(next);
        router.post(
            '/menu/reorder',
            { items: next.map(({ id, parent_id }) => ({ id, parent_id })) },
            { preserveScroll: true, onError: () => setSlots(toSlots(items)) },
        );
    }

    function row(item: MenuItem, hasChildren: boolean, nested: boolean) {
        const marked = over?.id === item.id ? over.zone : null;
        const mark =
            marked === 'before'
                ? 'shadow-[inset_0_2px_0_0_var(--color-accent-500)]'
                : marked === 'after'
                  ? 'shadow-[inset_0_-2px_0_0_var(--color-accent-500)]'
                  : marked === 'inside'
                    ? 'bg-accent-500/10 ring-2 ring-accent-500 ring-inset'
                    : '';

        return (
            <li
                key={item.id}
                draggable={draggable}
                onDragStart={(event) => {
                    event.dataTransfer.effectAllowed = 'move';
                    event.dataTransfer.setData('text/plain', String(item.id));
                    setDragId(item.id);
                }}
                onDragEnd={() => {
                    setDragId(null);
                    setOver(null);
                }}
                onDragOver={(event) => {
                    const zone = zoneAt(event, item);
                    if (!zone) return setOver(null);

                    event.preventDefault();
                    event.dataTransfer.dropEffect = 'move';
                    setOver({ id: item.id, zone });
                }}
                onDrop={(event) => {
                    event.preventDefault();
                    drop(item, zoneAt(event, item));
                }}
                className={`flex flex-wrap items-center justify-between gap-x-3 gap-y-1 py-2.5 pr-4 ${nested ? 'pl-6' : 'pl-2'} ${mark} ${dragId === item.id ? 'opacity-40' : ''}`}
            >
                <span
                    className={`flex min-w-0 basis-full items-center gap-2.5 text-sm sm:flex-1 sm:basis-auto ${item.active ? '' : 'opacity-50'}`}
                >
                    <span
                        aria-hidden="true"
                        title={draggable ? 'Arrastra para mover' : 'Quita el filtro para ordenar arrastrando'}
                        className={`pointer-coarse:hidden flex size-6 shrink-0 items-center justify-center text-zinc-400 ${draggable ? 'cursor-grab active:cursor-grabbing' : 'opacity-30'}`}
                    >
                        <svg viewBox="0 0 16 16" className="size-4" fill="currentColor">
                            {[3, 8, 13].flatMap((y) =>
                                [5, 11].map((x) => <circle key={`${x}-${y}`} cx={x} cy={y} r="1.3" />),
                            )}
                        </svg>
                    </span>
                    <span
                        className="flex size-7 shrink-0 items-center justify-center rounded-lg text-white"
                        style={{ backgroundColor: resolveColor(item.color, theme.accent) }}
                    >
                        <Icon name={item.icon} className="size-4" />
                    </span>
                    <span className="truncate text-zinc-900 dark:text-zinc-100">{item.label}</span>
                    <span className="truncate text-xs text-zinc-500">{item.url ?? 'Grupo'}</span>
                    {!item.active && <span className="text-xs text-zinc-500">Oculto</span>}
                </span>

                <span className="flex w-full shrink-0 items-center justify-end gap-3 text-sm sm:w-auto">
                    {can('menu', 'edit') && (
                        <>
                            <button
                                type="button"
                                onClick={() => move_(item, 'up')}
                                aria-label={`Subir ${item.label}`}
                                className="pointer-coarse:px-2 pointer-coarse:py-2 text-zinc-500 hover:text-zinc-900 dark:hover:text-zinc-100"
                            >
                                ↑
                            </button>
                            <button
                                type="button"
                                onClick={() => move_(item, 'down')}
                                aria-label={`Bajar ${item.label}`}
                                className="pointer-coarse:px-2 pointer-coarse:py-2 text-zinc-500 hover:text-zinc-900 dark:hover:text-zinc-100"
                            >
                                ↓
                            </button>
                            <Link
                                href={`/menu/${item.id}/edit`}
                                className="link pointer-coarse:px-1 pointer-coarse:py-2"
                            >
                                Editar
                            </Link>
                        </>
                    )}
                    {can('menu', 'delete') && (
                        <button
                            type="button"
                            onClick={() => destroy(item, hasChildren)}
                            className="pointer-coarse:px-1 pointer-coarse:py-2 text-red-600 underline dark:text-red-400"
                        >
                            Eliminar
                        </button>
                    )}
                </span>
            </li>
        );
    }

    return (
        <>
            <Head title="Menú" />

            <Window
                title="Menú"
                actions={
                    <>
                        <Segmented
                            label="Mostrar"
                            value={filter}
                            onChange={setFilter}
                            options={[
                                { value: 'all', label: 'Todos' },
                                { value: 'visible', label: 'Visibles' },
                                { value: 'hidden', label: 'Ocultos' },
                            ]}
                        />
                        <SearchBox value={query} onChange={setQuery} placeholder="Buscar un ítem…" />
                        {can('menu', 'add') && (
                            <Link href="/menu/create" className="btn btn-primary ml-auto shrink-0 py-1.5">
                                Nuevo ítem
                            </Link>
                        )}
                    </>
                }
            >
                {errors.items && (
                    <p className="mb-3 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">{errors.items}</p>
                )}
                {draggable && items.length > 1 && (
                    <p className="mb-3 text-xs text-zinc-500">
                        <span className="pointer-coarse:hidden">
                            Arrastra un ítem para ordenarlo. Suéltalo sobre un grupo para meterlo dentro, o entre dos
                            ítems para moverlo.
                        </span>
                        <span className="hidden pointer-coarse:inline">
                            Usa las flechas ↑ ↓ para ordenar los ítems.
                        </span>
                    </p>
                )}

                {items.length === 0 ? (
                    <EmptyState
                        title="El menú está vacío"
                        description="Crea el primer ítem: cada uno abre su propia ventana."
                    >
                        {can('menu', 'add') && (
                            <Link href="/menu/create" className="btn btn-primary px-6 py-3">
                                Nuevo ítem
                            </Link>
                        )}
                    </EmptyState>
                ) : shownRoots.length === 0 ? (
                    <p className="text-sm text-zinc-500">Ningún ítem coincide con el filtro.</p>
                ) : (
                    <ul className="divide-y divide-zinc-200 rounded-md border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                        {shownRoots.map((root) => {
                            const children = childrenOf(root);

                            return [
                                row(root, children.length > 0, false),
                                ...children
                                    .filter((child) => matches(child) || matches(root))
                                    .map((child) => row(child, false, true)),
                            ];
                        })}
                    </ul>
                )}
            </Window>
        </>
    );
}

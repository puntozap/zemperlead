import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react';

import Icon, { type IconName } from './Icon';

export interface SelectOption {
    value: string;
    label: string;
    icon?: IconName;
    disabled?: boolean;
}

interface Props {
    id?: string;
    /** The field the form sends: the chosen value goes in a hidden input of this name. */
    name: string;
    options: SelectOption[];
    defaultValue?: string;
    placeholder?: string;
    /** Shows a search box at the top of the list: the options narrow as the user types. */
    searchable?: boolean;
    onChange?: (value: string) => void;
}

interface Place {
    top: number;
    left: number;
    width: number;
    maxHeight: number;
    above: boolean;
}

/**
 * A dropdown drawn with the interface's own colors. The browser's native list can't be styled and comes out white on
 * the dark theme. The list is positioned over the page (fixed), so no scrolling column clips it.
 */
export default function Select({
    id,
    name,
    options,
    defaultValue = '',
    placeholder = 'Elige una opción…',
    searchable = false,
    onChange,
}: Props) {
    const generated = useId();
    const fieldId = id ?? generated;
    const listId = `${fieldId}-list`;
    const trigger = useRef<HTMLButtonElement>(null);
    const list = useRef<HTMLDivElement>(null);
    const search = useRef<HTMLInputElement>(null);
    const [query, setQuery] = useState('');
    const [value, setValue] = useState(defaultValue);
    const [open, setOpen] = useState(false);
    const [active, setActive] = useState(-1);
    const [place, setPlace] = useState<Place | null>(null);

    const selected = options.find((option) => option.value === value);
    const needle = query.trim().toLowerCase();
    const shown = needle ? options.filter((option) => option.label.toLowerCase().includes(needle)) : options;
    const enabled = (index: number) => index >= 0 && index < shown.length && !shown[index].disabled;

    function show(seed = '') {
        setQuery(seed);
        const rect = trigger.current?.getBoundingClientRect();
        if (!rect) return;

        const below = window.innerHeight - rect.bottom - 12;
        const above = rect.top - 12;
        const flip = below < 180 && above > below;
        setPlace({
            top: flip ? rect.top - 4 : rect.bottom + 4,
            left: rect.left,
            width: rect.width,
            maxHeight: Math.min(280, flip ? above : below),
            above: flip,
        });
        setActive(seed ? 0 : Math.max(0, options.findIndex((option) => option.value === value)));
        setOpen(true);
    }

    function choose(index: number) {
        if (!enabled(index)) return;

        setValue(shown[index].value);
        setOpen(false);
        onChange?.(shown[index].value);
        trigger.current?.focus();
    }

    function move(from: number, step: 1 | -1) {
        for (let i = from + step; i >= 0 && i < shown.length; i += step) {
            if (enabled(i)) return i;
        }

        return from;
    }

    function onKeyDown(event: KeyboardEvent<HTMLElement>) {
        if (!open) {
            if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(event.key)) {
                event.preventDefault();
                show();
            } else if (searchable && event.key.length === 1 && !event.ctrlKey && !event.metaKey && !event.altKey) {
                event.preventDefault();
                show(event.key);
            }

            return;
        }

        if (event.key === 'ArrowDown') setActive((current) => move(current, 1));
        else if (event.key === 'ArrowUp') setActive((current) => move(current, -1));
        else if (event.key === 'Home') setActive(move(-1, 1));
        else if (event.key === 'End') setActive(move(shown.length, -1));
        else if (event.key === 'Enter' || (event.key === ' ' && !searchable)) choose(active);
        else if (event.key === 'Escape' || event.key === 'Tab') {
            setOpen(false);
            if (event.key === 'Escape') trigger.current?.focus();
        }
        else if (event.key.length === 1 && !searchable) {
            // Typing a letter jumps to the next option that starts with it.
            const letter = event.key.toLowerCase();
            const next = shown.findIndex(
                (option, i) => i > active && enabled(i) && option.label.toLowerCase().startsWith(letter),
            );
            const first = shown.findIndex((option, i) => enabled(i) && option.label.toLowerCase().startsWith(letter));
            if (next >= 0 || first >= 0) setActive(next >= 0 ? next : first);

            return;
        } else return;

        event.preventDefault();
    }

    // Close on a click elsewhere, or when the page moves under the list.
    useEffect(() => {
        if (!open) return;

        const close = (event: Event) => {
            if (
                event.target instanceof Node &&
                (list.current?.contains(event.target) || trigger.current?.contains(event.target))
            )
                return;
            setOpen(false);
        };
        document.addEventListener('pointerdown', close);
        window.addEventListener('scroll', close, true);
        window.addEventListener('resize', close);

        return () => {
            document.removeEventListener('pointerdown', close);
            window.removeEventListener('scroll', close, true);
            window.removeEventListener('resize', close);
        };
    }, [open]);

    useEffect(() => {
        if (open && searchable) {
            const box = search.current;
            box?.focus({ preventScroll: true });
            box?.setSelectionRange(box.value.length, box.value.length);
        }
    }, [open, searchable, place]);

    useEffect(() => {
        if (open) list.current?.querySelector('[data-active="true"]')?.scrollIntoView({ block: 'nearest' });
    }, [open, active]);

    return (
        <>
            <input type="hidden" name={name} value={value} />
            <button
                ref={trigger}
                id={fieldId}
                type="button"
                role="combobox"
                aria-haspopup="listbox"
                aria-expanded={open}
                aria-controls={listId}
                aria-activedescendant={open && active >= 0 ? `${fieldId}-option-${active}` : undefined}
                onClick={() => (open ? setOpen(false) : show())}
                onKeyDown={onKeyDown}
                className="input flex items-center justify-between gap-2 text-left"
            >
                <span className={`flex min-w-0 items-center gap-2 ${selected ? '' : 'text-zinc-400'}`}>
                    {selected?.icon && <Icon name={selected.icon} className="size-4 shrink-0 text-zinc-500" />}
                    <span className="truncate">{selected?.label ?? placeholder}</span>
                </span>
                <Icon
                    name="chevron"
                    className={`size-4 shrink-0 text-zinc-500 transition-transform ${open ? 'rotate-180' : ''}`}
                />
            </button>

            {open && place && (
                <div
                    ref={list}
                    style={{
                        position: 'fixed',
                        left: place.left,
                        width: place.width,
                        maxHeight: place.maxHeight,
                        ...(place.above ? { bottom: window.innerHeight - place.top } : { top: place.top }),
                    }}
                    className="z-50 flex flex-col overflow-hidden rounded-lg border border-zinc-200 bg-white shadow-xl dark:border-zinc-700 dark:bg-zinc-800"
                >
                    {searchable && (
                        <input
                            ref={search}
                            type="text"
                            value={query}
                            placeholder="Buscar…"
                            aria-label="Buscar"
                            aria-controls={listId}
                            autoComplete="off"
                            onChange={(event) => {
                                setQuery(event.target.value);
                                setActive(0);
                            }}
                            onKeyDown={onKeyDown}
                            className="input m-1 shrink-0"
                        />
                    )}
                    <ul id={listId} role="listbox" className="thin-scroll min-h-0 flex-1 overflow-y-auto p-1">
                        {shown.length === 0 && (
                            <li className="px-2.5 py-2 text-sm text-zinc-400 dark:text-zinc-500">Sin resultados</li>
                        )}
                        {shown.map((option, index) => {
                            const isSelected = option.value === value;

                            return (
                                <li
                                    key={option.value}
                                    id={`${fieldId}-option-${index}`}
                                    role="option"
                                    aria-selected={isSelected}
                                    aria-disabled={option.disabled}
                                    data-active={index === active}
                                    onPointerEnter={() => enabled(index) && setActive(index)}
                                    onClick={() => choose(index)}
                                    className={`flex cursor-pointer items-center gap-2 rounded-md px-2.5 py-2 text-sm ${
                                        option.disabled
                                            ? 'cursor-default text-zinc-400 dark:text-zinc-500'
                                            : 'text-zinc-800 dark:text-zinc-100'
                                    } ${index === active && !option.disabled ? 'bg-zinc-100 dark:bg-zinc-700' : ''}`}
                                >
                                    {option.icon && <Icon name={option.icon} className="size-4 shrink-0 text-zinc-500" />}
                                    <span className="min-w-0 flex-1 truncate">{option.label}</span>
                                    {isSelected && (
                                        <span className="size-2 shrink-0 rounded-full bg-accent-500" aria-hidden="true" />
                                    )}
                                </li>
                            );
                        })}
                    </ul>
                </div>
            )}
        </>
    );
}

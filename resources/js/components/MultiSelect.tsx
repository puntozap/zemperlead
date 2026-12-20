import { useState } from 'react';

import SearchBox from './window/SearchBox';

export interface Choice {
    id: number;
    label: string;
}

interface Props {
    id: string;
    choices: Choice[];
    value: number[];
    onChange: (value: number[]) => void;
}

/** A list of options to tick, with a search box once the list is long. The ticked ones stay on top. */
export default function MultiSelect({ id, choices, value, onChange }: Props) {
    const [query, setQuery] = useState('');
    const needle = query.trim().toLowerCase();
    const shown = choices.filter((choice) => choice.label.toLowerCase().includes(needle));

    function toggle(choice: number) {
        onChange(value.includes(choice) ? value.filter((id) => id !== choice) : [...value, choice]);
    }

    return (
        <div
            id={id}
            role="group"
            className="flex flex-col gap-2 rounded-md border border-zinc-300 p-2 dark:border-zinc-700"
        >
            {choices.length > 8 && <SearchBox value={query} onChange={setQuery} placeholder="Buscar…" />}

            {choices.length === 0 ? (
                <p className="px-1 text-sm text-zinc-500">No hay opciones todavía.</p>
            ) : shown.length === 0 ? (
                <p className="px-1 text-sm text-zinc-500">Ninguna opción coincide.</p>
            ) : (
                <ul className="thin-scroll flex max-h-56 flex-col overflow-y-auto">
                    {shown.map((choice) => (
                        <li key={choice.id}>
                            <label className="flex cursor-pointer items-center gap-2 rounded px-1 py-1.5 text-sm text-zinc-700 hover:bg-zinc-100 dark:text-zinc-300 dark:hover:bg-zinc-800 pointer-coarse:py-2.5">
                                <input
                                    type="checkbox"
                                    checked={value.includes(choice.id)}
                                    onChange={() => toggle(choice.id)}
                                    className="checkbox"
                                />
                                {choice.label}
                            </label>
                        </li>
                    ))}
                </ul>
            )}

            <p className="px-1 text-xs text-zinc-500">
                {value.length === 0
                    ? 'Ninguna elegida'
                    : `${value.length} ${value.length === 1 ? 'elegida' : 'elegidas'}`}
            </p>
        </div>
    );
}

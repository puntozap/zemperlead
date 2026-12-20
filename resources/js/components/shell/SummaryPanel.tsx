import { useEffect, useMemo, useState } from 'react';

import { send } from '../../lib/http';
import Select from '../Select';

interface Option {
    id: number;
    label: string;
}

interface Filter {
    column: string;
    label: string;
    type: string;
    options: Option[];
}

interface Summary {
    from: string;
    to: string;
    date_column: string;
    count: number;
    totals: { column: string; label: string; value: number }[];
    group_by: string;
    group_label: string;
    groups: { label: string; count: number; totals: number[] }[];
    filters: Filter[];
}

const number = new Intl.NumberFormat('es', { maximumFractionDigits: 2 });

/** The period the summary opens with: this month, as the server also defaults it. */
function thisMonth(): [string, string] {
    const now = new Date();
    const day = (date: Date) =>
        `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`;

    return [
        day(new Date(now.getFullYear(), now.getMonth(), 1)),
        day(new Date(now.getFullYear(), now.getMonth() + 1, 0)),
    ];
}

/** The result of a period for the table of this screen, as the BREAD's panel sets it. */
export default function SummaryPanel({ url, hasDate }: { url: string; hasDate: boolean }) {
    const [initialFrom, initialTo] = useMemo(thisMonth, []);
    const [from, setFrom] = useState(initialFrom);
    const [to, setTo] = useState(initialTo);
    const [search, setSearch] = useState('');
    const [filters, setFilters] = useState<Record<string, string>>({});
    const [summary, setSummary] = useState<Summary | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        let alive = true;
        const params = new URLSearchParams({ from, to, q: search });
        Object.entries(filters).forEach(([column, value]) => value && params.set(`f_${column}`, value));

        const wait = setTimeout(() => {
            setLoading(true);
            void send<Summary & { message?: string }>('GET', `${url}?${params.toString()}`).then((reply) => {
                if (!alive) return;
                setLoading(false);
                if (reply.ok && reply.data) {
                    setSummary(reply.data);
                    setError(null);
                } else if (reply.status === 422) {
                    setError(reply.data?.message ?? 'El periodo no es válido.');
                } else {
                    setError('No se pudo calcular el resumen. Inténtalo de nuevo.');
                }
            });
        }, 250);

        return () => {
            alive = false;
            clearTimeout(wait);
        };
    }, [url, from, to, search, filters]);

    const biggest = Math.max(1, ...(summary?.groups.map((group) => group.count) ?? [1]));

    return (
        <div className="flex flex-col gap-4 pt-1">
            {hasDate ? (
                <div className="grid grid-cols-2 gap-2">
                    <label className="flex flex-col gap-1 text-xs text-zinc-500">
                        Desde
                        <input
                            type="date"
                            value={from}
                            onChange={(e) => setFrom(e.target.value)}
                            className="input py-1"
                        />
                    </label>
                    <label className="flex flex-col gap-1 text-xs text-zinc-500">
                        Hasta
                        <input type="date" value={to} onChange={(e) => setTo(e.target.value)} className="input py-1" />
                    </label>
                </div>
            ) : (
                <p className="text-xs text-zinc-500">
                    Esta tabla no tiene una columna de fecha: el resumen cuenta todo.
                </p>
            )}

            <input
                type="search"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Buscar…"
                aria-label="Buscar en el resumen"
                className="input py-1.5"
            />

            {summary?.filters.map((filter) => (
                <div key={filter.column} className="flex flex-col gap-1">
                    <span className="text-xs text-zinc-500">{filter.label}</span>
                    {filter.type === 'relation' || filter.type === 'boolean' ? (
                        <Select
                            name={`f_${filter.column}`}
                            defaultValue={filters[filter.column] ?? ''}
                            onChange={(value) => setFilters((current) => ({ ...current, [filter.column]: value }))}
                            options={[
                                { value: '', label: 'Todos' },
                                ...(filter.type === 'boolean'
                                    ? [
                                          { value: '1', label: 'Sí' },
                                          { value: '0', label: 'No' },
                                      ]
                                    : filter.options.map((option) => ({
                                          value: String(option.id),
                                          label: option.label,
                                      }))),
                            ]}
                        />
                    ) : (
                        <input
                            value={filters[filter.column] ?? ''}
                            onChange={(e) => setFilters((current) => ({ ...current, [filter.column]: e.target.value }))}
                            placeholder="Todos"
                            aria-label={filter.label}
                            className="input py-1.5"
                        />
                    )}
                </div>
            ))}

            {error && (
                <p className="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">
                    {error}
                </p>
            )}

            {summary && !error && (
                <div className={`flex flex-col gap-4 ${loading ? 'opacity-60' : ''}`} aria-busy={loading}>
                    <div className="rounded-md border border-zinc-200 px-3 py-3 dark:border-zinc-800">
                        <div className="text-2xl font-semibold text-zinc-900 dark:text-zinc-50">
                            {number.format(summary.count)}
                        </div>
                        <div className="text-xs text-zinc-500">
                            {summary.count === 1 ? 'registro' : 'registros'} en el periodo
                        </div>
                    </div>

                    {summary.totals.length > 0 && (
                        <dl className="grid grid-cols-2 gap-2">
                            {summary.totals.map((total) => (
                                <div
                                    key={total.column}
                                    className="rounded-md border border-zinc-200 px-3 py-2 dark:border-zinc-800"
                                >
                                    <dt className="truncate text-xs text-zinc-500">Σ {total.label}</dt>
                                    <dd className="text-sm font-semibold text-zinc-900 dark:text-zinc-50">
                                        {number.format(total.value)}
                                    </dd>
                                </div>
                            ))}
                        </dl>
                    )}

                    {summary.group_by && (
                        <div className="flex flex-col gap-2">
                            <h3 className="text-xs font-medium text-zinc-500 uppercase">
                                Por {summary.group_label.toLowerCase()}
                            </h3>
                            {summary.groups.length === 0 && (
                                <p className="text-sm text-zinc-500">Sin registros en el periodo.</p>
                            )}
                            {summary.groups.map((group) => (
                                <div key={group.label} className="flex flex-col gap-1">
                                    <div className="flex items-baseline justify-between gap-2 text-sm">
                                        <span className="truncate text-zinc-800 dark:text-zinc-200">{group.label}</span>
                                        <span className="shrink-0 text-zinc-500">
                                            {number.format(group.count)}
                                            {group.totals.map(
                                                (value, i) =>
                                                    ` · ${number.format(value)} ${summary.totals[i]?.label ?? ''}`,
                                            )}
                                        </span>
                                    </div>
                                    <div className="h-1.5 rounded-full bg-zinc-200 dark:bg-zinc-800">
                                        <div
                                            className="h-full rounded-full bg-accent-500"
                                            style={{ width: `${(group.count / biggest) * 100}%` }}
                                        />
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </div>
            )}

            {!summary && !error && <p className="text-sm text-zinc-500">Calculando…</p>}
        </div>
    );
}

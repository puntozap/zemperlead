import { Head, Link, router, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { useCan } from '@/components/Can';
import RecordValue from '@/components/RecordValue';
import EmptyState from '@/components/window/EmptyState';
import Pagination from '@/components/window/Pagination';
import SearchBox from '@/components/window/SearchBox';
import Window from '@/components/window/Window';
import type { BreadFieldMeta, BreadMeta, Listing } from '@/types';

export interface Props {
    bread: BreadMeta;
    fields: BreadFieldMeta[];
    listing: Listing;
    search: string;
}

export default function Index({ bread, fields, listing, search }: Props) {
    const can = useCan();
    const errors = usePage().props.errors as Record<string, string>;
    const base = `/b/${bread.slug}`;
    const columns = fields.filter((field) => field.in_browse);
    const [query, setQuery] = useState(search);
    const first = useRef(true);

    // The search runs on the server, so every page of results can be reached.
    useEffect(() => {
        if (first.current) {
            first.current = false;
            return;
        }

        const timer = setTimeout(() => {
            router.get(base, query.trim() ? { q: query.trim() } : {}, { preserveState: true, replace: true });
        }, 300);

        return () => clearTimeout(timer);
    }, [query, base]);

    function go(page: number) {
        router.get(base, { ...(search ? { q: search } : {}), page }, { preserveState: true, preserveScroll: true });
    }

    function destroy(id: number, name: string) {
        if (confirm(`¿Eliminar ${bread.singular.toLowerCase()} «${name}»? No se puede deshacer.`)) {
            router.delete(`${base}/${id}`, { preserveScroll: true });
        }
    }

    const titleOf = (id: number, row: Listing['rows'][number]) => {
        const titled = bread.title_column ? row[bread.title_column] : null;

        return titled && !Array.isArray(titled) ? String(titled) : `#${id}`;
    };

    return (
        <>
            <Head title={bread.plural} />

            <Window
                title={bread.plural}
                actions={
                    <>
                        <SearchBox
                            value={query}
                            onChange={setQuery}
                            placeholder={`Buscar en ${bread.plural.toLowerCase()}…`}
                        />
                        {can(bread.slug, 'add') && (
                            <Link href={`${base}/create`} className="btn btn-primary ml-auto shrink-0 py-1.5">
                                Nuevo
                            </Link>
                        )}
                    </>
                }
            >
                {errors.form && (
                    <p className="mb-3 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">{errors.form}</p>
                )}

                {listing.total === 0 ? (
                    search ? (
                        <p className="text-sm text-zinc-500">Ningún registro coincide con «{search}».</p>
                    ) : (
                        <EmptyState
                            title={`Todavía no hay ${bread.plural.toLowerCase()}`}
                            description={`Agrega ${bread.singular.toLowerCase()} para verlo aquí.`}
                        >
                            {can(bread.slug, 'add') && (
                                <Link href={`${base}/create`} className="btn btn-primary px-6 py-3">
                                    Nuevo
                                </Link>
                            )}
                        </EmptyState>
                    )
                ) : (
                    <>
                        <div className="thin-scroll overflow-x-auto rounded-md border border-zinc-200 dark:border-zinc-700">
                            <table className="w-full min-w-max text-left text-sm">
                                <thead className="bg-zinc-50 text-xs text-zinc-500 uppercase dark:bg-zinc-800/60">
                                    <tr>
                                        {columns.map((field) => (
                                            <th key={field.id} className="px-4 py-2 font-semibold">
                                                {field.label}
                                            </th>
                                        ))}
                                        <th className="px-4 py-2" />
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-zinc-200 dark:divide-zinc-700">
                                    {listing.rows.map((row) => (
                                        <tr key={row.id} className="hover:bg-zinc-50 dark:hover:bg-zinc-800/40">
                                            {columns.map((field, index) => (
                                                <td
                                                    key={field.id}
                                                    className="max-w-xs truncate px-4 py-2.5 text-zinc-800 dark:text-zinc-200"
                                                >
                                                    {index === 0 && can(bread.slug, 'read') ? (
                                                        <Link
                                                            href={`${base}/${row.id}`}
                                                            className="font-medium hover:underline"
                                                        >
                                                            <RecordValue row={row} field={field} />
                                                        </Link>
                                                    ) : (
                                                        <RecordValue row={row} field={field} />
                                                    )}
                                                </td>
                                            ))}
                                            <td className="px-4 py-2.5 text-right whitespace-nowrap">
                                                <span className="flex items-center justify-end gap-3">
                                                    {can(bread.slug, 'edit') && (
                                                        <Link
                                                            href={`${base}/${row.id}/edit`}
                                                            className="link pointer-coarse:py-2"
                                                        >
                                                            Editar
                                                        </Link>
                                                    )}
                                                    {can(bread.slug, 'delete') && (
                                                        <button
                                                            type="button"
                                                            onClick={() => destroy(row.id, titleOf(row.id, row))}
                                                            className="pointer-coarse:py-2 text-red-600 underline dark:text-red-400"
                                                        >
                                                            Eliminar
                                                        </button>
                                                    )}
                                                </span>
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>

                        <Pagination
                            page={listing.page}
                            lastPage={listing.last_page}
                            total={listing.total}
                            perPage={listing.per_page}
                            onPage={go}
                        />
                    </>
                )}
            </Window>
        </>
    );
}

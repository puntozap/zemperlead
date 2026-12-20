import { Head, Link, router, usePage } from '@inertiajs/react';

import Select from '../../components/Select';
import EmptyState from '../../components/window/EmptyState';
import Pagination, { usePages } from '../../components/window/Pagination';
import Window from '../../components/window/Window';
import type { TableStatus, Tenant } from '../../types';

interface Props {
    tenants: Tenant[];
    selected: string | null;
    tables: TableStatus[];
    company_url?: string;
}

export default function Index({ tenants, selected, tables, company_url }: Props) {
    const errors = usePage().props.errors as Record<string, string>;
    const company = tenants.find((tenant) => tenant.slug === selected);
    const scope = `tenant=${encodeURIComponent(selected ?? '')}`;
    const paged = usePages(tables, selected ?? '');

    function destroy(table: TableStatus) {
        if (
            confirm(
                `¿Eliminar el LEAD de «${table.name}»? Se quitan sus pantallas, permisos y menú. La tabla y sus datos no se tocan.`,
            )
        ) {
            router.delete(`/breads/${table.bread_id}?${scope}`, { preserveScroll: true });
        }
    }

    return (
        <>
            <Head title="LEAD" />

            <Window
                title="LEAD"
                actions={
                    <>
                        <div className="w-full sm:w-72">
                            <Select
                                name="tenant"
                                defaultValue={selected ?? ''}
                                placeholder="Elige una empresa…"
                                searchable
                                onChange={(slug) => router.get('/breads', slug ? { tenant: slug } : {})}
                                options={tenants.map((tenant) => ({ value: tenant.slug, label: tenant.name }))}
                            />
                        </div>
                        <Link href="/tables/create" className="btn btn-primary ml-auto shrink-0">
                            Crear tabla
                        </Link>
                    </>
                }
            >
                {errors.form && (
                    <p className="mb-3 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">{errors.form}</p>
                )}

                {!company ? (
                    <EmptyState
                        title="Elige una empresa"
                        description="Cada empresa tiene sus propias tablas. Elige una para ver sus tablas y decidir cuáles se vuelven pantallas."
                    />
                ) : tables.length === 0 ? (
                    <p className="text-sm text-zinc-500">Esta empresa no tiene tablas para construir un LEAD.</p>
                ) : (
                    <>
                        <p className="mb-3 text-sm text-zinc-500">
                            Tablas de <strong className="text-zinc-900 dark:text-zinc-100">{company.name}</strong>. Las
                            tablas del sistema no aparecen: nadie puede abrirlas desde un LEAD.
                        </p>
                        <ul className="divide-y divide-zinc-200 rounded-md border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                            {paged.rows.map((table) => (
                                <li
                                    key={table.name}
                                    className="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 px-4 py-3"
                                >
                                    <span className="flex min-w-0 flex-col text-sm">
                                        <span className="font-mono font-medium text-zinc-900 dark:text-zinc-100">
                                            {table.name}
                                        </span>
                                        {!table.eligible && (
                                            <span className="text-xs text-zinc-500">{table.reason}</span>
                                        )}
                                        {table.slug && <span className="text-xs text-zinc-500">/b/{table.slug}</span>}
                                    </span>

                                    <span className="flex items-center gap-3 text-sm">
                                        {table.bread_id ? (
                                            <>
                                                <span className="rounded-full bg-green-50 px-2 py-0.5 text-xs text-green-700 dark:bg-green-900/30 dark:text-green-300">
                                                    Con LEAD
                                                </span>
                                                <a href={`${company_url}/b/${table.slug}`} className="link">
                                                    Abrir
                                                </a>
                                                <Link href={`/breads/${table.bread_id}/edit?${scope}`} className="link">
                                                    Editar
                                                </Link>
                                                <button
                                                    type="button"
                                                    onClick={() => destroy(table)}
                                                    className="text-red-600 underline dark:text-red-400"
                                                >
                                                    Eliminar
                                                </button>
                                            </>
                                        ) : table.eligible ? (
                                            <Link
                                                href={`/breads/create?${scope}&table=${encodeURIComponent(table.name)}`}
                                                className="btn btn-primary px-3 py-1"
                                            >
                                                Crear LEAD
                                            </Link>
                                        ) : (
                                            <span className="rounded-full bg-zinc-100 px-2 py-0.5 text-xs text-zinc-600 dark:bg-zinc-700 dark:text-zinc-300">
                                                No disponible
                                            </span>
                                        )}
                                    </span>
                                </li>
                            ))}
                        </ul>
                        <Pagination {...paged} noun={['tabla', 'tablas']} />
                    </>
                )}
            </Window>
        </>
    );
}

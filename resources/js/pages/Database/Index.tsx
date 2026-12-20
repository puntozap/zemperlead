import { Head, Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { configuring } from '../../components/Busy';
import Select from '../../components/Select';
import EmptyState from '../../components/window/EmptyState';
import Pagination, { usePages } from '../../components/window/Pagination';
import SearchBox from '../../components/window/SearchBox';
import Window from '../../components/window/Window';
import type { DatabaseTable, Tenant } from '../../types';

interface Props {
    tenants: Tenant[];
    selected: string | null;
    tables: DatabaseTable[];
    schema_editable: boolean;
    companies: number;
}

const automatic = ['id', 'created_at', 'updated_at'];

export default function Index({ tenants, selected, tables, schema_editable, companies }: Props) {
    const [search, setSearch] = useState('');
    const [open, setOpen] = useState<string | null>(null);
    const shown = tables.filter((table) => table.name.toLowerCase().includes(search.trim().toLowerCase()));
    const paged = usePages(shown, `${selected}|${search}`);
    const [dropError, setDropError] = useState<string | null>(null);

    const drop = (table: string, column: string) => {
        const typed = window.prompt(
            `Vas a eliminar la columna «${column}» de «${table}» en ${companies === 1 ? '1 empresa' : `${companies} empresas`}. Los datos que tenga se pierden y no se pueden recuperar. Se escribe su migración.\n\nEscribe «${column}» para confirmar.`,
        );
        if (typed === null) {
            return;
        }
        setDropError(null);
        configuring(
            (options) =>
                router.post(
                    '/tables/columns/drop',
                    { table, column, confirm: typed },
                    {
                        ...options,
                        preserveScroll: true,
                        onError: (e) => {
                            options.onError?.(e);
                            setDropError(Object.values(e)[0] ?? 'No se pudo eliminar la columna.');
                        },
                    },
                ),
            'Eliminando la columna en todas las empresas…',
        );
    };

    const dropTable = (table: string) => {
        const typed = window.prompt(
            `Vas a eliminar la tabla «${table}» en ${companies === 1 ? '1 empresa' : `${companies} empresas`}. Se pierden todas sus filas y su LEAD, y no se pueden recuperar. Se escribe su migración.\n\nEscribe «${table}» para confirmar.`,
        );
        if (typed === null) {
            return;
        }
        setDropError(null);
        configuring(
            (options) =>
                router.post(
                    '/tables/drop',
                    { table, confirm: typed },
                    {
                        ...options,
                        preserveScroll: true,
                        onError: (e) => {
                            options.onError?.(e);
                            setDropError(Object.values(e)[0] ?? 'No se pudo eliminar la tabla.');
                        },
                    },
                ),
            'Eliminando la tabla en todas las empresas…',
        );
    };

    return (
        <>
            <Head title="Base de datos" />

            <Window
                title="Base de datos"
                actions={
                    <>
                        <div className="w-full sm:w-72">
                            <Select
                                name="tenant"
                                defaultValue={selected ?? ''}
                                placeholder="Elige una empresa…"
                                searchable
                                onChange={(slug) => router.get('/database', slug ? { tenant: slug } : {})}
                                options={tenants.map((tenant) => ({ value: tenant.slug, label: tenant.name }))}
                            />
                        </div>
                        <SearchBox value={search} onChange={setSearch} placeholder="Buscar tabla…" />
                        <Link href="/tables/create" className="btn btn-primary ml-auto shrink-0">
                            Crear tabla
                        </Link>
                    </>
                }
            >
                {tenants.length === 0 ? (
                    <EmptyState
                        title="Aún no hay empresas"
                        description="Crea una empresa para ver las tablas de su base de datos."
                    />
                ) : tables.length === 0 ? (
                    <EmptyState
                        title="Sin tablas todavía"
                        description="Las empresas nacen solo con las tablas del sistema. Crea la primera tabla y aparecerá aquí y en LEAD."
                    >
                        <Link href="/tables/create" className="btn btn-primary">
                            Crear tabla
                        </Link>
                    </EmptyState>
                ) : (
                    <>
                        {dropError && <p className="error mb-2">{dropError}</p>}
                        <ul className="space-y-2">
                            {paged.rows.map((table) => (
                                <li key={table.name} className="card p-0">
                                    <div className="flex flex-wrap items-center gap-3 px-4 py-3">
                                        <button
                                            type="button"
                                            className="min-w-0 flex-1 text-left"
                                            aria-expanded={open === table.name}
                                            onClick={() => setOpen(open === table.name ? null : table.name)}
                                        >
                                            <span className="font-mono text-sm font-semibold">{table.name}</span>
                                            <span className="ml-3 text-xs text-gray-500">
                                                {table.columns.length} columnas · {table.rows} filas
                                            </span>
                                        </button>
                                        <Link
                                            href={`/tables/columns?table=${encodeURIComponent(table.name)}`}
                                            className="link text-sm"
                                        >
                                            Agregar columnas
                                        </Link>
                                        {schema_editable && (
                                            <button
                                                type="button"
                                                onClick={() => dropTable(table.name)}
                                                className="text-sm text-red-600 hover:underline dark:text-red-400"
                                                aria-label={`Eliminar la tabla ${table.name}`}
                                            >
                                                Eliminar
                                            </button>
                                        )}
                                        {table.bread_id ? (
                                            <Link
                                                href={`/breads/${table.bread_id}/edit?tenant=${selected}`}
                                                className="link text-sm"
                                            >
                                                Con LEAD
                                            </Link>
                                        ) : (
                                            <Link
                                                href={`/breads/create?tenant=${selected}&table=${table.name}`}
                                                className="link text-sm"
                                            >
                                                Crear LEAD
                                            </Link>
                                        )}
                                    </div>
                                    {open === table.name && (
                                        <table className="w-full border-t border-gray-200 text-sm dark:border-white/10">
                                            <tbody>
                                                {table.columns.map((column) => (
                                                    <tr
                                                        key={column.name}
                                                        className="border-b border-gray-100 last:border-0 dark:border-white/5"
                                                    >
                                                        <td className="px-4 py-1.5 font-mono">{column.name}</td>
                                                        <td className="px-4 py-1.5 text-gray-500">{column.type}</td>
                                                        <td className="px-4 py-1.5 text-gray-500">
                                                            {column.nullable ? 'acepta vacío' : 'obligatorio'}
                                                        </td>
                                                        {schema_editable && (
                                                            <td className="px-4 py-1.5 text-right">
                                                                {!automatic.includes(column.name) && (
                                                                    <button
                                                                        type="button"
                                                                        onClick={() => drop(table.name, column.name)}
                                                                        className="text-xs text-red-600 hover:underline dark:text-red-400"
                                                                        aria-label={`Eliminar la columna ${column.name} de ${table.name}`}
                                                                    >
                                                                        Eliminar
                                                                    </button>
                                                                )}
                                                            </td>
                                                        )}
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    )}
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

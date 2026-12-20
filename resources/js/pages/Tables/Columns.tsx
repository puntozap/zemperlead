import { Head, Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { configuring } from '../../components/Busy';
import ColumnRows, { blank, withKey, type Column } from '../../components/ColumnRows';
import EmptyState from '../../components/window/EmptyState';
import Section from '../../components/window/Section';
import Window from '../../components/window/Window';

interface Props {
    enabled: boolean;
    table: string;
    existing: { name: string; type: string; nullable: boolean }[];
    types: string[];
    tables: string[];
    companies: number;
}

export default function Columns({ enabled, table, existing, types, tables, companies }: Props) {
    const form = useForm<{ table: string; columns: Column[] }>({ table, columns: [] });
    const [rows, setRows] = useState(() => [withKey(blank())]);
    const errors = form.errors as Record<string, string | undefined>;
    const [dropError, setDropError] = useState<string | null>(null);

    const drop = (name: string) => {
        const typed = window.prompt(
            `Vas a eliminar la columna «${name}» de «${table}» en ${companies === 1 ? '1 empresa' : `${companies} empresas`}. Los datos que tenga se pierden y no se pueden recuperar.\n\nEscribe «${name}» para confirmar.`,
        );
        if (typed === null) {
            return;
        }
        setDropError(null);
        configuring(
            (options) =>
                router.post(
                    '/tables/columns/drop',
                    { table, column: name, confirm: typed },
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

    const submit = () => {
        form.transform((data) => ({ ...data, columns: rows.map((row) => row.column) }));
        configuring(
            (options) => form.post('/tables/columns', options),
            'Agregando las columnas en todas las empresas…',
        );
    };

    if (!enabled) {
        return (
            <>
                <Head title="Agregar columnas" />
                <Window title="Agregar columnas">
                    <EmptyState
                        title="Aquí no se pueden agregar columnas"
                        description="Agregar columnas escribe su migración en el código, y eso solo se puede donde está el código fuente: en desarrollo. En producción, los cambios llegan con el despliegue."
                    >
                        <Link href="/database" className="link">
                            Volver a Base de datos
                        </Link>
                    </EmptyState>
                </Window>
            </>
        );
    }

    return (
        <>
            <Head title={`Agregar columnas a ${table}`} />

            <Window
                title={`Agregar columnas a «${table}»`}
                aside={
                    <>
                        <Section title="Columnas que ya tiene">
                            <ul className="flex flex-col gap-1 text-sm">
                                {existing.map((column) => (
                                    <li key={column.name} className="flex items-baseline justify-between gap-2">
                                        <span className="font-mono text-zinc-800 dark:text-zinc-200">
                                            {column.name}
                                        </span>
                                        <span className="flex items-baseline gap-2">
                                            <span className="text-xs text-zinc-500">{column.type}</span>
                                            {!['id', 'created_at', 'updated_at'].includes(column.name) && (
                                                <button
                                                    type="button"
                                                    onClick={() => drop(column.name)}
                                                    className="text-xs text-red-600 hover:underline dark:text-red-400"
                                                    aria-label={`Eliminar la columna ${column.name}`}
                                                >
                                                    Eliminar
                                                </button>
                                            )}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                            {dropError && <p className="error mt-2">{dropError}</p>}
                        </Section>
                        <Section title="Qué pasa al agregarlas">
                            <ul className="flex list-disc flex-col gap-1.5 pl-4 text-sm text-zinc-600 dark:text-zinc-400">
                                <li>
                                    Se agregan ahora a la base de{' '}
                                    {companies === 1 ? '1 empresa' : `${companies} empresas`}, sin tocar las columnas ni
                                    los datos que ya hay.
                                </li>
                                <li>
                                    Se escribe su migración en <code>database/tenantmigrations</code>, para que las
                                    empresas nuevas y producción la reciban.
                                </li>
                                <li>
                                    Si la tabla ya tiene un LEAD, edítalo después para mostrar las columnas nuevas.
                                </li>
                            </ul>
                        </Section>
                        <Section title="Ojo">
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Cambiar el tipo de una columna puede borrar datos y se hace con una migración escrita a
                                mano. Eliminar una columna sí se puede desde la lista, pero pierde sus datos para
                                siempre.
                            </p>
                        </Section>
                    </>
                }
                footer={
                    <>
                        <button type="button" onClick={submit} disabled={form.processing} className="btn btn-primary">
                            {form.processing ? 'Agregando…' : 'Agregar columnas y migración'}
                        </button>
                        <Link
                            href="/database"
                            className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                        >
                            Cancelar
                        </Link>
                    </>
                }
            >
                <div className="flex max-w-4xl flex-col gap-3">
                    {errors.table && <p className="error">{errors.table}</p>}
                    <ColumnRows rows={rows} setRows={setRows} types={types} tables={tables} errors={errors} adding />
                </div>
            </Window>
        </>
    );
}

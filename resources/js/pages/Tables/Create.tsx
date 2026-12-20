import { Head, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';

import { configuring } from '../../components/Busy';
import ColumnRows, { blank, withKey, type Column } from '../../components/ColumnRows';
import EmptyState from '../../components/window/EmptyState';
import Section from '../../components/window/Section';
import Window from '../../components/window/Window';

interface Props {
    enabled: boolean;
    types: string[];
    tables: string[];
    companies: number;
}

export default function Create({ enabled, types, tables, companies }: Props) {
    const form = useForm<{ name: string; columns: Column[] }>({ name: '', columns: [] });
    const [rows, setRows] = useState(() => [withKey(blank())]);
    const errors = form.errors as Record<string, string | undefined>;

    const submit = () => {
        form.transform((data) => ({ ...data, columns: rows.map((row) => row.column) }));
        configuring((options) => form.post('/tables', options), 'Creando la tabla en todas las empresas…');
    };

    if (!enabled) {
        return (
            <>
                <Head title="Crear tabla" />
                <Window title="Crear tabla">
                    <EmptyState
                        title="Aquí no se pueden crear tablas"
                        description="Crear una tabla escribe su migración en el código, y eso solo se puede donde está el código fuente: en desarrollo. En producción, las tablas llegan con el despliegue."
                    >
                        <Link href="/breads" className="link">
                            Volver a LEAD
                        </Link>
                    </EmptyState>
                </Window>
            </>
        );
    }

    return (
        <>
            <Head title="Crear tabla" />

            <Window
                title="Crear tabla"
                aside={
                    <>
                        <Section title="Qué pasa al crearla">
                            <ul className="flex list-disc flex-col gap-1.5 pl-4 text-sm text-zinc-600 dark:text-zinc-400">
                                <li>
                                    Se crea ahora en la base de{' '}
                                    {companies === 1 ? '1 empresa' : `${companies} empresas`}.
                                </li>
                                <li>
                                    Se escribe su migración en <code>database/tenantmigrations</code> y se registra en
                                    la lista, para que las empresas nuevas y producción la reciban.
                                </li>
                                <li>
                                    Cada tabla lleva sola un <code>id</code> y las fechas de creación y cambio.
                                </li>
                                <li>Después aparece en LEAD, lista para crear su pantalla.</li>
                            </ul>
                        </Section>
                        <Section title="Ojo">
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Una tabla creada no se edita desde aquí: un cambio posterior es otra migración. El
                                servidor de desarrollo se reinicia solo al detectar el archivo nuevo.
                            </p>
                        </Section>
                    </>
                }
                footer={
                    <>
                        <button type="button" onClick={submit} disabled={form.processing} className="btn btn-primary">
                            {form.processing ? 'Creando…' : 'Crear tabla y migración'}
                        </button>
                        <Link
                            href="/breads"
                            className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                        >
                            Cancelar
                        </Link>
                    </>
                }
            >
                <div className="flex max-w-4xl flex-col gap-6">
                    <div className="flex max-w-sm flex-col gap-1">
                        <label htmlFor="table-name" className="label">
                            Nombre de la tabla
                        </label>
                        <input
                            id="table-name"
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.target.value)}
                            autoFocus
                            autoComplete="off"
                            placeholder="pagos"
                            className="input"
                        />
                        {errors.name ? (
                            <p className="error">{errors.name}</p>
                        ) : (
                            <p className="text-xs text-zinc-500">Minúsculas, números y guion bajo. Ejemplo: pagos</p>
                        )}
                    </div>

                    <ColumnRows rows={rows} setRows={setRows} types={types} tables={tables} errors={errors} />
                </div>
            </Window>
        </>
    );
}

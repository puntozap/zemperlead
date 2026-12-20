import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import EmptyState from '../../components/window/EmptyState';
import Pagination, { usePages } from '../../components/window/Pagination';
import SearchBox from '../../components/window/SearchBox';
import Segmented from '../../components/window/Segmented';
import Window from '../../components/window/Window';
import type { Tenant } from '../../types';

type Filter = 'all' | 'active' | 'inactive';

/** The company's address: the same host as the central site, with its slug in front. */
function address(slug: string) {
    return `${window.location.protocol}//${slug}.${window.location.host}`;
}

export default function Index({ tenants }: { tenants: Tenant[] }) {
    const [filter, setFilter] = useState<Filter>('all');
    const [query, setQuery] = useState('');
    const needle = query.trim().toLowerCase();
    const shown = tenants.filter(
        (tenant) =>
            (filter === 'all' || (filter === 'active') === tenant.active) &&
            (tenant.name.toLowerCase().includes(needle) || tenant.slug.includes(needle)),
    );

    const paged = usePages(shown, `${filter}|${needle}`);

    return (
        <>
            <Head title="Empresas" />

            <Window
                title="Empresas"
                actions={
                    <>
                        <Segmented
                            label="Mostrar"
                            value={filter}
                            onChange={setFilter}
                            options={[
                                { value: 'all', label: 'Todas' },
                                { value: 'active', label: 'Activas' },
                                { value: 'inactive', label: 'Inactivas' },
                            ]}
                        />
                        <SearchBox value={query} onChange={setQuery} placeholder="Buscar una empresa…" />
                        <Link href="/tenants/create" className="btn btn-primary ml-auto shrink-0 py-1.5">
                            Nueva empresa
                        </Link>
                    </>
                }
            >
                {tenants.length === 0 ? (
                    <EmptyState
                        title="Todavía no hay empresas"
                        description="Cada empresa tiene su propia base de datos, sus roles y su menú. Crea la primera."
                    >
                        <Link href="/tenants/create" className="btn btn-primary px-6 py-3">
                            Nueva empresa
                        </Link>
                    </EmptyState>
                ) : shown.length === 0 ? (
                    <p className="text-sm text-zinc-500">Ninguna empresa coincide con el filtro.</p>
                ) : (
                    <ul className="divide-y divide-zinc-200 rounded-md border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                        {paged.rows.map((tenant) => (
                            <li key={tenant.id} className="flex items-center justify-between gap-3 px-4 py-3">
                                <span className={`flex flex-col text-sm ${tenant.active ? '' : 'opacity-60'}`}>
                                    <span className="font-medium text-zinc-900 dark:text-zinc-100">{tenant.name}</span>
                                    <a
                                        href={address(tenant.slug)}
                                        target="_blank"
                                        rel="noreferrer"
                                        className="link text-xs"
                                    >
                                        {tenant.slug}.{window.location.host}
                                    </a>
                                </span>

                                <span className="flex items-center gap-3 text-sm">
                                    <span
                                        className={`rounded-full px-2 py-0.5 text-xs ${
                                            tenant.active
                                                ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-300'
                                                : 'bg-zinc-100 text-zinc-600 dark:bg-zinc-700 dark:text-zinc-300'
                                        }`}
                                    >
                                        {tenant.active ? 'Activa' : 'Inactiva'}
                                    </span>
                                    <Link href={`/tenants/${tenant.id}/assistant`} className="link">
                                        Asistente
                                    </Link>
                                    <Link href={`/tenants/${tenant.id}/edit`} className="link">
                                        Editar
                                    </Link>
                                </span>
                            </li>
                        ))}
                    </ul>
                )}

                {shown.length > 0 && <Pagination {...paged} noun={['empresa', 'empresas']} />}
            </Window>
        </>
    );
}

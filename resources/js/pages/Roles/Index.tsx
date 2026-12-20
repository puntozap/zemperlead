import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { useCan } from '../../components/Can';
import Pagination, { usePages } from '../../components/window/Pagination';
import SearchBox from '../../components/window/SearchBox';
import Window from '../../components/window/Window';
import type { Role } from '../../types';

interface Props {
    roles: Role[];
    protectedSlug: string;
}

export default function Index({ roles, protectedSlug }: Props) {
    const can = useCan();
    const errors = usePage().props.errors as Record<string, string>;
    const [query, setQuery] = useState('');
    const shown = roles.filter((role) => role.name.toLowerCase().includes(query.trim().toLowerCase()));

    const paged = usePages(shown, query.trim().toLowerCase());

    function destroy(role: Role) {
        if (confirm(`¿Eliminar el rol "${role.name}"?`)) {
            router.delete(`/roles/${role.id}`);
        }
    }

    return (
        <>
            <Head title="Roles" />

            <Window
                title="Roles"
                actions={
                    <>
                        <SearchBox value={query} onChange={setQuery} placeholder="Buscar un rol…" />
                        {can('roles', 'add') && (
                            <Link href="/roles/create" className="btn btn-primary ml-auto shrink-0 py-1.5">
                                Nuevo rol
                            </Link>
                        )}
                    </>
                }
            >
                {errors.role && (
                    <p className="mb-3 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">{errors.role}</p>
                )}

                {shown.length === 0 ? (
                    <p className="text-sm text-zinc-500">Ningún rol coincide con «{query}».</p>
                ) : (
                    <ul className="divide-y divide-zinc-200 rounded-md border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                        {paged.rows.map((role) => (
                            <li key={role.id} className="flex items-center justify-between px-4 py-3">
                                <span className="text-sm text-zinc-900 dark:text-zinc-100">
                                    {role.name}
                                    {role.slug === protectedSlug && (
                                        <span className="ml-2 text-xs text-zinc-500">Protegido</span>
                                    )}
                                </span>

                                {role.slug !== protectedSlug && (
                                    <span className="flex gap-3 text-sm">
                                        {can('roles', 'edit') && (
                                            <Link href={`/roles/${role.id}/edit`} className="link">
                                                Editar
                                            </Link>
                                        )}
                                        {can('roles', 'delete') && (
                                            <button
                                                type="button"
                                                onClick={() => destroy(role)}
                                                className="text-red-600 underline dark:text-red-400"
                                            >
                                                Eliminar
                                            </button>
                                        )}
                                    </span>
                                )}
                            </li>
                        ))}
                    </ul>
                )}

                {shown.length > 0 && <Pagination {...paged} noun={['rol', 'roles']} />}
            </Window>
        </>
    );
}

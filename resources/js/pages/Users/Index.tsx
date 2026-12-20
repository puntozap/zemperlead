import { Head, Link, router, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { useCan } from '../../components/Can';
import EmptyState from '../../components/window/EmptyState';
import Pagination, { usePages } from '../../components/window/Pagination';
import SearchBox from '../../components/window/SearchBox';
import Segmented from '../../components/window/Segmented';
import Window from '../../components/window/Window';
import type { CompanyUser, Role, SharedProps } from '../../types';

interface Props {
    users: CompanyUser[];
    roles: Role[];
    /** The roles each user holds besides their main one, by user id. */
    extraRoles: Record<string, number[]>;
}

export default function Index({ users, roles, extraRoles }: Props) {
    const can = useCan();
    const me = usePage<SharedProps>().props.auth.user;
    const errors = usePage().props.errors as Record<string, string>;
    const [query, setQuery] = useState('');
    const [roleId, setRoleId] = useState('all');

    const roleName = (id: number | null) => roles.find((role) => role.id === id)?.name ?? 'Sin rol';
    const needle = query.trim().toLowerCase();
    const shown = users.filter(
        (user) =>
            (roleId === 'all' ||
                String(user.role_id) === roleId ||
                (extraRoles[user.id] ?? []).includes(Number(roleId))) &&
            (user.name.toLowerCase().includes(needle) || user.email.toLowerCase().includes(needle)),
    );

    const paged = usePages(shown, `${roleId}|${needle}`);

    function destroy(user: CompanyUser) {
        if (confirm(`¿Eliminar a «${user.name}»? Ya no podrá entrar.`)) {
            router.delete(`/users/${user.id}`, { preserveScroll: true });
        }
    }

    return (
        <>
            <Head title="Usuarios" />

            <Window
                title="Usuarios"
                actions={
                    <>
                        <Segmented
                            label="Rol"
                            value={roleId}
                            onChange={setRoleId}
                            options={[
                                { value: 'all', label: 'Todos' },
                                ...roles.map((role) => ({ value: String(role.id), label: role.name })),
                            ]}
                        />
                        <SearchBox value={query} onChange={setQuery} placeholder="Buscar por nombre o correo…" />
                        {can('users', 'add') && (
                            <Link href="/users/create" className="btn btn-primary ml-auto shrink-0 py-1.5">
                                Nuevo usuario
                            </Link>
                        )}
                    </>
                }
            >
                {errors.user && (
                    <p className="mb-3 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">{errors.user}</p>
                )}

                {users.length === 0 ? (
                    <EmptyState title="Todavía no hay usuarios" description="Crea el primero y dale un rol.">
                        {can('users', 'add') && (
                            <Link href="/users/create" className="btn btn-primary px-6 py-3">
                                Nuevo usuario
                            </Link>
                        )}
                    </EmptyState>
                ) : shown.length === 0 ? (
                    <p className="text-sm text-zinc-500">Ningún usuario coincide con el filtro.</p>
                ) : (
                    <ul className="divide-y divide-zinc-200 rounded-md border border-zinc-200 dark:divide-zinc-700 dark:border-zinc-700">
                        {paged.rows.map((user) => (
                            <li key={user.id} className="flex items-center justify-between gap-3 px-4 py-3">
                                <span className="flex min-w-0 flex-col text-sm">
                                    <span className="truncate font-medium text-zinc-900 dark:text-zinc-100">
                                        {user.name}
                                        {user.id === me?.id && (
                                            <span className="ml-2 text-xs font-normal text-zinc-500">Tú</span>
                                        )}
                                    </span>
                                    <span className="truncate text-xs text-zinc-500">{user.email}</span>
                                </span>

                                <span className="flex shrink-0 items-center gap-3 text-sm">
                                    <span className="flex flex-wrap justify-end gap-1">
                                        <span className="rounded-full bg-accent-500/20 px-2 py-0.5 text-xs font-medium text-zinc-800 dark:text-zinc-100">
                                            {roleName(user.role_id)}
                                        </span>
                                        {(extraRoles[user.id] ?? []).map((id) => (
                                            <span
                                                key={id}
                                                className="rounded-full bg-zinc-100 px-2 py-0.5 text-xs text-zinc-600 dark:bg-zinc-700 dark:text-zinc-300"
                                            >
                                                {roleName(id)}
                                            </span>
                                        ))}
                                    </span>
                                    {can('users', 'edit') && (
                                        <Link href={`/users/${user.id}/edit`} className="link">
                                            Editar
                                        </Link>
                                    )}
                                    {can('users', 'delete') && user.id !== me?.id && (
                                        <button
                                            type="button"
                                            onClick={() => destroy(user)}
                                            className="text-red-600 underline dark:text-red-400"
                                        >
                                            Eliminar
                                        </button>
                                    )}
                                </span>
                            </li>
                        ))}
                    </ul>
                )}

                {shown.length > 0 && <Pagination {...paged} noun={['usuario', 'usuarios']} />}
            </Window>
        </>
    );
}

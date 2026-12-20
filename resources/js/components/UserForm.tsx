import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';

import type { CompanyUser, Role } from '../types';
import Select from './Select';
import Section from './window/Section';
import Window from './window/Window';

interface Props {
    title: string;
    action: string;
    method: 'post' | 'put';
    submit: string;
    roles: Role[];
    user?: CompanyUser;
    /** The roles the user holds besides their main one. */
    extraRoleIds?: number[];
}

export default function UserForm({ title, action, method, submit, roles, user, extraRoleIds = [] }: Props) {
    const editing = user !== undefined;
    const [main, setMain] = useState(user?.role_id ? String(user.role_id) : '');
    // The Administrador role is only ever a main role, and the main one needs no repeating.
    const extras = roles.filter((role) => role.slug !== 'admin');

    return (
        <Form action={action} method={method} className="contents">
            {({ errors, processing }) => (
                <Window
                    title={title}
                    aside={
                        <>
                            <Section title="Rol">
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="role_id" className="label">
                                        Rol en la empresa
                                    </label>
                                    <Select
                                        id="role_id"
                                        name="role_id"
                                        defaultValue={main}
                                        onChange={setMain}
                                        placeholder="Elige un rol…"
                                        options={roles.map((role) => ({ value: String(role.id), label: role.name }))}
                                    />
                                    {errors.role_id && <p className="error">{errors.role_id}</p>}
                                </div>
                                <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                    El rol decide qué puede hacer. Solo un administrador puede dar el rol Administrador.
                                </p>
                            </Section>
                            <Section title="Roles adicionales">
                                <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                    Además del principal, el usuario puede tener otros. Puede hacer todo lo que permita
                                    cualquiera de ellos.
                                </p>
                                <div className="flex flex-col gap-2" role="group" aria-label="Roles adicionales">
                                    {extras.map((role) => (
                                        <label
                                            key={role.id}
                                            className={`flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300 ${
                                                String(role.id) === main ? 'opacity-50' : ''
                                            }`}
                                        >
                                            <input
                                                type="checkbox"
                                                name="role_ids[]"
                                                value={role.id}
                                                defaultChecked={extraRoleIds.includes(role.id)}
                                                disabled={String(role.id) === main}
                                                className="checkbox"
                                            />
                                            {role.name}
                                            {String(role.id) === main && (
                                                <span className="text-xs text-zinc-500">(principal)</span>
                                            )}
                                        </label>
                                    ))}
                                </div>
                                {errors.role_ids && <p className="error">{errors.role_ids}</p>}
                            </Section>
                        </>
                    }
                    footer={
                        <>
                            <button type="submit" disabled={processing} className="btn btn-primary">
                                {submit}
                            </button>
                            <Link
                                href="/users"
                                className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                            >
                                Cancelar
                            </Link>
                        </>
                    }
                >
                    <div className="flex max-w-md flex-col gap-4">
                        {errors.user && <p className="error">{errors.user}</p>}

                        <div className="flex flex-col gap-1">
                            <label htmlFor="name" className="label">
                                Nombre
                            </label>
                            <input id="name" name="name" defaultValue={user?.name} autoFocus className="input" />
                            {errors.name && <p className="error">{errors.name}</p>}
                        </div>

                        <div className="flex flex-col gap-1">
                            <label htmlFor="email" className="label">
                                Correo
                            </label>
                            <input id="email" name="email" type="email" defaultValue={user?.email} className="input" />
                            {errors.email && <p className="error">{errors.email}</p>}
                        </div>

                        <div className="flex flex-col gap-1">
                            <label htmlFor="password" className="label">
                                {editing ? 'Nueva contraseña (opcional)' : 'Contraseña'}
                            </label>
                            <input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                className="input"
                            />
                            <p className="text-xs text-zinc-500">
                                {editing ? 'Déjala vacía para conservar la actual. ' : ''}Al menos 8 caracteres.
                            </p>
                            {errors.password && <p className="error">{errors.password}</p>}
                        </div>
                    </div>
                </Window>
            )}
        </Form>
    );
}

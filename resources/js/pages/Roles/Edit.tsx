import { Head, Link, useForm } from '@inertiajs/react';

import Section from '../../components/window/Section';
import Window from '../../components/window/Window';
import { actionLabels, type Action, type Resource, type Role } from '../../types';

interface Props {
    role: Role;
    protected: boolean;
    resources: Resource[];
    actions: Action[];
    matrix: Record<string, Action[]>;
}

export default function Edit({ role, protected: locked, resources, actions, matrix }: Props) {
    const form = useForm({ name: role.name, permissions: matrix });

    function toggle(resource: string, action: Action, checked: boolean) {
        const current = form.data.permissions[resource] ?? [];

        form.setData('permissions', {
            ...form.data.permissions,
            [resource]: checked ? [...current, action] : current.filter((a) => a !== action),
        });
    }

    return (
        <>
            <Head title={`Rol ${role.name}`} />

            <form
                onSubmit={(event) => {
                    event.preventDefault();
                    form.put(`/roles/${role.id}`);
                }}
                className="contents"
            >
                <Window
                    title={`Rol ${role.name}`}
                    aside={
                        <Section title="Rol">
                            <div className="flex flex-col gap-1">
                                <label htmlFor="name" className="label">
                                    Nombre
                                </label>
                                <input
                                    id="name"
                                    value={form.data.name}
                                    disabled={locked}
                                    onChange={(event) => form.setData('name', event.target.value)}
                                    className="input"
                                />
                                {form.errors.name && <p className="error">{form.errors.name}</p>}
                            </div>
                            {locked && (
                                <p className="text-sm text-zinc-500">
                                    El rol Administrador está protegido: siempre puede hacerlo todo.
                                </p>
                            )}
                        </Section>
                    }
                    footer={
                        <>
                            {!locked && (
                                <button type="submit" disabled={form.processing} className="btn btn-primary">
                                    Guardar
                                </button>
                            )}
                            <Link
                                href="/roles"
                                className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                            >
                                Volver
                            </Link>
                        </>
                    }
                >
                    <div className="overflow-x-auto rounded-md border border-zinc-200 dark:border-zinc-700">
                        <table className="w-full text-left text-sm">
                            <thead className="bg-zinc-50 text-zinc-600 dark:bg-zinc-900 dark:text-zinc-400">
                                <tr>
                                    <th className="px-4 py-2 font-medium">Recurso</th>
                                    {actions.map((action) => (
                                        <th key={action} className="px-4 py-2 text-center font-medium">
                                            {actionLabels[action]}
                                        </th>
                                    ))}
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-zinc-200 dark:divide-zinc-700">
                                {resources.map((resource) => (
                                    <tr key={resource.key}>
                                        <td className="px-4 py-2 text-zinc-900 dark:text-zinc-100">{resource.label}</td>
                                        {actions.map((action) => (
                                            <td key={action} className="px-4 py-2 text-center">
                                                <input
                                                    type="checkbox"
                                                    className="checkbox"
                                                    aria-label={`${actionLabels[action]} ${resource.label}`}
                                                    disabled={locked}
                                                    checked={
                                                        form.data.permissions[resource.key]?.includes(action) ?? false
                                                    }
                                                    onChange={(event) =>
                                                        toggle(resource.key, action, event.target.checked)
                                                    }
                                                />
                                            </td>
                                        ))}
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>

                    {form.errors.permissions && <p className="error mt-3">{form.errors.permissions}</p>}
                </Window>
            </form>
        </>
    );
}

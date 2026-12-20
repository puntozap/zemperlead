import { Form, Head, Link } from '@inertiajs/react';

import Section from '../../components/window/Section';
import Window from '../../components/window/Window';

const fields = [
    { name: 'name', label: 'Nombre de la empresa', type: 'text', autoFocus: true },
    { name: 'slug', label: 'Subdominio', type: 'text', hint: 'Minúsculas, números y guiones. Ejemplo: sol' },
    { name: 'admin_name', label: 'Nombre del administrador (opcional)', type: 'text' },
    { name: 'admin_email', label: 'Correo del administrador', type: 'email' },
    { name: 'admin_password', label: 'Contraseña del administrador', type: 'password', hint: 'Al menos 8 caracteres' },
] as const;

export default function Create() {
    return (
        <>
            <Head title="Nueva empresa" />

            <Form action="/tenants" method="post" className="contents">
                {({ errors, processing }) => (
                    <Window
                        title="Nueva empresa"
                        aside={
                            <Section title="Qué se crea">
                                <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                    Su propia base de datos, los roles Administrador y Residente, el menú inicial y la
                                    cuenta del administrador.
                                </p>
                            </Section>
                        }
                        footer={
                            <>
                                <button type="submit" disabled={processing} className="btn btn-primary">
                                    {processing ? 'Creando…' : 'Crear empresa'}
                                </button>
                                <Link
                                    href="/tenants"
                                    className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                                >
                                    Cancelar
                                </Link>
                            </>
                        }
                    >
                        <div className="flex max-w-md flex-col gap-4">
                            {fields.map((field) => (
                                <div key={field.name} className="flex flex-col gap-1">
                                    <label htmlFor={field.name} className="label">
                                        {field.label}
                                    </label>
                                    <input
                                        id={field.name}
                                        name={field.name}
                                        type={field.type}
                                        autoFocus={'autoFocus' in field}
                                        autoComplete={field.type === 'password' ? 'new-password' : 'off'}
                                        className="input"
                                    />
                                    {'hint' in field && !errors[field.name] && (
                                        <p className="text-xs text-zinc-500">{field.hint}</p>
                                    )}
                                    {errors[field.name] && <p className="error">{errors[field.name]}</p>}
                                </div>
                            ))}
                        </div>
                    </Window>
                )}
            </Form>
        </>
    );
}

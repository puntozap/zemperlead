import { Form, Head, Link } from '@inertiajs/react';

const fields = [
    { name: 'name', label: 'Nombre de tu empresa', type: 'text', autoFocus: true },
    { name: 'slug', label: 'Subdominio', type: 'text', hint: 'Minúsculas, números y guiones. Ejemplo: sol' },
    { name: 'admin_name', label: 'Tu nombre (opcional)', type: 'text' },
    { name: 'admin_email', label: 'Tu correo', type: 'email' },
    { name: 'admin_password', label: 'Contraseña', type: 'password', hint: 'Al menos 8 caracteres' },
] as const;

export default function Register() {
    return (
        <>
            <Head title="Crear empresa" />

            <h1 className="mb-1 text-lg font-semibold text-zinc-900 dark:text-zinc-50">Crear tu empresa</h1>
            <p className="mb-4 text-sm text-zinc-500">Tendrás tu propio espacio, con tus usuarios, roles y menú.</p>

            <Form action="/auth/register" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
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

                        <button type="submit" disabled={processing} className="btn btn-primary">
                            {processing ? 'Creando tu empresa…' : 'Crear empresa'}
                        </button>
                    </>
                )}
            </Form>

            <p className="mt-4 text-center text-sm text-zinc-500">
                ¿Ya tienes una?{' '}
                <Link href="/auth/login" className="link">
                    Inicia sesión
                </Link>
            </p>
        </>
    );
}

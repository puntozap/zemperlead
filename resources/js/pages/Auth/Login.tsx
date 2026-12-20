import { Form, Head, Link, usePage } from '@inertiajs/react';

import type { SharedProps } from '../../types';

export default function Login() {
    const { central } = usePage<SharedProps>().props;

    return (
        <>
            <Head title="Iniciar sesión" />

            <h1 className="mb-4 text-lg font-semibold text-zinc-900 dark:text-zinc-50">Iniciar sesión</h1>

            <Form action="/auth/login" method="post" resetOnSuccess={['password']} className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <div className="flex flex-col gap-1">
                            <label htmlFor="email" className="label">
                                Correo
                            </label>
                            <input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="username"
                                autoFocus
                                className="input"
                            />
                            {errors.email && <p className="error">{errors.email}</p>}
                        </div>

                        <div className="flex flex-col gap-1">
                            <label htmlFor="password" className="label">
                                Contraseña
                            </label>
                            <input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                className="input"
                            />
                            {errors.password && <p className="error">{errors.password}</p>}
                        </div>

                        <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                            <input type="checkbox" name="remember" value="1" className="checkbox" />
                            Recordarme
                        </label>

                        <button type="submit" disabled={processing} className="btn btn-primary">
                            Entrar
                        </button>
                    </>
                )}
            </Form>

            {central && (
                <p className="mt-4 text-center text-sm text-zinc-500">
                    ¿Aún no tienes empresa?{' '}
                    <Link href="/auth/register" className="link">
                        Créala
                    </Link>
                </p>
            )}
        </>
    );
}

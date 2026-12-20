import { Form, Head, Link } from '@inertiajs/react';

import Section from '../../components/window/Section';
import Window from '../../components/window/Window';

export default function Create() {
    return (
        <>
            <Head title="Nuevo rol" />

            <Form action="/roles" method="post" className="contents">
                {({ errors, processing }) => (
                    <Window
                        title="Nuevo rol"
                        aside={
                            <Section title="Acerca de los roles">
                                <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                    Un rol nuevo empieza sin permisos. Al crearlo, eliges qué puede hacer con cada
                                    recurso.
                                </p>
                            </Section>
                        }
                        footer={
                            <>
                                <button type="submit" disabled={processing} className="btn btn-primary">
                                    Crear rol
                                </button>
                                <Link
                                    href="/roles"
                                    className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                                >
                                    Cancelar
                                </Link>
                            </>
                        }
                    >
                        <div className="flex max-w-sm flex-col gap-1">
                            <label htmlFor="name" className="label">
                                Nombre
                            </label>
                            <input id="name" name="name" autoFocus className="input" />
                            {errors.name && <p className="error">{errors.name}</p>}
                        </div>
                    </Window>
                )}
            </Form>
        </>
    );
}

import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

import ColorField from '../../components/ColorField';
import Select from '../../components/Select';
import ThemePreview from '../../components/ThemePreview';
import Section from '../../components/window/Section';
import Window from '../../components/window/Window';
import type { Tenant, Theme } from '../../types';

interface Props {
    tenant: Tenant;
    palette: Theme;
    defaults: Theme;
}

/** The form's fields, in the order they are shown, with the name the server reads. */
const groups = [
    { title: 'Marca', fields: [{ name: 'accent', label: 'Color principal', path: ['accent'] }] },
    {
        title: 'Modo claro',
        fields: [
            { name: 'light_panel', label: 'Paneles y cabeceras', path: ['light', 'panel'] },
            { name: 'light_shell', label: 'Marco (barras)', path: ['light', 'shell'] },
            { name: 'light_border', label: 'Bordes', path: ['light', 'border'] },
            { name: 'light_text', label: 'Texto', path: ['light', 'text'] },
        ],
    },
    {
        title: 'Modo oscuro',
        fields: [
            { name: 'dark_background', label: 'Fondo', path: ['dark', 'background'] },
            { name: 'dark_card', label: 'Tarjetas', path: ['dark', 'card'] },
            { name: 'dark_shell', label: 'Marco (barras)', path: ['dark', 'shell'] },
            { name: 'dark_border', label: 'Bordes', path: ['dark', 'border'] },
            { name: 'dark_text', label: 'Texto', path: ['dark', 'text'] },
        ],
    },
] as const;

type Values = Record<string, string>;

const read = (theme: Theme, path: readonly string[]) =>
    path.reduce<unknown>((node, key) => (node as Record<string, unknown>)[key], theme) as string;

function toTheme(values: Values, defaults: Theme): Theme {
    const pick = (name: string, path: readonly string[]) => values[name] || read(defaults, path);

    return {
        accent: pick('accent', ['accent']),
        light: {
            panel: pick('light_panel', ['light', 'panel']),
            shell: pick('light_shell', ['light', 'shell']),
            border: pick('light_border', ['light', 'border']),
            text: pick('light_text', ['light', 'text']),
        },
        dark: {
            background: pick('dark_background', ['dark', 'background']),
            card: pick('dark_card', ['dark', 'card']),
            shell: pick('dark_shell', ['dark', 'shell']),
            border: pick('dark_border', ['dark', 'border']),
            text: pick('dark_text', ['dark', 'text']),
        },
    };
}

export default function Edit({ tenant, palette, defaults }: Props) {
    const [values, setValues] = useState<Values>(() =>
        Object.fromEntries(
            groups.flatMap((group) => group.fields.map((field) => [field.name, read(palette, field.path)])),
        ),
    );
    const set = (name: string, value: string) => setValues((current) => ({ ...current, [name]: value }));
    const reset = () => setValues(Object.fromEntries(Object.keys(values).map((name) => [name, ''])));

    return (
        <>
            <Head title={`Editar ${tenant.name}`} />

            <Form action={`/tenants/${tenant.id}`} method="put" className="contents">
                {({ errors, processing }) => (
                    <Window
                        title={`Editar «${tenant.name}»`}
                        aside={
                            <>
                                <Section title="Subdominio">
                                    <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                        <strong>{tenant.slug}</strong> no se puede cambiar, porque da nombre a su base
                                        de datos.
                                    </p>
                                </Section>
                                <Section title="Asistente de IA">
                                    <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                        El chat con inteligencia artificial de esta empresa se configura aparte.
                                    </p>
                                    <Link
                                        href={`/tenants/${tenant.id}/assistant`}
                                        className="btn border border-zinc-300 text-center text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                                    >
                                        Configurar asistente
                                    </Link>
                                </Section>
                                <Section title="Colores">
                                    <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                        Solo el superadmin los cambia. Aplican a todo el sistema de esta empresa,
                                        incluido su inicio de sesión. Un campo vacío usa el color por defecto.
                                    </p>
                                    <button
                                        type="button"
                                        onClick={reset}
                                        className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                                    >
                                        Restablecer colores
                                    </button>
                                </Section>
                            </>
                        }
                        footer={
                            <>
                                <button type="submit" disabled={processing} className="btn btn-primary">
                                    Guardar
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
                        <div className="flex max-w-3xl flex-col gap-6">
                            <div className="flex max-w-md flex-col gap-4">
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="name" className="label">
                                        Nombre de la empresa
                                    </label>
                                    <input
                                        id="name"
                                        name="name"
                                        defaultValue={tenant.name}
                                        autoFocus
                                        className="input"
                                    />
                                    {errors.name && <p className="error">{errors.name}</p>}
                                </div>

                                <div className="flex flex-col gap-1">
                                    <label htmlFor="form_columns" className="label">
                                        Columnas de los formularios
                                    </label>
                                    <Select
                                        id="form_columns"
                                        name="form_columns"
                                        defaultValue={tenant.form_columns === 2 ? '2' : '1'}
                                        options={[
                                            { value: '1', label: 'Una columna' },
                                            { value: '2', label: 'Dos columnas' },
                                        ]}
                                    />
                                    <p className="text-xs text-zinc-500">
                                        En las pantallas de crear y editar de sus LEAD. Los textos largos y las listas
                                        de varios valores ocupan siempre el ancho completo.
                                    </p>
                                    {errors.form_columns && <p className="error">{errors.form_columns}</p>}
                                </div>

                                <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                                    <input
                                        type="checkbox"
                                        name="active"
                                        value="1"
                                        defaultChecked={tenant.active}
                                        className="checkbox"
                                    />
                                    Activa (si la desactivas, nadie entra a su subdominio)
                                </label>
                            </div>

                            <ThemePreview theme={toTheme(values, defaults)} />

                            <div className="grid grid-cols-1 gap-6 md:grid-cols-3">
                                {groups.map((group) => (
                                    <fieldset key={group.title} className="flex flex-col gap-3">
                                        <legend className="panel-title mb-2">{group.title}</legend>
                                        {group.fields.map((field) => (
                                            <ColorField
                                                key={field.name}
                                                name={field.name}
                                                label={field.label}
                                                value={values[field.name]}
                                                fallback={read(defaults, field.path)}
                                                error={errors[field.name]}
                                                onChange={(value) => set(field.name, value)}
                                            />
                                        ))}
                                    </fieldset>
                                ))}
                            </div>
                        </div>
                    </Window>
                )}
            </Form>
        </>
    );
}

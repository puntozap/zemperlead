import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { BRAND, resolveColor } from '../lib/color';
import { menuIcons, type MenuIcon, type MenuItem, type Resource, type SharedProps } from '../types';
import Icon from './Icon';
import ColorSwatches from './ColorSwatches';
import Select from './Select';
import Section from './window/Section';
import Window from './window/Window';

interface Props {
    title: string;
    action: string;
    method: 'post' | 'put';
    submit: string;
    icons: readonly string[];
    resources: Resource[];
    groups: MenuItem[];
    item?: MenuItem;
}

export default function MenuItemForm({ title, action, method, submit, icons, resources, groups, item }: Props) {
    const [icon, setIcon] = useState<string>(item?.icon ?? 'folder');
    const { theme } = usePage<SharedProps>().props;
    const [color, setColor] = useState<string>(item?.color ?? BRAND);
    const shown = resolveColor(color, theme.accent);
    const preview = (menuIcons as readonly string[]).includes(icon) ? (icon as MenuIcon) : 'folder';

    return (
        <Form action={action} method={method} className="contents">
            {({ errors, processing }) => (
                <Window
                    title={title}
                    aside={
                        <>
                            <Section title="Aspecto">
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="icon" className="label">
                                        Ícono
                                    </label>
                                    <div className="flex items-center gap-2">
                                        <span
                                            className="flex size-9 shrink-0 items-center justify-center rounded-[10px] text-white"
                                            style={{ backgroundColor: shown }}
                                        >
                                            <Icon name={preview} className="size-5" />
                                        </span>
                                        <Select
                                            id="icon"
                                            name="icon"
                                            defaultValue={icon}
                                            onChange={setIcon}
                                            options={icons.map((name) => ({
                                                value: name,
                                                label: name,
                                                icon: (menuIcons as readonly string[]).includes(name)
                                                    ? (name as MenuIcon)
                                                    : undefined,
                                            }))}
                                        />
                                    </div>
                                    {errors.icon && <p className="error">{errors.icon}</p>}
                                </div>

                                <div className="flex flex-col gap-1">
                                    <span className="label">Color de su ventana</span>
                                    <span className="text-xs text-zinc-500">
                                        El círculo punteado sigue el color de la empresa.
                                    </span>
                                    <ColorSwatches
                                        name="color"
                                        value={color}
                                        brand={theme.accent}
                                        onChange={setColor}
                                    />
                                    {errors.color && <p className="error">{errors.color}</p>}
                                </div>
                            </Section>

                            <Section title="Dónde aparece">
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="parent_id" className="label">
                                        Dentro del grupo
                                    </label>
                                    <Select
                                        id="parent_id"
                                        name="parent_id"
                                        defaultValue={item?.parent_id ? String(item.parent_id) : ''}
                                        options={[
                                            { value: '', label: 'Ninguno (primer nivel)' },
                                            ...groups.map((group) => ({ value: String(group.id), label: group.label })),
                                        ]}
                                    />
                                    {errors.parent_id && <p className="error">{errors.parent_id}</p>}
                                </div>

                                <div className="flex flex-col gap-1">
                                    <label htmlFor="resource" className="label">
                                        Permiso para verlo
                                    </label>
                                    <Select
                                        id="resource"
                                        name="resource"
                                        defaultValue={item?.resource ?? ''}
                                        options={[
                                            { value: '', label: 'Todos los usuarios' },
                                            ...resources.map((resource) => ({
                                                value: resource.key,
                                                label: `Quien pueda listar «${resource.label}»`,
                                            })),
                                        ]}
                                    />
                                    {errors.resource && <p className="error">{errors.resource}</p>}
                                </div>

                                <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                                    <input
                                        type="checkbox"
                                        name="active"
                                        value="1"
                                        defaultChecked={item?.active ?? true}
                                        className="checkbox"
                                    />
                                    Visible en el menú
                                </label>
                            </Section>
                        </>
                    }
                    footer={
                        <>
                            <button type="submit" disabled={processing} className="btn btn-primary">
                                {submit}
                            </button>
                            <Link
                                href="/menu"
                                className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                            >
                                Cancelar
                            </Link>
                        </>
                    }
                >
                    <div className="flex max-w-md flex-col gap-4">
                        <div className="flex flex-col gap-1">
                            <label htmlFor="label" className="label">
                                Nombre
                            </label>
                            <input id="label" name="label" defaultValue={item?.label} autoFocus className="input" />
                            {errors.label && <p className="error">{errors.label}</p>}
                        </div>

                        <div className="flex flex-col gap-1">
                            <label htmlFor="url" className="label">
                                Ruta
                            </label>
                            <input
                                id="url"
                                name="url"
                                defaultValue={item?.url ?? ''}
                                placeholder="/residentes (vacía = grupo)"
                                className="input"
                            />
                            {errors.url && <p className="error">{errors.url}</p>}
                        </div>
                    </div>
                </Window>
            )}
        </Form>
    );
}

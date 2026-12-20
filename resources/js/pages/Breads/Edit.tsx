import { Head, Link, router, useForm, usePage } from '@inertiajs/react';

import ColorSwatches from '../../components/ColorSwatches';
import Select from '../../components/Select';
import Section from '../../components/window/Section';
import Window from '../../components/window/Window';
import {
    fieldTypeLabels,
    isRelationKind,
    type Definition,
    type DefinitionField,
    type FieldType,
    type MenuIcon,
    type RelationTarget,
    type SharedProps,
} from '../../types';

interface Props {
    tenant: { name: string; slug: string };
    definition: Definition;
    existing: boolean;
    breadId: number | null;
    targets: RelationTarget[];
    dateColumns: string[];
    icons: MenuIcon[];
    types: FieldType[];
    models: { name: string }[];
    controllers: { name: string }[];
}

const used = (field: DefinitionField) => field.browse || field.read || field.edit || field.add;

/** A name for a relation made from its label: lowercase, no accents, underscores for the rest. */
const slugify = (text: string) =>
    text
        .normalize('NFD')
        .replace(/[\u0300-\u036f]/g, '')
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, '_')
        .replace(/^_+|_+$/g, '')
        .slice(0, 40);

/** The column of keys that most looks like it points at table: `unidad_id` for `unidades`. */
const guessKey = (keys: string[], table: string) => {
    const stem = table.slice(0, Math.max(3, table.length - 3));

    return keys.find((key) => key.startsWith(stem) && key.endsWith('_id')) ?? '';
};

const relationHelp: Record<string, string> = {
    has_one: 'Muestra, de solo lectura, un registro de otra tabla que apunta a este.',
    has_many: 'Muestra, de solo lectura, los registros de otra tabla que apuntan a este.',
    many_to_many: 'Une registros de dos tablas con una tabla pivote, y se elige en el formulario.',
};

const flags = [
    ['browse', 'Listado'],
    ['read', 'Detalle'],
    ['edit', 'Editar'],
    ['add', 'Crear'],
] as const;

export default function Edit({
    tenant,
    definition,
    existing,
    breadId,
    targets,
    dateColumns,
    icons,
    types,
    models,
    controllers,
}: Props) {
    const { theme } = usePage<SharedProps>().props;
    const form = useForm<Definition>(definition);
    const errors = form.errors as Record<string, string | undefined>;
    const back = `/breads?tenant=${encodeURIComponent(tenant.slug)}`;
    const columnsOf = (table: string) => targets.find((target) => target.name === table)?.columns ?? [];
    const keysOf = (table: string) => targets.find((target) => target.name === table)?.keys ?? [];
    const inUse = form.data.fields.filter((field) => used(field) && !isRelationKind(field.type));
    const panel = {
        sum: form.data.panel?.sum ?? [],
        group_by: form.data.panel?.group_by ?? '',
        filters: form.data.panel?.filters ?? [],
    };
    const summable = inUse.filter((field) => field.type === 'number' || field.type === 'decimal');
    const groupable = inUse.filter((field) => ['text', 'email', 'boolean', 'relation'].includes(field.type));

    function setPanel(patch: Partial<typeof panel>) {
        form.setData('panel', { ...panel, ...patch });
    }

    function toggleIn(list: string[], column: string, on: boolean) {
        return on ? [...list, column] : list.filter((item) => item !== column);
    }

    function change(index: number, patch: Partial<DefinitionField>) {
        form.setData((data) => ({
            ...data,
            fields: data.fields.map((field, i) => (i === index ? { ...field, ...patch } : field)),
        }));
    }

    function toggleUse(index: number, on: boolean) {
        change(
            index,
            on ? { read: true, edit: true, add: true } : { browse: false, read: false, edit: false, add: false },
        );
    }

    function addRelation(type: 'has_one' | 'has_many' | 'many_to_many') {
        const writable = type === 'many_to_many';

        form.setData((data) => ({
            ...data,
            fields: [
                ...data.fields,
                {
                    column: '',
                    label: '',
                    type,
                    browse: true,
                    read: true,
                    edit: writable,
                    add: writable,
                    required: false,
                    relation_table: '',
                    relation_label: '',
                    relation_key: '',
                    relation_pivot: '',
                    relation_pivot_key: '',
                },
            ],
        }));
    }

    function removeField(index: number) {
        form.setData((data) => ({ ...data, fields: data.fields.filter((_, i) => i !== index) }));
    }

    /** Typing a label names the relation too, until the name is edited by hand. */
    function labelRelation(index: number, label: string) {
        const field = form.data.fields[index];
        const followsLabel = field.column === slugify(field.label);

        change(index, { label, ...(followsLabel ? { column: slugify(label) } : {}) });
    }

    function pickRelatedTable(index: number, table: string) {
        const field = form.data.fields[index];
        const patch: Partial<DefinitionField> = { relation_table: table, relation_label: columnsOf(table)[0] ?? '' };

        if (field.type === 'has_one' || field.type === 'has_many') {
            patch.relation_key = guessKey(keysOf(table), form.data.table);
        } else if (field.relation_pivot) {
            patch.relation_pivot_key = guessKey(keysOf(field.relation_pivot), table);
        }
        change(index, patch);
    }

    function pickPivot(index: number, pivot: string) {
        const related = form.data.fields[index].relation_table;
        const keys = keysOf(pivot);

        change(index, {
            relation_pivot: pivot,
            relation_key: guessKey(keys, form.data.table),
            relation_pivot_key: related ? guessKey(keys, related) : '',
        });
    }

    function pickRelation(index: number, table: string) {
        change(index, { relation_table: table, relation_label: columnsOf(table)[0] ?? '' });
    }

    function copyToOthers() {
        const ok = window.confirm(
            `Copia la versión GUARDADA de este LEAD a todas las demás empresas que tengan la tabla «${form.data.table}».\n\nDonde ya exista un LEAD de esa tabla, su configuración se reemplaza.\n\n¿Continuar?`,
        );
        if (ok) {
            router.post(`/breads/${breadId}/copy?tenant=${encodeURIComponent(tenant.slug)}`);
        }
    }

    function submit(event: React.FormEvent) {
        event.preventDefault();
        const scope = `?tenant=${encodeURIComponent(tenant.slug)}`;

        if (existing) form.put(`/breads/${breadId}${scope}`);
        else form.post(`/breads${scope}`);
    }

    const title = existing ? `LEAD de ${form.data.table}` : `Nuevo LEAD: ${form.data.table}`;

    return (
        <>
            <Head title={title} />

            <form onSubmit={submit} className="contents">
                <Window
                    title={title}
                    actions={
                        <Link href={back} className="link shrink-0 text-sm">
                            ← {tenant.name}
                        </Link>
                    }
                    aside={
                        <>
                            <Section title="Nombre y aspecto">
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="plural" className="label">
                                        Nombre en plural (menú y listado)
                                    </label>
                                    <input
                                        id="plural"
                                        value={form.data.plural}
                                        onChange={(e) => form.setData('plural', e.target.value)}
                                        className="input"
                                    />
                                    {errors.plural && <p className="error">{errors.plural}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="singular" className="label">
                                        Nombre en singular
                                    </label>
                                    <input
                                        id="singular"
                                        value={form.data.singular}
                                        onChange={(e) => form.setData('singular', e.target.value)}
                                        className="input"
                                    />
                                    {errors.singular && <p className="error">{errors.singular}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="slug" className="label">
                                        Dirección
                                    </label>
                                    <div className="flex items-center gap-1 text-sm text-zinc-500">
                                        <span>/b/</span>
                                        <input
                                            id="slug"
                                            value={form.data.slug}
                                            disabled={existing}
                                            onChange={(e) => form.setData('slug', e.target.value.toLowerCase())}
                                            className="input font-mono disabled:opacity-60"
                                        />
                                    </div>
                                    {existing && (
                                        <p className="text-xs text-zinc-500">
                                            No cambia: con ese nombre se guardan sus permisos.
                                        </p>
                                    )}
                                    {errors.slug && <p className="error">{errors.slug}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="icon" className="label">
                                        Ícono
                                    </label>
                                    <Select
                                        id="icon"
                                        name="icon"
                                        defaultValue={form.data.icon}
                                        onChange={(value) => form.setData('icon', value as MenuIcon)}
                                        options={icons.map((icon) => ({ value: icon, label: icon, icon }))}
                                    />
                                    {errors.icon && <p className="error">{errors.icon}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <span className="label">Color de su ventana</span>
                                    <ColorSwatches
                                        value={form.data.color}
                                        brand={theme.accent}
                                        onChange={(color) => form.setData('color', color)}
                                    />
                                    {errors.color && <p className="error">{errors.color}</p>}
                                </div>
                            </Section>

                            <Section title="Modelo y controlador">
                                <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                    Los que estén registrados en el código (
                                    <span className="font-mono">make:controller</span>
                                    los crea). Vacío es el comportamiento de siempre.
                                </p>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="model" className="label">
                                        Modelo
                                    </label>
                                    <Select
                                        id="model"
                                        name="model"
                                        defaultValue={form.data.model ?? ''}
                                        onChange={(value) => form.setData('model', value)}
                                        options={[
                                            { value: '', label: 'Ninguno (la tabla tal cual)' },
                                            ...models.map((m) => ({ value: m.name, label: m.name })),
                                        ]}
                                    />
                                    {errors.model && <p className="error">{errors.model}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="controller" className="label">
                                        Controlador
                                    </label>
                                    <Select
                                        id="controller"
                                        name="controller"
                                        defaultValue={form.data.controller ?? ''}
                                        onChange={(value) => form.setData('controller', value)}
                                        options={[
                                            { value: '', label: 'Ninguno (el genérico)' },
                                            ...controllers.map((c) => ({ value: c.name, label: c.name })),
                                        ]}
                                    />
                                    {errors.controller && <p className="error">{errors.controller}</p>}
                                </div>
                            </Section>

                            <Section title="Título y orden">
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="title_column" className="label">
                                        Columna que nombra cada registro
                                    </label>
                                    <Select
                                        key={`title-${inUse.map((f) => f.column).join(',')}`}
                                        id="title_column"
                                        name="title_column"
                                        defaultValue={form.data.title_column}
                                        onChange={(value) => form.setData('title_column', value)}
                                        options={[
                                            { value: '', label: 'Ninguna (usa el número)' },
                                            ...inUse.map((f) => ({ value: f.column, label: f.label })),
                                        ]}
                                    />
                                    {errors.title_column && <p className="error">{errors.title_column}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="sort_column" className="label">
                                        Ordenar el listado por
                                    </label>
                                    <Select
                                        key={`sort-${inUse.map((f) => f.column).join(',')}`}
                                        id="sort_column"
                                        name="sort_column"
                                        defaultValue={form.data.sort_column}
                                        onChange={(value) => form.setData('sort_column', value)}
                                        options={[
                                            { value: '', label: 'Los más nuevos primero' },
                                            ...inUse.map((f) => ({ value: f.column, label: f.label })),
                                        ]}
                                    />
                                    <label className="mt-1 flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                                        <input
                                            type="checkbox"
                                            checked={form.data.sort_desc}
                                            onChange={(e) => form.setData('sort_desc', e.target.checked)}
                                            className="checkbox"
                                        />
                                        De mayor a menor
                                    </label>
                                    {errors.sort_column && <p className="error">{errors.sort_column}</p>}
                                </div>
                            </Section>

                            <Section title="Panel de la pantalla">
                                <p className="text-xs text-zinc-500">
                                    Lo que muestra el resumen del panel derecho: el periodo, los totales y el desglose.
                                </p>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="date_column" className="label">
                                        Columna de fecha del periodo
                                    </label>
                                    <Select
                                        id="date_column"
                                        name="date_column"
                                        defaultValue={form.data.date_column ?? ''}
                                        onChange={(value) => form.setData('date_column', value)}
                                        options={[
                                            { value: '', label: 'Automática (la fecha de creación)' },
                                            ...dateColumns.map((column) => ({ value: column, label: column })),
                                        ]}
                                    />
                                    {errors.date_column && <p className="error">{errors.date_column}</p>}
                                </div>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="group_by" className="label">
                                        Desglosar por
                                    </label>
                                    <Select
                                        key={`group-${groupable.map((f) => f.column).join(',')}`}
                                        id="group_by"
                                        name="group_by"
                                        defaultValue={panel.group_by}
                                        onChange={(value) => setPanel({ group_by: value })}
                                        options={[
                                            { value: '', label: 'Sin desglose' },
                                            ...groupable.map((f) => ({ value: f.column, label: f.label })),
                                        ]}
                                    />
                                    {errors['panel.group_by'] && <p className="error">{errors['panel.group_by']}</p>}
                                </div>
                                <fieldset className="flex flex-col gap-1">
                                    <legend className="label">Columnas que se suman</legend>
                                    {summable.length === 0 && (
                                        <p className="text-xs text-zinc-500">No hay columnas numéricas en uso.</p>
                                    )}
                                    {summable.map((field) => (
                                        <label key={field.column} className="flex items-center gap-2 text-sm">
                                            <input
                                                type="checkbox"
                                                className="checkbox"
                                                checked={panel.sum.includes(field.column)}
                                                onChange={(e) =>
                                                    setPanel({
                                                        sum: toggleIn(panel.sum, field.column, e.target.checked),
                                                    })
                                                }
                                            />
                                            {field.label}
                                        </label>
                                    ))}
                                    {errors['panel.sum'] && <p className="error">{errors['panel.sum']}</p>}
                                </fieldset>
                                <fieldset className="flex flex-col gap-1">
                                    <legend className="label">Filtros</legend>
                                    {groupable.length === 0 && (
                                        <p className="text-xs text-zinc-500">No hay columnas que sirvan de filtro.</p>
                                    )}
                                    {groupable.map((field) => (
                                        <label key={field.column} className="flex items-center gap-2 text-sm">
                                            <input
                                                type="checkbox"
                                                className="checkbox"
                                                checked={panel.filters.includes(field.column)}
                                                onChange={(e) =>
                                                    setPanel({
                                                        filters: toggleIn(
                                                            panel.filters,
                                                            field.column,
                                                            e.target.checked,
                                                        ),
                                                    })
                                                }
                                            />
                                            {field.label}
                                        </label>
                                    ))}
                                    {errors['panel.filters'] && <p className="error">{errors['panel.filters']}</p>}
                                </fieldset>
                                <div className="flex flex-col gap-1">
                                    <label htmlFor="help" className="label">
                                        Texto de ayuda
                                    </label>
                                    <textarea
                                        id="help"
                                        value={form.data.help ?? ''}
                                        onChange={(e) => form.setData('help', e.target.value)}
                                        rows={4}
                                        maxLength={2000}
                                        placeholder="Qué hace esta pantalla y qué debe hacer la persona."
                                        className="input"
                                    />
                                    {errors.help && <p className="error">{errors.help}</p>}
                                </div>
                            </Section>
                        </>
                    }
                    footer={
                        <>
                            {Object.keys(errors).length > 0 && (
                                <p role="alert" className="error w-full">
                                    No se pudo guardar: {Object.values(errors)[0]}
                                </p>
                            )}
                            <button type="submit" disabled={form.processing} className="btn btn-primary">
                                {existing ? 'Guardar' : 'Crear LEAD'}
                            </button>
                            <Link
                                href={back}
                                className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                            >
                                Cancelar
                            </Link>
                            {existing && (
                                <button
                                    type="button"
                                    onClick={copyToOthers}
                                    className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                                >
                                    Copiar a las demás empresas
                                </button>
                            )}
                        </>
                    }
                >
                    <div className="flex flex-col gap-3">
                        {(errors.table || errors.fields) && <p className="error">{errors.table ?? errors.fields}</p>}
                        <p className="text-sm text-zinc-500">
                            Cada tarjeta es una columna de <span className="font-mono">{form.data.table}</span>. Marca
                            dónde se usa: en el listado, en el detalle y en los formularios de crear y editar. Las
                            columnas sin uso no se tocan.
                        </p>

                        {form.data.fields.map((field, index) => {
                            const on = used(field);
                            const path = `fields.${index}`;

                            if (isRelationKind(field.type)) {
                                return (
                                    <RelationCard
                                        key={index}
                                        field={field}
                                        path={path}
                                        errors={errors}
                                        targets={targets}
                                        table={form.data.table}
                                        onLabel={(label) => labelRelation(index, label)}
                                        onChange={(patch) => change(index, patch)}
                                        onRelatedTable={(table) => pickRelatedTable(index, table)}
                                        onPivot={(pivot) => pickPivot(index, pivot)}
                                        onRemove={() => removeField(index)}
                                    />
                                );
                            }

                            return (
                                <div
                                    key={index}
                                    className={`rounded-lg border p-3 ${
                                        on
                                            ? 'border-zinc-200 bg-white dark:border-zinc-700/70 dark:bg-zinc-800'
                                            : 'border-dashed border-zinc-300 opacity-70 dark:border-zinc-700'
                                    }`}
                                >
                                    <label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            checked={on}
                                            onChange={(e) => toggleUse(index, e.target.checked)}
                                            className="checkbox"
                                            aria-label={`Usar ${field.column}`}
                                        />
                                        <span className="font-mono font-medium text-zinc-900 dark:text-zinc-100">
                                            {field.column}
                                        </span>
                                        {!on && <span className="text-xs text-zinc-500">sin usar</span>}
                                    </label>

                                    {on && (
                                        <div className="mt-3 flex flex-col gap-3">
                                            <div className="grid gap-3 sm:grid-cols-2">
                                                <div className="flex flex-col gap-1">
                                                    <label htmlFor={`label-${index}`} className="label">
                                                        Nombre visible
                                                    </label>
                                                    <input
                                                        id={`label-${index}`}
                                                        value={field.label}
                                                        onChange={(e) => change(index, { label: e.target.value })}
                                                        className="input"
                                                    />
                                                    {errors[`${path}.label`] && (
                                                        <p className="error">{errors[`${path}.label`]}</p>
                                                    )}
                                                </div>
                                                <div className="flex flex-col gap-1">
                                                    <label htmlFor={`type-${index}`} className="label">
                                                        Tipo
                                                    </label>
                                                    <Select
                                                        id={`type-${index}`}
                                                        name={`type-${index}`}
                                                        defaultValue={field.type}
                                                        onChange={(value) =>
                                                            change(index, { type: value as FieldType })
                                                        }
                                                        options={types.map((type) => ({
                                                            value: type,
                                                            label: fieldTypeLabels[type],
                                                        }))}
                                                    />
                                                    {errors[`${path}.type`] && (
                                                        <p className="error">{errors[`${path}.type`]}</p>
                                                    )}
                                                </div>
                                            </div>

                                            {field.type === 'relation' && (
                                                <div className="grid gap-3 sm:grid-cols-2">
                                                    <div className="flex flex-col gap-1">
                                                        <label htmlFor={`rt-${index}`} className="label">
                                                            Apunta a la tabla
                                                        </label>
                                                        <Select
                                                            id={`rt-${index}`}
                                                            name={`rt-${index}`}
                                                            defaultValue={field.relation_table}
                                                            placeholder="Elige una tabla…"
                                                            onChange={(table) => pickRelation(index, table)}
                                                            options={targets
                                                                .filter((target) => target.eligible)
                                                                .map((target) => ({
                                                                    value: target.name,
                                                                    label: target.name,
                                                                }))}
                                                        />
                                                        {errors[`${path}.relation_table`] && (
                                                            <p className="error">{errors[`${path}.relation_table`]}</p>
                                                        )}
                                                    </div>
                                                    <div className="flex flex-col gap-1">
                                                        <label htmlFor={`rl-${index}`} className="label">
                                                            Columna que la nombra
                                                        </label>
                                                        <Select
                                                            key={`rl-${index}-${field.relation_table}`}
                                                            id={`rl-${index}`}
                                                            name={`rl-${index}`}
                                                            defaultValue={field.relation_label}
                                                            placeholder="Elige una columna…"
                                                            onChange={(column) =>
                                                                change(index, { relation_label: column })
                                                            }
                                                            options={columnsOf(field.relation_table).map((column) => ({
                                                                value: column,
                                                                label: column,
                                                            }))}
                                                        />
                                                        {errors[`${path}.relation_label`] && (
                                                            <p className="error">{errors[`${path}.relation_label`]}</p>
                                                        )}
                                                    </div>
                                                </div>
                                            )}

                                            {field.type === 'relation' && (
                                                <div className="flex items-center justify-between gap-3 text-xs text-zinc-500">
                                                    <span>
                                                        Quitar la relación deja la columna como un número, sin selector.
                                                    </span>
                                                    <button
                                                        type="button"
                                                        onClick={() =>
                                                            change(index, {
                                                                type: 'number',
                                                                relation_table: '',
                                                                relation_label: '',
                                                            })
                                                        }
                                                        className="shrink-0 text-sm text-red-600 underline dark:text-red-400"
                                                    >
                                                        Quitar relación
                                                    </button>
                                                </div>
                                            )}

                                            <div className="flex flex-wrap gap-x-4 gap-y-2">
                                                {flags.map(([flag, label]) => (
                                                    <label
                                                        key={flag}
                                                        className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300"
                                                    >
                                                        <input
                                                            type="checkbox"
                                                            checked={field[flag]}
                                                            onChange={(e) =>
                                                                change(index, { [flag]: e.target.checked })
                                                            }
                                                            className="checkbox"
                                                        />
                                                        {label}
                                                    </label>
                                                ))}
                                                <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                                                    <input
                                                        type="checkbox"
                                                        checked={field.required}
                                                        onChange={(e) => change(index, { required: e.target.checked })}
                                                        className="checkbox"
                                                    />
                                                    Obligatorio
                                                </label>
                                            </div>
                                            {errors[`${path}.add`] && <p className="error">{errors[`${path}.add`]}</p>}
                                            {errors[`${path}.column`] && (
                                                <p className="error">{errors[`${path}.column`]}</p>
                                            )}
                                        </div>
                                    )}
                                </div>
                            );
                        })}

                        <div className="rounded-lg border border-dashed border-zinc-300 p-3 dark:border-zinc-700">
                            <p className="label mb-1">Agregar una relación</p>
                            <p className="mb-2 text-sm text-zinc-500">
                                Para mostrar o elegir datos de otra tabla. Para guardar una sola referencia en una
                                columna (por ejemplo <span className="font-mono">unidad_id</span>), cambia el tipo de
                                esa columna a «Relación».
                            </p>
                            <div className="flex flex-wrap gap-2">
                                {(['many_to_many', 'has_many', 'has_one'] as const).map((type) => (
                                    <button
                                        key={type}
                                        type="button"
                                        onClick={() => addRelation(type)}
                                        className="btn border border-zinc-300 px-3 py-1.5 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                                    >
                                        + {fieldTypeLabels[type]}
                                    </button>
                                ))}
                            </div>
                        </div>
                    </div>
                </Window>
            </form>
        </>
    );
}

interface RelationCardProps {
    field: DefinitionField;
    path: string;
    errors: Record<string, string | undefined>;
    targets: RelationTarget[];
    table: string;
    onLabel: (label: string) => void;
    onChange: (patch: Partial<DefinitionField>) => void;
    onRelatedTable: (table: string) => void;
    onPivot: (pivot: string) => void;
    onRemove: () => void;
}

/** A field that is not a column: the rows of another table, listed (has one, has many) or chosen (many to many). */
function RelationCard({
    field,
    path,
    errors,
    targets,
    table,
    onLabel,
    onChange,
    onRelatedTable,
    onPivot,
    onRemove,
}: RelationCardProps) {
    const related = targets.find((target) => target.name === field.relation_table);
    const pivot = targets.find((target) => target.name === field.relation_pivot);
    const writable = field.type === 'many_to_many';
    const keyOptions = (keys: string[] = []) => keys.map((key) => ({ value: key, label: key }));
    const id = (name: string) => `${path.replace('.', '-')}-${name}`;
    const error = (name: string) => errors[`${path}.${name}`] && <p className="error">{errors[`${path}.${name}`]}</p>;

    return (
        <div className="rounded-lg border border-zinc-200 bg-white p-3 dark:border-zinc-700/70 dark:bg-zinc-800">
            <div className="flex items-center justify-between gap-2">
                <span className="flex min-w-0 items-center gap-2 text-sm">
                    <span className="rounded-full bg-accent-500/20 px-2 py-0.5 text-xs font-medium text-zinc-800 dark:text-zinc-100">
                        {fieldTypeLabels[field.type]}
                    </span>
                    <span className="truncate font-mono font-medium text-zinc-900 dark:text-zinc-100">
                        {field.column || 'sin nombre'}
                    </span>
                </span>
                <button
                    type="button"
                    onClick={onRemove}
                    className="shrink-0 text-sm text-red-600 underline dark:text-red-400"
                >
                    Quitar
                </button>
            </div>
            <p className="mt-1 text-xs text-zinc-500">{relationHelp[field.type]}</p>

            <div className="mt-3 flex flex-col gap-3">
                <div className="grid gap-3 sm:grid-cols-2">
                    <div className="flex flex-col gap-1">
                        <label htmlFor={id('label')} className="label">
                            Nombre visible
                        </label>
                        <input
                            id={id('label')}
                            value={field.label}
                            onChange={(e) => onLabel(e.target.value)}
                            className="input"
                        />
                        {error('label')}
                    </div>
                    <div className="flex flex-col gap-1">
                        <label htmlFor={id('column')} className="label">
                            Nombre interno
                        </label>
                        <input
                            id={id('column')}
                            value={field.column}
                            onChange={(e) => onChange({ column: e.target.value.toLowerCase() })}
                            className="input font-mono"
                        />
                        {error('column')}
                    </div>
                </div>

                <div className="grid gap-3 sm:grid-cols-2">
                    <div className="flex flex-col gap-1">
                        <label htmlFor={id('relation_table')} className="label">
                            Tabla relacionada
                        </label>
                        <Select
                            key={`rt-${field.type}`}
                            id={id('relation_table')}
                            name="relation_table"
                            defaultValue={field.relation_table}
                            placeholder="Elige una tabla…"
                            onChange={onRelatedTable}
                            options={targets
                                .filter((target) => target.eligible)
                                .map((target) => ({ value: target.name, label: target.name }))}
                        />
                        {error('relation_table')}
                    </div>
                    <div className="flex flex-col gap-1">
                        <label htmlFor={id('relation_label')} className="label">
                            Columna que muestra cada registro
                        </label>
                        <Select
                            key={`rl-${field.relation_table}`}
                            id={id('relation_label')}
                            name="relation_label"
                            defaultValue={field.relation_label}
                            placeholder="Elige una columna…"
                            onChange={(column) => onChange({ relation_label: column })}
                            options={keyOptions(related?.columns)}
                        />
                        {error('relation_label')}
                    </div>
                </div>

                {!writable && (
                    <div className="flex flex-col gap-1">
                        <label htmlFor={id('relation_key')} className="label">
                            Columna de <span className="font-mono">{field.relation_table || 'la otra tabla'}</span> que
                            apunta a <span className="font-mono">{table}</span>
                        </label>
                        <Select
                            key={`rk-${field.relation_table}-${field.relation_key}`}
                            id={id('relation_key')}
                            name="relation_key"
                            defaultValue={field.relation_key}
                            placeholder="Elige una columna…"
                            onChange={(column) => onChange({ relation_key: column })}
                            options={keyOptions((related?.keys ?? []).filter((key) => key !== 'id'))}
                        />
                        {error('relation_key')}
                        {related && !(related.keys ?? []).some((key) => key !== 'id') && (
                            <p className="text-xs text-amber-600 dark:text-amber-400">
                                <span className="font-mono">{field.relation_table}</span> no tiene ninguna columna que
                                apunte a <span className="font-mono">{table}</span>. Si es{' '}
                                <span className="font-mono">{table}</span> la que guarda la referencia (por ejemplo{' '}
                                <span className="font-mono">client_id</span>), quita esta tarjeta y cambia el tipo de
                                esa columna a «Relación».
                            </p>
                        )}
                    </div>
                )}

                {writable && (
                    <>
                        <div className="flex flex-col gap-1">
                            <label htmlFor={id('relation_pivot')} className="label">
                                Tabla pivote (la que une las dos)
                            </label>
                            <Select
                                id={id('relation_pivot')}
                                name="relation_pivot"
                                defaultValue={field.relation_pivot}
                                placeholder="Elige una tabla…"
                                onChange={onPivot}
                                options={targets
                                    .filter((target) => target.keys.length >= 2)
                                    .map((target) => ({ value: target.name, label: target.name }))}
                            />
                            {error('relation_pivot')}
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="flex flex-col gap-1">
                                <label htmlFor={id('relation_key')} className="label">
                                    Columna del pivote que apunta a <span className="font-mono">{table}</span>
                                </label>
                                <Select
                                    key={`pk-${field.relation_pivot}-${field.relation_key}`}
                                    id={id('relation_key')}
                                    name="relation_key"
                                    defaultValue={field.relation_key}
                                    placeholder="Elige una columna…"
                                    onChange={(column) => onChange({ relation_key: column })}
                                    options={keyOptions(pivot?.keys)}
                                />
                                {error('relation_key')}
                            </div>
                            <div className="flex flex-col gap-1">
                                <label htmlFor={id('relation_pivot_key')} className="label">
                                    Columna del pivote que apunta a{' '}
                                    <span className="font-mono">{field.relation_table || 'la otra tabla'}</span>
                                </label>
                                <Select
                                    key={`po-${field.relation_pivot}-${field.relation_pivot_key}`}
                                    id={id('relation_pivot_key')}
                                    name="relation_pivot_key"
                                    defaultValue={field.relation_pivot_key}
                                    placeholder="Elige una columna…"
                                    onChange={(column) => onChange({ relation_pivot_key: column })}
                                    options={keyOptions(pivot?.keys)}
                                />
                                {error('relation_pivot_key')}
                            </div>
                        </div>
                    </>
                )}

                <div className="flex flex-wrap gap-x-4 gap-y-2">
                    {(
                        [
                            ['browse', 'Listado', true],
                            ['read', 'Detalle', true],
                            ['edit', 'Editar', writable],
                            ['add', 'Crear', writable],
                        ] as const
                    ).map(([flag, label, allowed]) =>
                        allowed ? (
                            <label
                                key={flag}
                                className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300"
                            >
                                <input
                                    type="checkbox"
                                    checked={field[flag]}
                                    onChange={(e) => onChange({ [flag]: e.target.checked })}
                                    className="checkbox"
                                />
                                {label}
                            </label>
                        ) : null,
                    )}
                    {writable && (
                        <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                            <input
                                type="checkbox"
                                checked={field.required}
                                onChange={(e) => onChange({ required: e.target.checked })}
                                className="checkbox"
                            />
                            Obligatorio
                        </label>
                    )}
                </div>
                {error('edit')}
            </div>
        </div>
    );
}

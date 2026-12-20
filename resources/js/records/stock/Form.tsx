import { Head, Link, useForm, usePage } from '@inertiajs/react';

import MultiSelect from '@/components/MultiSelect';
import Select from '@/components/Select';
import Switch from '@/components/Switch';
import Section from '@/components/window/Section';
import Window from '@/components/window/Window';
import type { BreadFieldMeta, BreadMeta, RecordRow, RelatedRow, SharedProps } from '@/types';

interface Option {
    id: number;
    label: string;
}

export interface Props {
    bread: BreadMeta;
    fields: BreadFieldMeta[];
    options: Record<string, Option[]>;
    record?: RecordRow;
    title?: string;
}

type Value = string | boolean | number[];

/** What a field holds in the form: text for everything but the Sí/No fields, which hold a boolean. */
function initial(field: BreadFieldMeta, record?: RecordRow): Value {
    const raw = record?.[field.column_name];
    if (field.type === 'many_to_many') return ((raw as RelatedRow[] | undefined) ?? []).map((item) => item.id);
    if (field.type === 'boolean') return record ? Boolean(raw) : true;

    return raw === null || raw === undefined || Array.isArray(raw) ? '' : String(raw);
}

export default function Form({ bread, fields, options, record, title }: Props) {
    const editing = record !== undefined;
    const twoColumns = usePage<SharedProps>().props.tenant?.form_columns === 2;
    const base = `/b/${bread.slug}`;
    const shown = fields.filter((field) => (editing ? field.in_edit : field.in_add));
    const form = useForm<Record<string, Value>>(
        Object.fromEntries(shown.map((field) => [field.column_name, initial(field, record)])),
    );
    const errors = form.errors as Record<string, string | undefined>;

    function submit(event: React.FormEvent) {
        event.preventDefault();
        if (editing) form.put(`${base}/${record.id}`);
        else form.post(base);
    }

    function input(field: BreadFieldMeta) {
        const name = field.column_name;
        const value = form.data[name];
        const common = { id: name, name, className: 'input', required: false };

        switch (field.type) {
            case 'textarea':
                return (
                    <textarea
                        {...common}
                        rows={5}
                        value={String(value)}
                        onChange={(e) => form.setData(name, e.target.value)}
                    />
                );
            case 'boolean':
                return (
                    <div className="flex items-center gap-3 text-sm text-zinc-700 dark:text-zinc-300">
                        <Switch
                            id={name}
                            checked={Boolean(value)}
                            onChange={(checked) => form.setData(name, checked)}
                        />
                        {value ? 'Sí' : 'No'}
                    </div>
                );
            case 'many_to_many':
                return (
                    <MultiSelect
                        id={name}
                        choices={options[name] ?? []}
                        value={value as number[]}
                        onChange={(next) => form.setData(name, next)}
                    />
                );
            case 'relation':
                return (
                    <Select
                        id={name}
                        name={name}
                        defaultValue={String(value)}
                        onChange={(next) => form.setData(name, next)}
                        placeholder={field.required ? 'Elige una opción…' : 'Sin asignar'}
                        options={[
                            ...(field.required ? [] : [{ value: '', label: 'Sin asignar' }]),
                            ...(options[name] ?? []).map((option) => ({
                                value: String(option.id),
                                label: option.label,
                            })),
                        ]}
                    />
                );
        }

        const types = {
            email: 'email',
            number: 'number',
            decimal: 'number',
            date: 'date',
            datetime: 'datetime-local',
        } as const;
        const type = types[field.type as keyof typeof types] ?? 'text';

        return (
            <input
                {...common}
                type={type}
                step={field.type === 'decimal' ? 'any' : field.type === 'number' ? 1 : undefined}
                value={String(value)}
                onChange={(e) => form.setData(name, e.target.value)}
            />
        );
    }

    return (
        <>
            <Head title={editing ? (title ?? bread.singular) : `Nuevo: ${bread.singular}`} />

            <form onSubmit={submit} className="contents">
                <Window
                    title={editing ? (title ?? bread.singular) : `Nuevo: ${bread.singular}`}
                    aside={
                        <Section title="Guardar">
                            <p className="text-sm text-zinc-600 dark:text-zinc-400">
                                Los campos con <span className="text-red-500">*</span> son obligatorios.
                            </p>
                        </Section>
                    }
                    footer={
                        <>
                            <button type="submit" disabled={form.processing} className="btn btn-primary">
                                {editing ? 'Guardar' : 'Crear'}
                            </button>
                            <Link
                                href={base}
                                className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                            >
                                Cancelar
                            </Link>
                        </>
                    }
                >
                    <div className={`grid gap-4 ${twoColumns ? 'max-w-4xl md:grid-cols-2' : 'max-w-xl'}`}>
                        {errors.form && <p className="error md:col-span-full">{errors.form}</p>}

                        {shown.map((field) => (
                            <div
                                key={field.id}
                                className={`flex flex-col gap-1 ${
                                    field.type === 'textarea' || field.type === 'many_to_many' ? 'md:col-span-full' : ''
                                }`}
                            >
                                <label htmlFor={field.column_name} className="label">
                                    {field.label}
                                    {field.required && field.type !== 'boolean' && (
                                        <span className="text-red-500"> *</span>
                                    )}
                                </label>
                                {input(field)}
                                {errors[field.column_name] && <p className="error">{errors[field.column_name]}</p>}
                            </div>
                        ))}
                    </div>
                </Window>
            </form>
        </>
    );
}

import { Head, Link, router } from '@inertiajs/react';

import { useCan } from '@/components/Can';
import RecordValue from '@/components/RecordValue';
import Window from '@/components/window/Window';
import type { BreadFieldMeta, BreadMeta, RecordRow } from '@/types';

export interface Props {
    bread: BreadMeta;
    fields: BreadFieldMeta[];
    record: RecordRow;
    title: string;
}

export default function Show({ bread, fields, record, title }: Props) {
    const can = useCan();
    const base = `/b/${bread.slug}`;

    function destroy() {
        if (confirm(`¿Eliminar ${bread.singular.toLowerCase()} «${title}»? No se puede deshacer.`)) {
            router.delete(`${base}/${record.id}`);
        }
    }

    return (
        <>
            <Head title={title} />

            <Window
                title={title}
                actions={
                    <>
                        {can(bread.slug, 'browse') && (
                            <Link href={base} className="link shrink-0 text-sm">
                                ← {bread.plural}
                            </Link>
                        )}
                        <span className="ml-auto flex shrink-0 items-center gap-3">
                            {can(bread.slug, 'edit') && (
                                <Link href={`${base}/${record.id}/edit`} className="btn btn-primary py-1.5">
                                    Editar
                                </Link>
                            )}
                            {can(bread.slug, 'delete') && (
                                <button
                                    type="button"
                                    onClick={destroy}
                                    className="text-sm text-red-600 underline dark:text-red-400"
                                >
                                    Eliminar
                                </button>
                            )}
                        </span>
                    </>
                }
            >
                <dl className="grid max-w-2xl gap-x-6 gap-y-4 sm:grid-cols-2">
                    {fields
                        .filter((field) => field.in_read)
                        .map((field) => (
                            <div key={field.id} className={field.type === 'textarea' ? 'sm:col-span-2' : ''}>
                                <dt className="text-xs font-semibold tracking-wide text-zinc-500 uppercase">
                                    {field.label}
                                </dt>
                                <dd className="mt-1 text-sm whitespace-pre-wrap text-zinc-900 dark:text-zinc-100">
                                    <RecordValue row={record} field={field} />
                                </dd>
                            </div>
                        ))}
                </dl>
            </Window>
        </>
    );
}

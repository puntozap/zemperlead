import type { BreadFieldMeta, RecordRow, RelatedRow } from '../types';
import { isRelationKind } from '../types';

/** A value that is text, a number or a boolean; a list of related rows is none of those. */
const scalar = (value: RecordRow[string] | undefined) => (Array.isArray(value) ? undefined : (value ?? undefined));

/** A record's value for one field, as text: relations by their label, booleans as Sí/No, dates as dd/mm/yyyy. */
export function recordText(row: RecordRow, field: BreadFieldMeta): string {
    const cell = row[field.column_name];
    if (isRelationKind(field.type)) {
        const related = (cell as RelatedRow[] | undefined) ?? [];

        return related.length === 0 ? '—' : related.map((item) => item.label).join(', ');
    }
    if (cell === null || cell === undefined || cell === '') return '—';
    const raw = Array.isArray(cell) ? '' : cell;

    switch (field.type) {
        case 'boolean':
            return raw ? 'Sí' : 'No';
        case 'relation':
            return String(scalar(row[`${field.column_name}__label`]) ?? raw);
        case 'date': {
            const [year, month, day] = String(raw).split('-');
            return `${day}/${month}/${year}`;
        }
        case 'datetime': {
            const [date, time] = String(raw).split('T');
            const [year, month, day] = date.split('-');
            return `${day}/${month}/${year} ${time}`;
        }
    }

    return String(raw);
}

export default function RecordValue({ row, field }: { row: RecordRow; field: BreadFieldMeta }) {
    const text = recordText(row, field);

    if (isRelationKind(field.type)) {
        const related = (row[field.column_name] as RelatedRow[] | undefined) ?? [];
        if (related.length === 0) return <>—</>;

        return (
            <span className="flex flex-wrap gap-1">
                {related.map((item) => (
                    <span
                        key={item.id}
                        className="rounded-full bg-zinc-100 px-2 py-0.5 text-xs text-zinc-700 dark:bg-zinc-700 dark:text-zinc-200"
                    >
                        {item.label}
                    </span>
                ))}
            </span>
        );
    }

    if (field.type === 'boolean') {
        const yes = Boolean(row[field.column_name]);

        return (
            <span
                className={`rounded-full px-2 py-0.5 text-xs ${
                    yes
                        ? 'bg-green-50 text-green-700 dark:bg-green-900/30 dark:text-green-300'
                        : 'bg-zinc-100 text-zinc-600 dark:bg-zinc-700 dark:text-zinc-300'
                }`}
            >
                {text}
            </span>
        );
    }

    return <>{text}</>;
}

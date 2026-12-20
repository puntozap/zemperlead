import Select from './Select';

export interface Column {
    name: string;
    type: string;
    length: number;
    nullable: boolean;
    unique: boolean;
    references: string;
}

export interface Row {
    key: number;
    column: Column;
}

export const typeLabels: Record<string, string> = {
    string: 'Texto corto',
    text: 'Texto largo',
    integer: 'Número entero',
    decimal: 'Decimal (dinero)',
    boolean: 'Sí / No',
    date: 'Fecha',
    datetime: 'Fecha y hora',
    reference: 'Relación con otra tabla',
};

export const blank = (): Column => ({
    name: '',
    type: 'string',
    length: 255,
    nullable: false,
    unique: false,
    references: '',
});

let next = 0;
export const withKey = (column: Column): Row => ({ key: ++next, column });

/** Kinds of column that can't be filled in for the rows a table already has: they must accept empty. */
const needsEmpty = (column: Column) => ['date', 'datetime', 'reference'].includes(column.type) || column.unique;

interface Props {
    rows: Row[];
    setRows: (update: (rows: Row[]) => Row[]) => void;
    types: string[];
    tables: string[];
    errors: Record<string, string | undefined>;
    /** True when the columns go to a table that already has rows. */
    adding?: boolean;
}

/** The columns of a table form: name, type and what each one allows. */
export default function ColumnRows({ rows, setRows, types, tables, errors, adding = false }: Props) {
    const change = (key: number, patch: Partial<Column>) =>
        setRows((current) =>
            current.map((row) => {
                if (row.key !== key) return row;

                const column = { ...row.column, ...patch };

                return { ...row, column: adding && needsEmpty(column) ? { ...column, nullable: true } : column };
            }),
        );

    return (
        <div className="flex flex-col gap-3">
            <h2 className="label">Columnas</h2>
            {errors.columns && <p className="error">{errors.columns}</p>}

            {rows.map(({ key, column }, index) => {
                const at = (field: string) => errors[`columns.${index}.${field}`];

                return (
                    <div key={key} className="card flex flex-col gap-3 p-3">
                        <div className="grid gap-3 sm:grid-cols-[1fr_14rem]">
                            <div className="flex flex-col gap-1">
                                <label htmlFor={`col-${key}-name`} className="label">
                                    Nombre
                                </label>
                                <input
                                    id={`col-${key}-name`}
                                    value={column.name}
                                    onChange={(event) => change(key, { name: event.target.value })}
                                    autoComplete="off"
                                    placeholder={column.type === 'reference' ? 'residente_id' : 'concepto'}
                                    className="input"
                                />
                                {at('name') && <p className="error">{at('name')}</p>}
                            </div>
                            <div className="flex flex-col gap-1">
                                <label htmlFor={`col-${key}-type`} className="label">
                                    Tipo
                                </label>
                                <Select
                                    id={`col-${key}-type`}
                                    name={`col-${key}-type`}
                                    defaultValue={column.type}
                                    onChange={(value) => change(key, { type: value })}
                                    options={types.map((type) => ({
                                        value: type,
                                        label: typeLabels[type] ?? type,
                                    }))}
                                />
                                {at('type') && <p className="error">{at('type')}</p>}
                            </div>
                        </div>

                        <div className="flex flex-wrap items-end gap-x-5 gap-y-3">
                            {column.type === 'string' && (
                                <div className="flex w-28 flex-col gap-1">
                                    <label htmlFor={`col-${key}-length`} className="label">
                                        Longitud
                                    </label>
                                    <input
                                        id={`col-${key}-length`}
                                        type="number"
                                        min={1}
                                        max={255}
                                        value={column.length}
                                        onChange={(event) => change(key, { length: Number(event.target.value) })}
                                        className="input"
                                    />
                                    {at('length') && <p className="error">{at('length')}</p>}
                                </div>
                            )}

                            {column.type === 'reference' && (
                                <div className="flex min-w-48 flex-col gap-1">
                                    <label htmlFor={`col-${key}-references`} className="label">
                                        Apunta a la tabla
                                    </label>
                                    <Select
                                        id={`col-${key}-references`}
                                        name={`col-${key}-references`}
                                        defaultValue={column.references}
                                        placeholder="Elige una tabla…"
                                        onChange={(value) => change(key, { references: value })}
                                        options={tables.map((table) => ({ value: table, label: table }))}
                                    />
                                    {at('references') && <p className="error">{at('references')}</p>}
                                </div>
                            )}

                            <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                                <input
                                    type="checkbox"
                                    className="checkbox"
                                    checked={column.nullable}
                                    disabled={adding && needsEmpty(column)}
                                    onChange={(event) => change(key, { nullable: event.target.checked })}
                                />
                                Puede quedar vacía
                                {adding && needsEmpty(column) && (
                                    <span className="text-xs text-zinc-500">(obligatorio aquí)</span>
                                )}
                            </label>

                            {!['text', 'boolean', 'datetime'].includes(column.type) && (
                                <label className="flex items-center gap-2 text-sm text-zinc-700 dark:text-zinc-300">
                                    <input
                                        type="checkbox"
                                        className="checkbox"
                                        checked={column.unique}
                                        onChange={(event) => change(key, { unique: event.target.checked })}
                                    />
                                    No se repite
                                </label>
                            )}

                            <button
                                type="button"
                                onClick={() => setRows((current) => current.filter((row) => row.key !== key))}
                                className="link ml-auto text-sm"
                            >
                                Quitar columna
                            </button>
                        </div>
                        {at('unique') && <p className="error">{at('unique')}</p>}
                        {at('nullable') && <p className="error">{at('nullable')}</p>}
                    </div>
                );
            })}

            <div>
                <button
                    type="button"
                    onClick={() => setRows((current) => [...current, withKey(blank())])}
                    className="btn border border-zinc-300 text-zinc-700 dark:border-zinc-700 dark:text-zinc-300"
                >
                    + Agregar columna
                </button>
            </div>
        </div>
    );
}

import { safeColor } from '../lib/color';

/** A color picked with the browser's picker or typed as #rrggbb. Empty means the default; only the text goes in the form. */
export default function ColorField({
    name,
    label,
    value,
    fallback,
    error,
    onChange,
}: {
    name: string;
    label: string;
    value: string;
    fallback: string;
    error?: string;
    onChange: (value: string) => void;
}) {
    return (
        <div className="flex flex-col gap-1">
            <label htmlFor={name} className="label">
                {label}
            </label>
            <div className="flex items-center gap-2">
                <input
                    type="color"
                    aria-label={`Selector de ${label}`}
                    value={safeColor(value || fallback)}
                    onChange={(event) => onChange(event.target.value)}
                    className="h-9 w-12 shrink-0 cursor-pointer rounded-md border border-zinc-300 bg-transparent p-0.5 dark:border-zinc-700"
                />
                <input
                    id={name}
                    name={name}
                    value={value}
                    placeholder={fallback}
                    onChange={(event) => onChange(event.target.value.trim())}
                    spellCheck={false}
                    autoComplete="off"
                    className="input font-mono"
                />
            </div>
            {error && <p className="error">{error}</p>}
        </div>
    );
}

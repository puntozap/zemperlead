/** A row of exclusive choices joined together; the chosen one is filled with the window's color. */
export default function Segmented<T extends string>({
    label,
    value,
    options,
    onChange,
}: {
    label: string;
    value: T;
    options: { value: T; label: string }[];
    onChange: (value: T) => void;
}) {
    return (
        <div
            role="group"
            aria-label={label}
            className="thin-scroll inline-flex max-w-full shrink-0 overflow-x-auto rounded-md border border-zinc-300 dark:border-zinc-700"
        >
            {options.map((option, index) => {
                const selected = option.value === value;

                return (
                    <button
                        key={option.value}
                        type="button"
                        aria-pressed={selected}
                        onClick={() => onChange(option.value)}
                        className={`shrink-0 px-3 py-1.5 text-sm transition-colors ${index > 0 ? 'border-l border-zinc-300 dark:border-zinc-700' : ''} ${
                            selected
                                ? 'bg-accent-500 font-semibold text-(--accent-ink)'
                                : 'bg-white text-zinc-600 hover:bg-zinc-100 dark:bg-zinc-800 dark:text-zinc-300 dark:hover:bg-zinc-700'
                        }`}
                    >
                        {option.label}
                    </button>
                );
            })}
        </div>
    );
}

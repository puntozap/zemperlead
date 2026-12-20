interface Props {
    id: string;
    checked: boolean;
    onChange: (checked: boolean) => void;
    disabled?: boolean;
}

/** An on/off button for a yes/no value. Its label is the one pointing at its id. */
export default function Switch({ id, checked, onChange, disabled }: Props) {
    return (
        <button
            type="button"
            role="switch"
            id={id}
            aria-checked={checked}
            disabled={disabled}
            onClick={() => onChange(!checked)}
            className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full transition-colors focus-visible:ring-2 focus-visible:ring-accent-500 focus-visible:ring-offset-2 focus-visible:outline-none disabled:cursor-not-allowed disabled:opacity-60 dark:focus-visible:ring-offset-zinc-800 ${
                checked ? 'bg-accent-500' : 'bg-zinc-300 dark:bg-zinc-600'
            }`}
        >
            <span
                aria-hidden="true"
                className={`inline-block size-5 rounded-full bg-white shadow transition-transform ${
                    checked ? 'translate-x-[1.375rem]' : 'translate-x-0.5'
                }`}
            />
        </button>
    );
}

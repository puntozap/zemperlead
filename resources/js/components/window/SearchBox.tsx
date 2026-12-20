export default function SearchBox({
    value,
    onChange,
    placeholder = 'Buscar…',
}: {
    value: string;
    onChange: (value: string) => void;
    placeholder?: string;
}) {
    return (
        <input
            type="search"
            value={value}
            onChange={(event) => onChange(event.target.value)}
            placeholder={placeholder}
            aria-label={placeholder}
            className="input min-w-32 flex-1 py-1.5 sm:w-56 sm:flex-none sm:shrink-0"
        />
    );
}

import { BRAND, swatches } from '../lib/color';

/** The colors a window can take: the company's own (dashed, follows its accent) and a fixed set. */
export default function ColorSwatches({
    value,
    brand,
    onChange,
    name,
}: {
    value: string;
    /** The company's accent, shown on the dashed swatch. */
    brand: string;
    onChange: (value: string) => void;
    /** When given, the chosen color also travels in a hidden input of this name. */
    name?: string;
}) {
    return (
        <>
            {name && <input type="hidden" name={name} value={value} />}
            <div className="flex flex-wrap gap-2" role="radiogroup" aria-label="Color">
                <button
                    type="button"
                    role="radio"
                    aria-checked={value === BRAND}
                    aria-label="Color de la empresa"
                    title="Color de la empresa"
                    onClick={() => onChange(BRAND)}
                    className={`size-7 rounded-full border-2 ${
                        value === BRAND ? 'border-zinc-900 dark:border-white' : 'border-dashed border-zinc-400'
                    }`}
                    style={{ backgroundColor: brand }}
                />
                {swatches.map((swatch) => (
                    <button
                        key={swatch}
                        type="button"
                        role="radio"
                        aria-checked={swatch === value}
                        aria-label={swatch}
                        onClick={() => onChange(swatch)}
                        className={`size-7 rounded-full border-2 ${
                            swatch === value ? 'border-zinc-900 dark:border-white' : 'border-transparent'
                        }`}
                        style={{ backgroundColor: swatch }}
                    />
                ))}
            </div>
        </>
    );
}

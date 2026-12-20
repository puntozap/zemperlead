import type { CSSProperties } from 'react';

export const DEFAULT_ACCENT = '#4f8cff';

/** The colors the menu editor offers: the accents of the Taller's modules. */
export const swatches = [
    '#4f8cff',
    '#2ec4b6',
    '#f5a524',
    '#58c26b',
    '#f0509b',
    '#38bdf8',
    '#9b7bff',
    '#e052a0',
    '#14a800',
    '#d4a017',
    '#a259ff',
    '#ff7a45',
];

/** A color from the server, or the default if it isn't a #rrggbb value. It goes into style attributes, so it is checked here too. */
export function safeColor(color: string | undefined | null) {
    return color && /^#[0-9a-f]{6}$/i.test(color) ? color : DEFAULT_ACCENT;
}

/** What an item's color means: "brand" follows the company's accent. */
export const BRAND = 'brand';

export function resolveColor(color: string | undefined | null, brand: string) {
    return color === BRAND ? safeColor(brand) : safeColor(color);
}

/** The text color that reads best on top of a background color. */
export function inkOn(color: string) {
    const n = parseInt(safeColor(color).slice(1), 16);
    const luminance = (0.299 * ((n >> 16) & 255) + 0.587 * ((n >> 8) & 255) + 0.114 * (n & 255)) / 255;

    return luminance > 0.62 ? '#14161b' : '#ffffff';
}

/** Style that makes the accent classes (bg-accent-500, ring-accent-500, …) use this color inside an element. */
export function accentVars(color: string): CSSProperties {
    const safe = safeColor(color);

    return {
        '--color-accent-400': safe,
        '--color-accent-500': safe,
        '--color-accent-600': safe,
        '--accent-ink': inkOn(safe),
    } as CSSProperties;
}

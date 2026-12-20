import { usePage } from '@inertiajs/react';

import { safeColor } from '../lib/color';
import type { SharedProps } from '../types';

/**
 * Applies the company's colors. The interface draws its neutrals from the zinc scale, so each mode redefines the
 * steps it uses for its surfaces, borders and text. Light-mode steps are scoped to light so they can't leak into the
 * dark mode, which reads some of the same steps as text.
 */
export default function ThemeStyle() {
    const { light: l, dark: d } = usePage<SharedProps>().props.theme;
    const c = safeColor;

    const css = `
:root:not(.dark){--color-zinc-50:${c(l.panel)};--color-zinc-100:${c(l.shell)};--color-zinc-200:${c(l.border)};--color-zinc-900:${c(l.text)}}
.dark{--color-zinc-950:${c(d.shell)};--color-zinc-900:${c(d.background)};--color-zinc-800:${c(d.card)};--color-zinc-700:${c(d.border)};--color-zinc-100:${c(d.text)}}`;

    return <style>{css}</style>;
}

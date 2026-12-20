import { inkOn, safeColor } from '../lib/color';
import type { Theme } from '../types';

/** A miniature of the interface in each mode, drawn with the colors being edited. */
export default function ThemePreview({ theme }: { theme: Theme }) {
    const accent = safeColor(theme.accent);
    const modes = [
        {
            name: 'Claro',
            shell: theme.light.shell,
            page: '#ffffff',
            panel: theme.light.panel,
            card: '#ffffff',
            border: theme.light.border,
            text: theme.light.text,
        },
        {
            name: 'Oscuro',
            shell: theme.dark.shell,
            page: theme.dark.background,
            panel: theme.dark.shell,
            card: theme.dark.card,
            border: theme.dark.border,
            text: theme.dark.text,
        },
    ];

    return (
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2" aria-label="Vista previa">
            {modes.map((m) => (
                <figure key={m.name} className="m-0">
                    <div
                        className="flex h-40 overflow-hidden rounded-lg"
                        style={{
                            backgroundColor: m.page,
                            border: `1px solid ${safeColor(m.border)}`,
                            color: safeColor(m.text),
                        }}
                    >
                        <div
                            className="flex w-9 flex-col items-center gap-2 py-2"
                            style={{ backgroundColor: safeColor(m.shell) }}
                        >
                            <span className="size-5 rounded-md" style={{ backgroundColor: accent }} />
                            <span
                                className="size-5 rounded-md"
                                style={{ border: `1.5px solid ${safeColor(m.border)}` }}
                            />
                        </div>
                        <div
                            className="w-20 p-2"
                            style={{
                                backgroundColor: safeColor(m.panel),
                                borderRight: `1px solid ${safeColor(m.border)}`,
                            }}
                        >
                            <p className="mb-1.5 text-[9px] font-semibold tracking-widest uppercase opacity-60">
                                Panel
                            </p>
                            <p
                                className="rounded px-1.5 py-1 text-[10px]"
                                style={{ borderLeft: `3px solid ${accent}`, backgroundColor: safeColor(m.card) }}
                            >
                                Opción
                            </p>
                        </div>
                        <div className="flex flex-1 flex-col gap-2 p-3">
                            <p className="text-xs font-semibold">Título</p>
                            <div
                                className="rounded-md p-2 text-[10px]"
                                style={{
                                    backgroundColor: safeColor(m.card),
                                    border: `1px solid ${safeColor(m.border)}`,
                                }}
                            >
                                Texto de una tarjeta
                            </div>
                            <span
                                className="mt-auto w-fit rounded-md px-2.5 py-1 text-[10px] font-semibold"
                                style={{ backgroundColor: accent, color: inkOn(accent) }}
                            >
                                Guardar
                            </span>
                        </div>
                    </div>
                    <figcaption className="mt-1 text-center text-xs text-zinc-500">{m.name}</figcaption>
                </figure>
            ))}
        </div>
    );
}

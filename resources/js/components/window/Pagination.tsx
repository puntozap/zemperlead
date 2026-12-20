import { useEffect, useState } from 'react';

/** The page numbers to show: the first, the last and the ones around the current, with gaps marked. */
function numbers(page: number, last: number): (number | null)[] {
    const wanted = new Set([1, last, page - 1, page, page + 1].filter((n) => n >= 1 && n <= last));
    const sorted = [...wanted].sort((a, b) => a - b);

    return sorted.flatMap((n, i) => (i > 0 && n - sorted[i - 1] > 1 ? [null, n] : [n]));
}

interface Props {
    page: number;
    lastPage: number;
    total: number;
    perPage: number;
    onPage: (page: number) => void;
    noun?: [string, string];
}

/** "Mostrando 1–15 de 40" with page buttons. Nothing shows while everything fits on one page. */
export default function Pagination({
    page,
    lastPage,
    total,
    perPage,
    onPage,
    noun = ['registro', 'registros'],
}: Props) {
    if (total === 0) {
        return null;
    }

    const from = (page - 1) * perPage + 1;
    const to = Math.min(page * perPage, total);
    const button = 'btn border border-zinc-300 px-3 py-1 disabled:opacity-40 dark:border-zinc-700 pointer-coarse:py-2';

    return (
        <nav
            aria-label="Paginación"
            className="mt-3 flex flex-wrap items-center justify-between gap-2 text-sm text-zinc-500"
        >
            <span>
                {lastPage > 1 ? `Mostrando ${from}–${to} de ${total}` : total} {total === 1 ? noun[0] : noun[1]}
            </span>

            {lastPage > 1 && (
                <span className="flex flex-wrap items-center gap-1">
                    <button type="button" disabled={page <= 1} onClick={() => onPage(page - 1)} className={button}>
                        Anterior
                    </button>
                    {numbers(page, lastPage).map((n, i) =>
                        n === null ? (
                            <span key={`gap-${i}`} aria-hidden className="px-1">
                                …
                            </span>
                        ) : (
                            <button
                                key={n}
                                type="button"
                                aria-current={n === page ? 'page' : undefined}
                                onClick={() => onPage(n)}
                                className={`${button} ${n === page ? 'bg-accent-500/20 font-semibold text-zinc-900 dark:text-zinc-100' : ''}`}
                            >
                                {n}
                            </button>
                        ),
                    )}
                    <button
                        type="button"
                        disabled={page >= lastPage}
                        onClick={() => onPage(page + 1)}
                        className={button}
                    >
                        Siguiente
                    </button>
                </span>
            )}
        </nav>
    );
}

/**
 * Pages a list that is already in the browser. The page goes back to the first
 * one whenever resetKey changes (a new search or filter), and never points past the last.
 */
export function usePages<T>(items: T[], resetKey: string, perPage = 15) {
    const [requested, setPage] = useState(1);

    useEffect(() => setPage(1), [resetKey]);

    const lastPage = Math.max(1, Math.ceil(items.length / perPage));
    const page = Math.min(requested, lastPage);

    return {
        page,
        lastPage,
        perPage,
        total: items.length,
        rows: items.slice((page - 1) * perPage, page * perPage),
        onPage: setPage,
    };
}

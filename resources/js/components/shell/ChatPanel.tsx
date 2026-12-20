import { useEffect, useRef, useState } from 'react';

import { send } from '../../lib/http';
import Icon from '../Icon';

interface Line {
    id: number;
    role: 'user' | 'assistant';
    content: string;
}

interface Conversation {
    messages: Line[];
    errors?: Record<string, string[] | string>;
}

const LIMIT = 2000;

/** What went wrong, in words a person can act on. The server's own message wins when it has one. */
function explain(status: number, data: { error?: string } | null): string {
    if (data?.error) return data.error;
    if (status === 401 || status === 419) return 'Tu sesión terminó. Recarga la página para seguir.';
    if (status === 403) return 'Tu rol no puede usar el chat.';
    if (status === 404) return 'El asistente de esta empresa no está disponible.';

    return 'No se pudo completar. Inténtalo de nuevo.';
}

/** The chat with the company's assistant: the user's own conversation, kept on the server. */
export default function ChatPanel() {
    const [lines, setLines] = useState<Line[]>([]);
    const [draft, setDraft] = useState('');
    const [loading, setLoading] = useState(true);
    const [sending, setSending] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const end = useRef<HTMLDivElement>(null);

    useEffect(() => {
        let alive = true;

        send<Conversation>('GET', '/chat/messages')
            .then((reply) => {
                if (!alive) return;
                if (reply.ok && reply.data) setLines(reply.data.messages);
                else setError(explain(reply.status, reply.data));
            })
            .catch(() => alive && setError('No se pudo cargar la conversación.'))
            .finally(() => alive && setLoading(false));

        return () => {
            alive = false;
        };
    }, []);

    useEffect(() => {
        end.current?.scrollIntoView({ block: 'end' });
    }, [lines, sending]);

    async function submit() {
        const content = draft.trim();
        if (!content || sending) return;

        setSending(true);
        setError(null);
        try {
            const reply = await send<Conversation>('POST', '/chat/messages', { content });
            if (reply.ok && reply.data) {
                setLines((current) => [...current, ...reply.data!.messages]);
                setDraft('');
            } else {
                setError(explain(reply.status, reply.data));
            }
        } catch {
            setError('No se pudo conectar. Revisa tu conexión e inténtalo de nuevo.');
        } finally {
            setSending(false);
        }
    }

    async function clear() {
        if (!confirm('¿Borrar toda tu conversación con el asistente?')) return;

        const reply = await send<Conversation>('DELETE', '/chat/messages');
        if (reply.ok) {
            setLines([]);
            setError(null);
        } else {
            setError(explain(reply.status, reply.data));
        }
    }

    return (
        <div className="flex min-h-0 flex-1 flex-col">
            <div className="thin-scroll flex-1 overflow-y-auto px-4 pb-2">
                {loading ? (
                    <p className="text-sm text-zinc-500">Cargando…</p>
                ) : lines.length === 0 ? (
                    <div className="flex flex-col items-center gap-2 px-2 py-8 text-center text-sm text-zinc-500">
                        <Icon name="chat" className="size-8" />
                        <p>Pregúntale al asistente de tu empresa. Tu conversación es solo tuya.</p>
                    </div>
                ) : (
                    <ol className="flex flex-col gap-3 py-1" aria-live="polite">
                        {lines.map((line) => (
                            <li
                                key={line.id}
                                className={`flex ${line.role === 'user' ? 'justify-end' : 'justify-start'}`}
                            >
                                <p
                                    className={`max-w-[88%] rounded-lg px-3 py-2 text-sm break-words whitespace-pre-wrap ${
                                        line.role === 'user'
                                            ? 'bg-accent-500/20 text-zinc-900 dark:text-zinc-100'
                                            : 'bg-zinc-100 text-zinc-800 dark:bg-zinc-800 dark:text-zinc-200'
                                    }`}
                                >
                                    {line.content}
                                </p>
                            </li>
                        ))}
                        {sending && (
                            <li className="text-sm text-zinc-500" role="status">
                                El asistente está escribiendo…
                            </li>
                        )}
                    </ol>
                )}
                <div ref={end} />
            </div>

            <div className="flex flex-col gap-2 border-t border-zinc-200 p-3 dark:border-zinc-800">
                {error && (
                    <p role="alert" className="error">
                        {error}
                    </p>
                )}
                <textarea
                    value={draft}
                    onChange={(event) => setDraft(event.target.value)}
                    onKeyDown={(event) => {
                        if (event.key === 'Enter' && !event.shiftKey) {
                            event.preventDefault();
                            void submit();
                        }
                    }}
                    maxLength={LIMIT}
                    rows={3}
                    placeholder="Escribe tu mensaje… (Enter envía, Shift+Enter hace un salto)"
                    aria-label="Mensaje para el asistente"
                    className="input resize-none"
                />
                <div className="flex items-center justify-between gap-2">
                    <button
                        type="button"
                        onClick={clear}
                        disabled={lines.length === 0 || sending}
                        className="text-xs text-zinc-500 underline disabled:opacity-40"
                    >
                        Borrar conversación
                    </button>
                    <button
                        type="button"
                        onClick={() => void submit()}
                        disabled={sending || draft.trim() === ''}
                        className="btn btn-primary px-4 py-1.5"
                    >
                        Enviar
                    </button>
                </div>
            </div>
        </div>
    );
}

import { usePage } from '@inertiajs/react';

import { useCan } from '../Can';
import type { SharedProps } from '../../types';
import Icon, { type IconName } from '../Icon';
import ThemeToggle from '../ThemeToggle';
import ChatPanel from './ChatPanel';
import SummaryPanel from './SummaryPanel';

export type RightTab = 'company' | 'help' | 'chat' | 'summary';

const allTabs: { id: RightTab; label: string; icon: IconName }[] = [
    { id: 'summary', label: 'Resumen de la pantalla', icon: 'chart' },
    { id: 'chat', label: 'Chat con el asistente', icon: 'chat' },
    { id: 'company', label: 'Empresa y cuenta', icon: 'building' },
    { id: 'help', label: 'Ayuda', icon: 'help' },
];

/** The tools the user has: the chat only where the company has an assistant and the role may browse it. */
export function useRightTabs() {
    const { tenant, panel } = usePage<SharedProps>().props;
    const can = useCan();

    return allTabs.filter((tab) => {
        if (tab.id === 'summary') return panel !== undefined && panel !== null;

        return tab.id !== 'chat' || (tenant?.ai === true && can('chat', 'browse'));
    });
}

const shortcuts = [
    ['Ctrl + B', 'Mostrar u ocultar el panel izquierdo'],
    ['Ctrl + Alt + B', 'Mostrar u ocultar este panel'],
    ['Esc', 'Cerrar el menú de la cuenta'],
];

function Row({ label, value }: { label: string; value: string }) {
    return (
        <div className="flex flex-col gap-0.5 py-2">
            <dt className="text-xs text-zinc-500">{label}</dt>
            <dd className="truncate text-sm text-zinc-900 dark:text-zinc-100">{value}</dd>
        </div>
    );
}

/** The right-hand side bar, like the one beside Gmail: a tab per tool, opened from the rail. */
export default function RightPanel({ tab, onClose }: { tab: RightTab; onClose: () => void }) {
    const { auth, tenant, name, panel } = usePage<SharedProps>().props;
    const title = allTabs.find((item) => item.id === tab)?.label ?? '';

    return (
        <aside
            aria-label={title}
            className={`shell shell-line absolute top-0 right-0 bottom-14 z-30 flex max-w-full flex-col border-l shadow-xl md:right-12 md:bottom-0 xl:static xl:shadow-none ${
                tab === 'chat' ? 'w-96' : tab === 'summary' ? 'w-80' : 'w-72'
            }`}
        >
            <div className="flex h-9 items-center justify-between pr-2 pl-4">
                <h2 className="panel-title truncate">{title}</h2>
                <button type="button" onClick={onClose} aria-label="Ocultar panel" className="shell-button size-6">
                    <Icon name="close" className="size-4" />
                </button>
            </div>

            {tab === 'chat' && <ChatPanel />}

            <div className={`thin-scroll flex-1 overflow-y-auto px-4 pb-4 ${tab === 'chat' ? 'hidden' : ''}`}>
                {tab === 'summary' && panel && <SummaryPanel url={panel.url} hasDate={panel.has_date} />}

                {tab === 'company' && (
                    <>
                        <dl className="divide-y divide-zinc-200 dark:divide-zinc-800">
                            <Row label="Empresa" value={tenant?.name ?? name} />
                            <Row label="Sitio" value={tenant ? window.location.host : 'Sitio central (superadmin)'} />
                            <Row label="Usuario" value={auth.user?.name ?? ''} />
                            <Row label="Correo" value={auth.user?.email ?? ''} />
                        </dl>
                        <div className="mt-3 flex items-center justify-between rounded-md border border-zinc-200 px-3 py-2 dark:border-zinc-800">
                            <span className="text-sm text-zinc-700 dark:text-zinc-300">Tema</span>
                            <ThemeToggle />
                        </div>
                    </>
                )}

                {tab === 'help' && (
                    <>
                        <p className="mb-3 text-sm text-zinc-600 dark:text-zinc-400">
                            Cada ítem del menú abre su propia ventana, con su color. Los grupos muestran sus secciones
                            en el panel de la izquierda.
                        </p>
                        <dl className="flex flex-col gap-2">
                            {shortcuts.map(([keys, action]) => (
                                <div key={keys} className="flex flex-col gap-0.5">
                                    <dt>
                                        <kbd className="rounded border border-zinc-300 bg-white px-1.5 py-0.5 font-mono text-xs text-zinc-700 dark:border-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
                                            {keys}
                                        </kbd>
                                    </dt>
                                    <dd className="text-sm text-zinc-600 dark:text-zinc-400">{action}</dd>
                                </div>
                            ))}
                        </dl>
                    </>
                )}
            </div>
        </aside>
    );
}

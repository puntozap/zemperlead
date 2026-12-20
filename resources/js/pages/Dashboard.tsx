import { Head, Link, usePage } from '@inertiajs/react';

import Icon from '../components/Icon';
import Window from '../components/window/Window';
import { safeColor } from '../lib/color';
import type { MenuNode, SharedProps } from '../types';

/** Where a root item leads: its own page, or the first link of its group. */
const target = (item: MenuNode) => item.url ?? item.children?.[0]?.url;

export default function Dashboard() {
    const { auth, menu, tenant } = usePage<SharedProps>().props;
    const shortcuts = menu.filter((item) => item.url !== '/dashboard' && target(item));

    return (
        <>
            <Head title="Dashboard" />

            <Window title="Dashboard">
                <h2 className="text-xl font-semibold text-zinc-900 dark:text-zinc-50">Hola, {auth.user?.name}</h2>
                <p className="mt-1 text-sm text-zinc-500">
                    {tenant
                        ? `Estás en ${tenant.name}.`
                        : 'Estás en el sitio central: desde aquí administras las empresas.'}
                </p>

                {shortcuts.length > 0 && (
                    <>
                        <h3 className="panel-title mt-8 mb-3">Accesos</h3>
                        <ul className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
                            {shortcuts.map((item) => {
                                const color = safeColor(item.color);

                                return (
                                    <li key={item.id}>
                                        <Link
                                            href={target(item) ?? '#'}
                                            className="card flex items-center gap-3 p-4 transition-colors hover:border-(--tile)"
                                            style={{ '--tile': color } as React.CSSProperties}
                                        >
                                            <span
                                                className="flex size-10 shrink-0 items-center justify-center rounded-[10px]"
                                                style={{ backgroundColor: `${color}26`, color }}
                                            >
                                                <Icon name={item.icon} className="size-5" />
                                            </span>
                                            <span className="flex min-w-0 flex-col">
                                                <span className="truncate text-sm font-medium text-zinc-900 dark:text-zinc-100">
                                                    {item.label}
                                                </span>
                                                <span className="truncate text-xs text-zinc-500">
                                                    {item.children
                                                        ? item.children.map((child) => child.label).join(' · ')
                                                        : 'Abrir'}
                                                </span>
                                            </span>
                                        </Link>
                                    </li>
                                );
                            })}
                        </ul>
                    </>
                )}
            </Window>
        </>
    );
}

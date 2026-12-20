import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import ThemeStyle from '../components/ThemeStyle';
import { accentVars } from '../lib/color';
import type { SharedProps } from '../types';

export default function GuestLayout({ children }: { children: ReactNode }) {
    const { name, theme, tenant } = usePage<SharedProps>().props;

    return (
        <div
            style={accentVars(theme.accent)}
            className="flex min-h-screen flex-col items-center justify-center bg-zinc-50 p-6 dark:bg-zinc-900"
        >
            <ThemeStyle />
            <p className="mb-6 text-xl font-bold text-zinc-900 dark:text-zinc-50">{tenant?.name ?? name}</p>
            <div className="card max-w-sm p-6 shadow-sm">{children}</div>
        </div>
    );
}

import { router, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import type { SharedProps } from '../../types';

/** The bar at the bottom, in the accent color like VS Code's: where you are, who you are, and whether a page is loading. */
export default function StatusBar() {
    const { auth, tenant } = usePage<SharedProps>().props;
    const [loading, setLoading] = useState(false);

    useEffect(() => {
        const stopStart = router.on('start', () => setLoading(true));
        const stopFinish = router.on('finish', () => setLoading(false));

        return () => {
            stopStart();
            stopFinish();
        };
    }, []);

    return (
        <footer className="on-accent flex h-6 shrink-0 items-center justify-between bg-accent-500 px-3 text-xs">
            <div className="flex items-center gap-3">
                <span>{tenant ? tenant.name : 'Sitio central'}</span>
                <span aria-live="polite">{loading ? 'Cargando…' : 'Listo'}</span>
            </div>
            <span className="hidden truncate sm:inline">{auth.user?.email}</span>
        </footer>
    );
}

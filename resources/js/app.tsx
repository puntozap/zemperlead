import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import AppLayout from './layouts/AppLayout';
import GuestLayout from './layouts/GuestLayout';

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#F53003',
    },
    layout: (name) => {
        if (name === 'Welcome' || name === 'Error') return null;

        return name.startsWith('Auth/') ? GuestLayout : AppLayout;
    },
});

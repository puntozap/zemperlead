import { usePage } from '@inertiajs/react';

import type { Action, SharedProps } from '../types';

/** Returns a function that tells whether the user's role allows an action on a resource. */
export function useCan() {
    const { permissions } = usePage<SharedProps>().props.auth;

    return (resource: string, action: Action) => permissions[resource]?.includes(action) ?? false;
}

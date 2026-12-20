import type { MenuNode } from '../types';

export function isActive(path: string, url: string) {
    return path === url || path.startsWith(url + '/');
}

/** The root item that holds the current page (the page itself, or one of a group's links), and the link that matches. */
export function findActive(menu: MenuNode[], path: string): { root: MenuNode | null; link: MenuNode | null } {
    for (const root of menu) {
        if (root.url && isActive(path, root.url)) return { root, link: root };

        // The longest match wins: /tenants/create is "Nueva empresa", not "Todas las empresas".
        const link = root.children
            ?.filter((child) => child.url && isActive(path, child.url))
            .sort((a, b) => (b.url?.length ?? 0) - (a.url?.length ?? 0))[0];
        if (link) return { root, link };
    }

    return { root: null, link: null };
}

export const pathOf = (url: string) => url.split('?')[0];

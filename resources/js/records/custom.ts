import type { ComponentType } from 'react';

type Page = 'Index' | 'Show' | 'Form';

const found = import.meta.glob<{ default: ComponentType<never> }>('../pages/Custom/*/*.tsx', { eager: true });

/** The screen a company's table has of its own: pages/Custom/<slug>/<Page>.tsx, if someone made it. */
export function customView<P>(page: Page, slug: string): ComponentType<P> | undefined {
    return found[`../pages/Custom/${slug}/${page}.tsx`]?.default as ComponentType<P> | undefined;
}

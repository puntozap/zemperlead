import { Head } from '@inertiajs/react';

import MenuItemForm from '../../components/MenuItemForm';
import type { MenuItem, Resource } from '../../types';

interface Props {
    icons: string[];
    resources: Resource[];
    groups: MenuItem[];
}

export default function Create({ icons, resources, groups }: Props) {
    return (
        <>
            <Head title="Nuevo ítem del menú" />

            <MenuItemForm
                title="Nuevo ítem del menú"
                action="/menu"
                method="post"
                submit="Crear"
                icons={icons}
                resources={resources}
                groups={groups}
            />
        </>
    );
}

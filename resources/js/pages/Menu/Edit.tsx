import { Head } from '@inertiajs/react';

import MenuItemForm from '../../components/MenuItemForm';
import type { MenuItem, Resource } from '../../types';

interface Props {
    item: MenuItem;
    icons: string[];
    resources: Resource[];
    groups: MenuItem[];
}

export default function Edit({ item, icons, resources, groups }: Props) {
    return (
        <>
            <Head title={`Editar ${item.label}`} />

            <MenuItemForm
                title={`Editar «${item.label}»`}
                action={`/menu/${item.id}`}
                method="put"
                submit="Guardar"
                icons={icons}
                resources={resources}
                groups={groups}
                item={item}
            />
        </>
    );
}

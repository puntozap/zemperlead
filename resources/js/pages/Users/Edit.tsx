import { Head } from '@inertiajs/react';

import UserForm from '../../components/UserForm';
import type { CompanyUser, Role } from '../../types';

export default function Edit({
    user,
    roles,
    extraRoleIds,
}: {
    user: CompanyUser;
    roles: Role[];
    extraRoleIds: number[];
}) {
    return (
        <>
            <Head title={`Editar ${user.name}`} />

            <UserForm
                title={`Editar «${user.name}»`}
                action={`/users/${user.id}`}
                method="put"
                submit="Guardar"
                roles={roles}
                user={user}
                extraRoleIds={extraRoleIds}
            />
        </>
    );
}

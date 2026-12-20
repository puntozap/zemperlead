import { Head } from '@inertiajs/react';

import UserForm from '../../components/UserForm';
import type { Role } from '../../types';

export default function Create({ roles }: { roles: Role[] }) {
    return (
        <>
            <Head title="Nuevo usuario" />

            <UserForm title="Nuevo usuario" action="/users" method="post" submit="Crear usuario" roles={roles} />
        </>
    );
}

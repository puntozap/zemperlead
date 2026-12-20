# zemperLEAD

El panel de administración que faltaba para Laravel for Go. Multiempresa, con roles y permisos, y pantallas generadas desde tus tablas.

**LEAD** (List, Edit, Add, Delete) es el nombre de esas pantallas: eliges una tabla y obtienes su listado, detalle, edición y creación.

## Qué incluye

- Inicio de sesión y registro.
- Multiempresa: cada empresa tiene su base de datos y su subdominio; el superadmin vive en el sitio central.
- Roles y permisos por pantalla.
- Constructor de menú.
- Constructor de tablas: crear tablas, agregar y eliminar columnas, y eliminar tablas, en todas las empresas a la vez y con su migración.
- LEAD con relaciones, resumen por período y copia a otras empresas.
- Tema y columnas del formulario por empresa.
- Asistente de IA por empresa.

## Instalación

```
cp .env.example .env     # ajusta DATABASE_URL y TENANCY_DOMAIN
npm install
go run . migrate
go run . db:seed         # crea el superadmin
npm run dev              # y en otra terminal: go run .
```

## Comandos

- Pruebas: `go test ./...`
- Empresa nueva: `go run . tenant:create <slug> --name="..." --admin-email=... --admin-password=...`
- Migrar las empresas: `go run . tenant:migrate`
- Tipos del frontend: `npm run types:check`

Construido sobre [Laravel for Go](https://laravel.com/go/docs).

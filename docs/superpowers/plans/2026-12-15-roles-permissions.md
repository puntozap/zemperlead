# Roles y permisos Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Cada empresa administra sus roles y una matriz de permisos Browse/Read/Edit/Add/Delete por recurso; el servidor aplica la matriz y el front la recibe para mostrar u ocultar opciones.

**Architecture:** Vive en la base de cada empresa. Un paquete `rbac` (sin dependencias de `tenancy`) guarda los modelos de consulta, el registro de recursos y la siembra de roles base; `policies` expone `auth.Ability` que consulta `rbac` y deja pasar al superadmin del sitio central. Los handlers de `roles` autorizan cada acción con esas abilities.

**Tech Stack:** Laravel for Go v0.3.0 (`auth.Ability`, `auth.Authorize`, `auth.Can`), Inertia + React.

**Spec:** `docs/superpowers/specs/2026-12-15-multitenant-auth-bread-design.md` (paso 3).

## Global Constraints

- Tablas **de empresa** (`database/tenantmigrations`): `roles`, `permissions`, y `users.role_id`. La base central no tiene roles; su `users` recibe solo la columna `role_id` (sin clave foránea, sin uso) para que `models.User` sea el mismo struct en ambas.
- Columnas de la matriz: `can_browse`, `can_read`, `can_edit`, `can_add`, `can_delete` (`delete`, `add` y `read` son palabras reservadas de MySQL).
- Acciones: `browse`, `read`, `edit`, `add`, `delete`. Recurso inicial: `roles`.
- Roles base sembrados por migración de empresa: `admin` ("Administrador", todos los permisos, **protegido**: no se edita su matriz, ni se renombra ni se elimina) y `residente` ("Residente", sin permisos).
- Usuario sin rol, o con un rol sin fila para el recurso, no puede nada. El superadmin (sitio central, sin empresa) puede todo.
- Un rol con usuarios asignados no se elimina.
- Las rutas de roles solo existen en una empresa (404 en el sitio central).
- Un botón oculto no protege: cada handler llama a `auth.Authorize`.
- Textos de interfaz en español. Sin git: sin pasos de commit. Go: `C:\Users\LENOVO\.laravel\go\bin` en el PATH.
- Usar `go.laravel.com` v0.3.0 instalado como fuente de verdad (la doc a veces difiere del código).

## Review Focus

- Usuario sin rol → 403 en `/roles` y `auth.permissions` vacío.
- Rol sin `can_browse` no ve el listado, aunque tenga `can_edit`.
- Un usuario de una empresa no puede editar roles de otra (aislamiento físico: cada empresa ve solo los suyos).
- Intentar editar/eliminar el rol `admin` por la URL directa → rechazado, aunque el usuario sea admin.
- Eliminar un rol con usuarios → error de validación, el rol sigue.
- Enviar un recurso o una acción inexistente en la matriz → 422, no se guarda nada.
- Nombre de rol vacío, repetido o con símbolos que generen el mismo slug que otro → 422.
- El superadmin en el sitio central ve 404 en `/roles` (no un error 500 por tabla inexistente).

---

### Task 1: Datos y paquete `rbac`

**Files:**
- Create: `models/role.go`, `models/permission.go`, `rbac/rbac.go`, `database/tenantmigrations/` (4 archivos de migración), `database/migrations/0001_01_01_000004_add_role_id_to_users_table.go`
- Modify: `models/user.go` (`RoleID *int64` con `json:"role_id"`), `database/tenantmigrations/tenantmigrations.go`, `database/migrations/migrations.go`
- Test: `tests/feature/rbac_test.go`

**Interfaces:**
- Produces:
  - `models.Role{ID int64; Name, Slug string; CreatedAt, UpdatedAt time.Time}`; `models.Permission{ID, RoleID int64; Resource string; CanBrowse, CanRead, CanEdit, CanAdd, CanDelete bool; CreatedAt, UpdatedAt time.Time}`
  - `rbac.Action` (`string`) con constantes `Browse, Read, Edit, Add, Delete`; `rbac.Actions []Action`
  - `rbac.Resource{Key, Label string}` y `rbac.Resources []Resource` (solo `{"roles","Roles"}`)
  - `rbac.Allows(ctx context.Context, roleID int64, resource string, action Action) (bool, error)`
  - `rbac.Matrix(ctx context.Context, roleID int64) (map[string][]Action, error)` — recurso → acciones permitidas, con clave para cada recurso de `Resources`
  - `rbac.SeedDefaultRoles(ctx context.Context) error` — idempotente (`admin` y `residente` con una fila de permisos por recurso)
  - `rbac.ProtectedSlug = "admin"`
- [ ] **Step 1: Tests** (`rbac_test.go`, contexto de empresa vía `tests.Tenant` + `tests.InTenant`): `TestTenantsStartWithTheDefaultRoles` (existen `admin` y `residente`; `admin` tiene las 5 acciones en `roles`; `residente` ninguna); `TestSeedDefaultRolesIsIdempotent` (segunda llamada no duplica); `TestAllowsReadsTheMatrix` (rol nuevo con solo `can_browse`: `Allows` browse true, edit false, recurso desconocido false); `TestMatrixListsEveryResource`.
- [ ] **Step 2: Ejecutar y ver fallar** — `go test ./tests/feature -run "Rbac|DefaultRoles|Allows|Matrix"`.
- [ ] **Step 3: Implementar.** Migraciones de empresa con nombres `0001_01_01_000001_create_roles_table` (`name`, `slug` único), `..._000002_create_permissions_table` (`role_id` con `Constrained().CascadeOnDelete()`, `resource`, cinco booleanos por defecto falso, único `(role_id, resource)`), `..._000003_add_role_id_to_users_table` (`ForeignID("role_id").Nullable().References("roles").NullOnDelete()` con `schema.Alter`), `..._000004_seed_default_roles` (llama `rbac.SeedDefaultRoles`). Migración central: `schema.Alter` con columna `UnsignedBigInteger("role_id").Nullable()` (verificar el nombre del método en `schema.md`).
- [ ] **Step 4: Ejecutar** → PASS; `go test ./...` completo sigue verde.

---

### Task 2: Policies y permisos compartidos

**Files:**
- Create: `policies/permission.go`
- Modify: `bootstrap/app.go` (`share`: `auth.permissions`)
- Test: `tests/feature/permissions_test.go`

**Interfaces:**
- Consumes: `rbac.Allows`, `rbac.Matrix`, `tenancy.Current`.
- Produces: `policies.Can(resource string, action rbac.Action) auth.Ability[models.User]` — `nil` para el superadmin (sin empresa actual); en empresa: deniega si `user.RoleID == nil`, si no consulta `rbac.Allows`; denegación con mensaje "No tienes permiso para esta acción."; prop compartida `auth.permissions` = `map[string][]string` (recurso → acciones) o `{}` sin rol/invitado, y en el sitio central `{}` (el front del superadmin no usa matriz).
- [ ] **Step 1: Tests**: `TestUsersWithoutARoleCanDoNothing`; `TestAbilityFollowsTheRoleMatrix` (usuario con rol de solo browse: `auth.Can` browse true, edit false); `TestSuperadminCanDoEverythingOnTheCentralSite`; `TestPermissionsAreSharedWithPages` (`AssertProp("auth.permissions.roles", ["browse"])` en una página de empresa para ese usuario). Llamar `auth.Can(ctx, ...)` con un contexto de petición real requiere un handler: probar vía los handlers de Task 3 o con `client.ActingAs` y `AssertProp`; para las abilities usar `auth.Can` sobre `tests.InTenant` + `auth.WithUser`/equivalente si existe, si no cubrirlas en Task 3.
- [ ] **Step 2: Ejecutar y ver fallar → implementar → PASS.**

---

### Task 3: Handlers de roles

**Files:**
- Create: `handlers/roles/roles.go`, `tenants/require.go` (`tenants.RequireTenant{}`: 404 si no hay empresa actual)
- Modify: `routes/web.go`
- Test: `tests/feature/roles_test.go`

**Interfaces:**
- Consumes: `policies.Can`, `rbac.*`, `models.Role`.
- Produces: rutas bajo `auth.Authenticate{}` + `tenants.RequireTenant{}`: `GET /roles` (`roles.index`, browse), `GET /roles/create` (`roles.create`, add), `POST /roles` (`roles.store`, add), `GET /roles/{role}/edit` (`roles.edit`, edit; entrega `role`, `resources`, `actions`, `matrix`), `PUT /roles/{role}` (`roles.update`, edit; cuerpo `{name string, permissions map[string][]string}`), `DELETE /roles/{role}` (`roles.destroy`, delete). `Store` genera el slug desde el nombre (minúsculas, sin acentos, guiones) y crea una fila de permisos en falso por recurso, en una transacción.
- [ ] **Step 1: Tests** (usuario de empresa con rol de prueba, sesión por login real en el subdominio): `TestRolesIndexNeedsBrowse` (200 con permiso, 403 sin él, 403 sin rol, 404 en sitio central); `TestRolesCanBeCreated` (name → fila + permisos en falso + redirección a edición); `TestRoleNamesAreValidated` (vacío, repetido, mismo slug que otro → error en `name`); `TestRoleMatrixCanBeUpdated` (se guardan exactamente las acciones enviadas; las no enviadas quedan en falso); `TestUnknownResourceOrActionIsRejected` (422, matriz intacta); `TestAdminRoleIsProtected` (PUT y DELETE → rechazados, matriz y fila intactas); `TestRoleWithUsersCannotBeDeleted`; `TestRoleCanBeDeleted`; `TestRolesOfAnotherTenantAreNotVisible` (rol creado en `luna` no aparece ni se edita desde `sol`).
- [ ] **Step 2: Ejecutar y ver fallar → implementar → PASS.** Mensajes de validación en español.

---

### Task 4: Pantallas React y menú

**Files:**
- Create: `resources/js/pages/Roles/Index.tsx`, `Create.tsx`, `Edit.tsx`
- Modify: `resources/js/layouts/AppLayout.tsx` (ítem "Roles" solo si `auth.permissions.roles` incluye `browse`), `resources/js/types/index.ts` (`permissions`), `resources/js/components/Icon.tsx` (ícono `shield`), `NavItem.icon`
- Test: `npm run types:check`, `npm run check`, `npm run build`

- [ ] **Step 1:** `Index` (tabla de roles; "Nuevo rol" solo con `add`; editar/eliminar solo con `edit`/`delete`, usando `auth.permissions`; el rol `admin` muestra "Protegido" sin acciones). `Create` (nombre). `Edit` (nombre + matriz recurso × acción con casillas; deshabilitada para `admin`); envía `PUT` con `useForm`.
- [ ] **Step 2:** `npm run types:check && npm run check && npm run build` → sin errores.

---

### Task 5: Primer usuario con rol y prueba manual

**Files:**
- Modify: `commands/tenants.go` (`tenant:create` asigna el rol `admin` al primer usuario)
- Test: `tests/feature/tenant_commands_test.go`

- [ ] **Step 1: Test** `TestTenantCreateGivesTheAdminTheAdminRole` (el usuario creado por el comando puede abrir `/roles` en su subdominio con 200).
- [ ] **Step 2: Ejecutar y ver fallar → implementar → PASS.**
- [ ] **Step 3: Suite completa** — `go vet ./... && go test ./...` → PASS.
- [ ] **Step 4: Migrar lo existente y probar a mano** — `go run . migrate`; `go run . tenant:migrate` (la empresa `sol` recibe los roles); asignar el rol `admin` al usuario `admin@sol.test` en `condominio_sol` (`update users set role_id = (select id from roles where slug = 'admin')`); abrir `http://sol.localhost:8000/roles`, crear un rol, editar su matriz, y comprobar que un usuario sin permiso recibe 403.

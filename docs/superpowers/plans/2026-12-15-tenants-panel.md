# Panel del superadmin: empresas Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (inline) to implement this plan task-by-task.

**Goal:** El superadmin, en el sitio central (`localhost`), lista, crea y activa o desactiva empresas sin usar la consola.

**Architecture:** `tenants.Register` reúne lo que hacía `tenant:create` (crear base, migrar, registrar y crear el primer administrador) y la usan el comando y el panel. Un middleware `tenants.RequireCentral` deja las rutas `/tenants*` solo en el sitio central. El menú central suma «Empresas».

**Spec:** `docs/superpowers/specs/2026-12-15-multitenant-auth-bread-design.md` (el superadmin crea las empresas; el sitio central es solo suyo).

## Global Constraints

- Rutas `/tenants`, `/tenants/create`, `POST /tenants`, `/tenants/{tenant}/edit`, `PUT /tenants/{tenant}`; nombres `tenants.*`; solo en el sitio central (404 en una empresa); requieren sesión.
- Crear pide: nombre (≤80), slug (`tenancy.ValidSlug`, único, sin base existente), correo del primer administrador (válido), contraseña (≥8). Nombre del administrador opcional, por defecto «Administrador».
- El slug no se cambia después (es el subdominio y el nombre de la base). Editar solo cambia nombre y `active`. No hay eliminar: borrar una base es irreversible.
- Si falla algo al crear el administrador, se deshace todo: se quita el registro y se borra la base.
- Una empresa inactiva responde 404 en su subdominio (ya lo hace `tenants.Identify`).
- Menú central: Dashboard y «Empresas» (`/tenants`, ícono `building`).
- Cada empresa nueva nace con su menú inicial (Dashboard y Administración con Roles y Menú): se siembra al migrar su base, y el test del panel lo comprueba.
- Textos en español. Sin git. Go en `C:\Users\LENOVO\.laravel\go\bin`.

## Review Focus

- Slug con mayúsculas, espacios, guion inicial, demasiado corto o repetido → error en `slug` y no se crea nada.
- Correo inválido o contraseña corta → error y no queda una empresa a medias.
- Un usuario de una empresa no entra a `/tenants` (404), ni en su subdominio ni en el central.
- Desactivar una empresa corta el acceso a su subdominio; reactivarla lo devuelve.
- El slug enviado en una edición se ignora.

---

### Task 1: `tenants.Register` y el comando

**Files:** Create `tenants/register.go`; Modify `commands/tenants.go`; Test `tests/feature/tenant_commands_test.go` (los existentes deben seguir pasando).

**Interfaces:** `tenants.Register(ctx context.Context, manager *tenancy.Manager, in tenants.NewTenant) (models.Tenant, error)` con `NewTenant{Name, Slug, AdminName, AdminEmail, AdminPassword string}`; si `AdminEmail` es vacío no crea usuario (lo usa el comando).

- [ ] Mover la creación del administrador a `Register`, con rollback (borrar registro y base) si falla. El comando la llama y conserva sus mensajes.
- [ ] `go test ./...` → PASS.

### Task 2: Panel (rutas, handlers, menú central)

**Files:** Create `tenants/central.go` (`RequireCentral`), `handlers/tenants/tenants.go`; Modify `routes/web.go`, `menu/menu.go`; Test `tests/feature/tenants_panel_test.go`.

- [ ] Tests de Review Focus y del flujo completo (crear → el administrador entra en su subdominio con el menú inicial; listar; editar; desactivar y reactivar).
- [ ] Ver fallar → implementar → PASS; actualizar los tests del menú central.

### Task 3: Pantallas

**Files:** Create `resources/js/pages/Tenants/Index.tsx`, `Create.tsx`, `Edit.tsx`; Modify `types/index.ts`.

- [ ] Lista con nombre, subdominio (enlace a `http://{slug}.{host}`), estado y «Editar»; formularios de crear y editar.
- [ ] `npm run types:check && npm run check && npm run build`; test `TestTenantsPagesRender`.
- [ ] Recorrido por HTTP en un puerto propio: crear una empresa, entrar a su subdominio, desactivarla, y borrar la empresa de prueba al terminar.

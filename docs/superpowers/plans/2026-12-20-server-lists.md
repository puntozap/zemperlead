# Listas desde el servidor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Usuarios, Roles y los registros de las tablas BREAD paginan y buscan en el servidor, con filas por página elegibles (10/15/25/50/100), y el buscador de registros mira todas las columnas visibles.

**Architecture:** Cada pantalla lee `?q=&page=&per=`, pide al servidor solo esa página (`model.Query[T]().Paginate(r, r.Page(per))`, que ya trae el framework) y devuelve `{rows, total, page, per_page, last_page}`. Los registros ya tienen ese contrato (`bread.Listing`). El frontend reutiliza `Pagination` y el patrón de búsqueda con espera de `records/stock/Index.tsx`, extraído a un hook.

**Tech Stack:** Go (`go.laravel.com` v0.3.0: `db`, `model`, `pagination`), Inertia v3 + React + TypeScript, MySQL.

**Spec:** `docs/superpowers/specs/2026-12-20-server-lists-design.md`

## Global Constraints

- Filas por página permitidas: `10, 15, 25, 50, 100`; por defecto `15`. Otro valor en `?per=` se trata como `15`.
- Búsqueda: máximo 100 caracteres (`rule.Max(100)`), sin distinguir mayúsculas, con `%` y `_` escapados (`escapeLike`).
- El buscador espera 300 ms tras la última tecla y vuelve a la página 1 al cambiar la búsqueda o las filas por página.
- Sin resultados: «Ningún registro coincide con «…»».
- Fuera de alcance: Empresas, Tablas de base de datos, lista de tablas del panel central y Menú no se tocan.
- Convenciones de AGENTS.md: handlers delgados, sin carpetas nuevas salvo `paging/`, comentarios solo para un *por qué*, tests HTTP con `tests.New(t)` y los helpers de `tests/feature`.
- Antes de usar una API del framework, leerla en `C:\Users\LENOVO\go\pkg\mod\go.laravel.com@v0.3.0\docs` (`pagination.md`, `queries.md`).

## Review Focus

- `?page=` mayor que la última página: no debe romper ni mostrar una página vacía engañosa (los registros ya la ajustan a la última; Usuarios y Roles igual).
- `?per=` inválido (`abc`, `0`, `-5`, `1000`): cae a 15.
- Búsqueda con `%`, `_` o `\`: se toma literal, no como comodín (los registros ya lo prueban con `%25`).
- Búsqueda en Usuarios con filtro de rol activo: los dos se combinan, y el total refleja ambos.
- Registros con columnas relación sin fila relacionada (`NULL`) o fechas `NULL`: la búsqueda no falla y no los encuentra por esas columnas.

---

### Task 1: Base compartida (`paging`, `Pagination`, hook del buscador)

**Files:**
- Create: `paging/paging.go`
- Create: `resources/js/hooks/useServerList.ts`
- Modify: `resources/js/components/window/Pagination.tsx`

**Interfaces:**
- Produces (Go): `paging.Sizes []int`, `paging.Default int` (15), `paging.Per(r *web.Request) int`.
- Produces (TS): `useServerList(base: string, search: string, per: number)` devuelve `{ query: string; setQuery(value: string): void; go(page: number): void; setPer(per: number): void }`.
- Produces (TS): `Pagination` acepta `onPerPage?: (per: number) => void`; con él muestra un selector «Filas» con 10/15/25/50/100 junto al texto «Mostrando…». Sigue sin dibujarse si `total === 0`, y el selector se ve aunque haya una sola página.

- [ ] **Step 1: Implement `Per(r *web.Request) int` in `paging/paging.go`**

Lee `per` de `r.URL.Query()`, lo convierte con `strconv.Atoi` y devuelve el valor si está en `Sizes`; si no, `Default`. Package doc de una línea.

- [ ] **Step 2: Implement `useServerList` in `resources/js/hooks/useServerList.ts`**

Extrae la lógica de `resources/js/records/stock/Index.tsx` líneas 24-43: estado `query` inicializado con `search`, efecto con `first` ref y espera de 300 ms que llama `router.get(base, params, { preserveState: true, replace: true })`, y `go(page)`. `params` incluye `q` (recortado, si no está vacío) y `per` (si no es 15). `go` mantiene `q` y `per`. `setPer` navega con `per` y sin `page`.

- [ ] **Step 3: Add the per-page selector to `Pagination`**

Un `<select>` nativo con clases `input py-1`, `aria-label="Filas por página"`, valor `perPage`. Al cambiar llama `onPerPage(Number(value))`. Solo se muestra si llega `onPerPage`.

- [ ] **Step 4: Verify**

Run: `go build ./... && npm run types:check`
Expected: sin errores.

- [ ] **Step 5: Commit**

```bash
git add paging resources/js/hooks/useServerList.ts resources/js/components/window/Pagination.tsx
git commit -m "feat: shared server-side list helpers"
```

---

### Task 2: Roles desde el servidor

**Files:**
- Modify: `handlers/roles/roles.go:39` (`Index`)
- Modify: `resources/js/pages/Roles/Index.tsx`
- Test: `tests/feature/roles_test.go`

**Interfaces:**
- Consumes: `paging.Per`, `useServerList`, `Pagination` con `onPerPage` (Task 1).
- Produces: props de `Roles/Index`: `roles` (solo la página), `listing: { total, page, per_page, last_page }`, `search: string`, `protectedSlug`.

- [ ] **Step 1: Write the failing tests in `tests/feature/roles_test.go`**

Con `newRolesApp(t)` y `asAdmin`. `TestRolesListPagesOnTheServer`: crea 12 roles más por POST `/roles` (nombres `Rol 01`…`Rol 12`); `GET /roles?per=10` → `AssertProp("listing.total", 15)` (3 de siembra + 12), `AssertProp("listing.last_page", 2)`, y `roles` trae 10; `GET /roles?per=10&page=2` trae 5. `TestRolesSearchFindsRowsOnAnyPage`: `GET /roles?q=rol 12` → `listing.total` 1; `?q=zzz` → 0; `?q=%25` → 0. `TestRolesPerPageFallsBackTo15`: `?per=1000` → `listing.per_page` 15.

- [ ] **Step 2: Run the tests to verify they fail**

Run: `go test ./tests/feature -run "RolesList|RolesSearch|RolesPerPage"`
Expected: FAIL (`listing` no existe).

- [ ] **Step 3: Implement `Index` in `handlers/roles/roles.go`**

`r.Query[paging.Request]`-style struct local `ListQuery{ Q string; Page int; Per int }` con `rule.Max(100)` en `Q`, igual que `handlers/records/records.go`. Consulta `model.Query[models.Role]()`; si `Q` no está vacío, `WhereLike("name", "%"+escaped+"%", false)`; `OrderBy("id")`; `Paginate(r, r.Page(paging.Per(r)))`. Devuelve `roles: Items()` y `listing` con `Total()`, `CurrentPage()`, `PerPage()`, `LastPage()`. Si `escapeLike` hace falta aquí, expórtalo desde `bread` en vez de duplicarlo.

- [ ] **Step 4: Update `Roles/Index.tsx`**

Quita `usePages` y el filtro local; usa `useServerList('/roles', search, listing.per_page)`, `SearchBox` ligado a `query`, y `Pagination` con `page={listing.page}`, `lastPage={listing.last_page}`, `total`, `perPage`, `onPage={go}`, `onPerPage={setPer}`. Muestra el mensaje de «Ningún registro coincide…» cuando `listing.total === 0` y hay búsqueda.

- [ ] **Step 5: Run the tests**

Run: `go test ./tests/feature -run Roles && npm run types:check`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add handlers/roles tests/feature/roles_test.go resources/js/pages/Roles/Index.tsx
git commit -m "feat: roles list pages and searches on the server"
```

---

### Task 3: Usuarios desde el servidor

**Files:**
- Modify: `handlers/users/users.go:60` (`Index`) y `extraRolesByUser` (línea 252)
- Modify: `resources/js/pages/Users/Index.tsx`
- Test: `tests/feature/users_test.go`

**Interfaces:**
- Consumes: Task 1 y el patrón de Task 2.
- Produces: props de `Users/Index`: `users` (solo la página), `roles`, `extraRoles` (solo de los usuarios de la página), `listing`, `search`, `role` (id elegido o `"all"`).
- Change: `extraRolesByUser(ctx context.Context, userIDs []int64) (map[int64][]int64, error)` filtra con `WhereIn("user_id", userIDs)`; si `userIDs` está vacío devuelve el mapa vacío sin consultar.

- [ ] **Step 1: Write the failing tests in `tests/feature/users_test.go`**

`TestUsersListPagesOnTheServer`: crea 12 usuarios; `?per=10` da `listing.total` 14 (admin y uno más de la siembra, ajusta al valor real que muestre la siembra) y `listing.last_page` 2. `TestUsersSearchByNameOrEmail`: `?q=luis` encuentra por nombre; `?q=@sol.test` por correo; `?q=zzz` da 0. `TestUsersRoleFilterCombinesWithSearch`: `?role=<id residente>&q=ana` cuenta solo residentes que se llaman Ana; también incluye a quien tenga ese rol como rol extra (tabla `user_roles`).

- [ ] **Step 2: Run to verify they fail**

Run: `go test ./tests/feature -run "UsersList|UsersSearch|UsersRoleFilter"`
Expected: FAIL.

- [ ] **Step 3: Implement `Index` in `handlers/users/users.go`**

`ListQuery{ Q string; Page int; Per int; Role string }`. Construye `model.Query[models.User]()`; con `Q`: `WhereGroup` con `OrWhereLike("name", …)` y `OrWhereLike("email", …)`; con `Role` numérico: `WhereGroup(role_id = ? OR id IN (SELECT user_id FROM user_roles WHERE role_id = ?))` con `OrWhereRaw`; `OrderBy("id")`; `Paginate`. Luego `extraRolesByUser(r, ids)` con los ids de la página.

- [ ] **Step 4: Update `Users/Index.tsx`**

Mismo cambio que Roles. El `Segmented` de rol pasa a navegar con `router.get('/users', { role, q, per }, { preserveState: true, replace: true })` y vuelve a la página 1. Quita el filtrado y `usePages`.

- [ ] **Step 5: Run the tests**

Run: `go test ./tests/feature -run Users && npm run types:check`
Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add handlers/users tests/feature/users_test.go resources/js/pages/Users/Index.tsx
git commit -m "feat: users list pages and searches on the server"
```

---

### Task 4: Registros BREAD con filas por página y búsqueda en todas las columnas

**Files:**
- Modify: `handlers/records/records.go:23` (`perPage` const, `ListQuery`, `index`)
- Modify: `bread/records.go:218` (`searched`)
- Modify: `resources/js/records/stock/Index.tsx`
- Test: `tests/feature/bread_test.go` y `tests/feature/bread_relations_test.go`

**Interfaces:**
- Consumes: `paging.Per`, `useServerList`, `Pagination.onPerPage`.
- Change: `ListQuery` gana `Per int`; `spec.List(r, query.Q, query.Page, paging.Per(r))`.
- Change: `Spec.searched(search string) *db.Query` mira todos los campos `InBrowse` no virtuales según su tipo (abajo).

Cómo busca cada tipo de campo, con el mismo `pattern` escapado:

| Tipo | Condición |
|---|---|
| `Text`, `Textarea`, `Email` | `OrWhereLike(col, pattern, false)` (igual que hoy) |
| `Number`, `Decimal` | `OrWhereRaw("CAST(`col` AS CHAR) LIKE ?", pattern)` |
| `Date`, `DateTime` | `OrWhereRaw("DATE_FORMAT(`col`, '%d/%m/%Y') LIKE ? OR CAST(`col` AS CHAR) LIKE ?", pattern, pattern)` (se busca como se ve y como se guarda) |
| `Boolean` | si el texto buscado, en minúsculas y sin tildes, es prefijo de `si`, `no` → `OrWhereEq(col, 1/0)`; el resto de textos no busca nada aquí |
| `Relation` | `OrWhereRaw("`col` IN (SELECT id FROM `tabla` WHERE `etiqueta` LIKE ?)", pattern)` con `RelationTable` y `RelationLabel` del campo |

Los nombres de columna y tabla salen de `bread_fields` ya validados al crear el BREAD; se citan con acento grave.

- [ ] **Step 1: Write the failing tests**

En `bread_test.go`, con `residentsPath` y el ejemplo existente (línea 256): `TestRecordsSearchMatchesNumbersDatesAndBooleans` crea un registro con un número, una fecha `2026-12-17` y un booleano `true`; `?q=17/12/2026` y `?q=2026-12` → `listing.total` 1; `?q=sí` (y `?q=si`) encuentra el registro con `true` y no el de `false`; `?q=zzz` → 0. En `bread_relations_test.go`, `TestRecordsSearchMatchesRelationLabels`: un cliente con profesión «ingeniero» aparece con `?q=ingen` y no con `?q=medico`. `TestRecordsPerPage`: con 12 registros, `?per=10` da `listing.per_page` 10 y `listing.last_page` 2; `?per=7` cae a 15.

- [ ] **Step 2: Run to verify they fail**

Run: `go test ./tests/feature -run "RecordsSearch|RecordsPerPage"`
Expected: FAIL.

- [ ] **Step 3: Implement the new `searched` in `bread/records.go`**

Siguiendo la tabla de arriba. Un campo `NULL` simplemente no coincide. El grupo vacío (sin columnas que buscar) no debe devolver todas las filas: si no se agregó ninguna condición, la búsqueda no encuentra nada.

- [ ] **Step 4: Use `paging.Per` in `handlers/records/records.go`**

Quita la constante `perPage`; `index` llama `spec.List(r, query.Q, query.Page, paging.Per(r))`.

- [ ] **Step 5: Update `records/stock/Index.tsx`**

Reemplaza las líneas 24-43 por `useServerList(base, search, listing.per_page)` y pasa `onPerPage={setPer}` a `Pagination`. No cambia nada más de la pantalla.

- [ ] **Step 6: Run the tests**

Run: `go test ./tests/feature -run "Bread|Records" && npm run types:check`
Expected: PASS.

- [ ] **Step 7: Run everything**

Run: `go vet ./... && go test ./... && npm run types:check`
Expected: todo en verde.

- [ ] **Step 8: Commit**

```bash
git add bread handlers/records resources/js/records/stock/Index.tsx tests/feature
git commit -m "feat: bread records search every visible column and choose rows per page"
```

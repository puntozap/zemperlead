# Login, empresas (tenants), roles y BREAD — diseño

## Intención
Base del sistema de condominios: varias empresas usan la misma app sin ver los datos de las demás.
Cada empresa tiene usuarios con roles; los roles definen qué pueden hacer (Browse/Read/Edit/Add/Delete)
sobre cada recurso, y el menú se configura desde el panel, al estilo Voyager.

## Metas
- Inicio y cierre de sesión (email + contraseña).
- Empresas (tenants) con datos aislados.
- Roles por empresa y matriz de permisos BREAD editable en pantalla.
- Menú editable (nombre, ícono, ruta, orden, padre, permiso requerido), filtrado por permisos.
- Superadmin: ve las tablas de la base de datos y **crea el BREAD** de una tabla (elige columnas,
  etiquetas y qué campos se listan/editan). No gestiona los datos de las empresas.

## No-metas
- Registro público de empresas (las crea el superadmin).
- Login social, 2FA, verificación de email (más adelante).
- Módulos concretos del condominio (residentes, pagos...): se crean después vía BREAD.

## Antimetas (fracaso aunque "funcione")
- Que un usuario vea o edite datos de otra empresa (el aislamiento es físico: cada empresa tiene su propia base de datos).
- Que la matriz de permisos sea decorativa: debe aplicarse en el servidor, no solo ocultar el menú.

## Restricciones
- Laravel for Go v0.3.0 (sin multiempresa ni roles incluidos), Inertia + React + TS.
- MySQL/MariaDB (cada cambio de tabla en su propia migración: DDL hace commit implícito).
- Proyecto sin git: no se commitea.

## Aproximaciones consideradas
1. **Matriz de permisos + handlers escritos a mano** — claro pero cada tabla nueva exige código.
2. **CRUD genérico estilo Voyager completo** — máxima flexibilidad, casi un framework de admin.
3. **(Elegida) Híbrida:** matriz de permisos + un handler BREAD genérico que se alimenta de la
   definición que el superadmin crea, usando `schema.Tables/Columns` para inspeccionar la base.
   Los módulos con lógica propia siguen pudiendo tener su handler dedicado.

## Decisiones
Modelo tomado de `C:\laragon\www\inventories` (una base central + una base por empresa, resuelta por subdominio), reimplementado en Go. Requisito del usuario, 2026-12-15; reemplaza la decisión inicial de una sola base con `tenant_id` y la de usuarios centrales con membresías.
- **Base central** (`DATABASE_URL`): solo el registro `tenants` (nombre, `slug`, `active`, `database`) y los usuarios del **superadmin** (tabla `users` de la central, que es la que ya existe). Sin datos de condominio.
- **Base de cada empresa** (`condominio_<slug>`): sus propios `users`, roles, permisos, BREAD, menú y todos los datos. Sin columna `tenant_id`. Una persona que trabaja en dos empresas tiene una cuenta en cada una (no hay membresías ni selector de empresa).
- **Resolución por subdominio:** `sol.<APP_DOMAIN>` es la empresa `sol`; el dominio base sin subdominio (por ejemplo `localhost`) es el sitio central del superadmin. En local, `sol.localhost:8000` funciona sin configurar nada.
- El middleware que identifica la empresa corre **antes** de `auth.Session`, para que el usuario de la sesión se cargue de la base correcta. Una sesión se ata a su empresa (se guarda el `slug` al iniciar sesión y se valida en cada petición); si no coincide, se cierra.
- Un subdominio desconocido o una empresa inactiva responde 404.
- La base de una empresa se crea en el mismo servidor MySQL y con las mismas credenciales que la central; solo se guarda su nombre, nunca contraseñas. El nombre se valida con `^[a-z][a-z0-9_]{1,40}$` antes de usarlo en `CREATE DATABASE` (un identificador no se puede parametrizar).
- Dos juegos de migraciones: `database/migrations` (central) y `database/tenantmigrations` (por empresa). `tenant:migrate` aplica las de empresa a todas o a una.
- Una conexión (`*db.DB`, máx. 5 conexiones) por empresa, abierta una sola vez y reutilizada (servicio con mutex); `conn.Context(ctx)` la pone en el contexto de la petición.
- Tablas de cada empresa: `users`, `roles`, `permissions` (rol × recurso × b/r/e/a/d), `breads` (tabla, columnas y opciones), `menus` / `menu_items`.
- Superadmin = usuario de la base central, sin empresa.
- El BREAD genérico solo opera sobre tablas con BREAD registrado, nunca sobre tablas del sistema
  (`users`, `roles`, `permissions`, `sessions`, ...). Nombres de tabla y columna se validan contra
  la inspección del esquema, nunca se interpolan desde la petición.

## Orden de construcción (cada paso con pruebas)
1. Login/logout + `/dashboard` protegido + seeder del superadmin.
2. Empresas: registro `tenants`, base por empresa, identificación por subdominio y sesión atada a la empresa.
3. Roles y matriz BREAD, aplicada con `auth.Ability`.
4. Editor de menú.
5. Superadmin: lista de tablas y creación de BREAD + handler genérico.

## Todo dinámico (requisito del usuario)
- Roles, permisos, menú y BREAD se configuran desde la interfaz; nada exige tocar código ni redeployar.
- Al crear un BREAD se generan solos: sus 5 permisos (B/R/E/A/D), que aparecen en la matriz de
  todos los roles, y un ítem de menú que se puede mover, renombrar o quitar.
- Las pantallas (listado, detalle, formulario) se construyen en el front a partir de la definición del
  BREAD; el handler genérico valida y guarda según los tipos de columna inspeccionados.
- Relaciones (columna `*_id` → otra tabla con BREAD) se muestran como selector con búsqueda.
- Pendiente de confirmar: crear/modificar tablas desde la interfaz (como la herramienta Database de
  Voyager). Por defecto NO: el superadmin solo ve las tablas, que se crean con migraciones.

## Sitio público con SEO (Astro)
- Sin planes ni suscripciones (descartado por el usuario).
- Cada empresa tiene un **subdominio fijo** (`slug.tuapp.com`), guardado en `tenants.slug`.
- Proyecto Astro aparte, en modo servidor (un solo despliegue para todas las empresas): lee el
  `Host`, saca el slug y pide el contenido a una API JSON pública de solo lectura de la app Go.
- La API resuelve la empresa por `Host`, abre su base y solo expone BREAD marcados como "públicos" y filas publicadas.
- Los BREAD públicos añaden campos SEO: título, descripción, imagen OG, slug, publicado.
- Astro genera meta tags, Open Graph, `sitemap.xml`, `robots.txt` y datos estructurados por empresa.
- "Sucursales": supuesto del diseñador, son una tabla más de la empresa (se crea con migración y
  BREAD), no un tipo de tenant distinto. Pendiente de confirmar con el usuario.
- Orden: paso 6, después del BREAD del superadmin.

## Pendiente de decidir (paso 5)
Las definiciones de BREAD viven en la base de cada empresa. Propuesta (como `tenant:copy-bread` de inventories): el superadmin las crea sobre una empresa elegida y un comando las copia a otras.

## Consola de mantenimiento (`/consola`, como `/admin/consola` de inventories)
- Página oculta (fuera del menú), solo para los correos listados en `.env` (`CONSOLE_EMAILS`);
  para cualquier otro usuario responde 404.
- Ejecuta únicamente comandos de una lista blanca registrados en `commands/`, nunca texto libre.
- Cada comando destructivo corre primero en modo simulación (dry-run); aplicar exige confirmación.
- Muestra la salida en pantalla. Endpoints auxiliares para llenar selectores (empresas, roles, menú).
- Adaptada a este producto (multiempresa + BREAD dinámico), no copia de inventories. Comandos iniciales,
  todos con parámetro de empresa (`--slug`) y simulación previa:
  - `tenant:create` — crea empresa con slug, su base de datos migrada, roles base (Administrador, Residente) y menú inicial.
  - `user:reset-password` / `user:assign-role` — soporte a usuarios de una empresa.
  - `tenant:copy-bread` — deja el BREAD de una empresa igual al de otra.
  - `permissions:sync` — regenera los 5 permisos B/R/E/A/D de cada BREAD y los añade a los roles.
  - `menu:rebuild` — repara el menú de una empresa (ítems huérfanos, orden, permisos faltantes).
  - `tenant:audit` — verifica que la base de cada empresa exista, tenga las migraciones al día.
  - `tenant:migrate` — aplica las migraciones de empresa a todas o a una.
  - `migrate:status` — muestra migraciones pendientes antes de aplicar.
- Orden: paso 7. Se amplía la lista cuando existan casos reales.

## Queda al constructor
Diseño visual de las pantallas, nombres exactos de columnas y rutas, catálogo de íconos del menú,
y el detalle de los tipos de campo del BREAD (texto, número, fecha, booleano, relación).

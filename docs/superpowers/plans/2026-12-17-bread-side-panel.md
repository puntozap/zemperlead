# Panel alterno de BREAD — plan (parte 1: Resumen)

Spec: `docs/superpowers/specs/2026-12-17-bread-side-panel-design.md`. Se ejecuta en esta sesión, sin subagentes.

Parte 1 (este plan): configuración del panel en el editor del BREAD + endpoint `GET /b/{slug}/summary` + pestaña «Resumen».
Partes 2 (Nuevo) y 3 (Ayuda): planes aparte.

1. Migración de empresa `add_panel_to_breads` (`date_column`, `panel`, `help`) y campos en `models.Bread`.
2. `bread`: `Panel`, `Definition.{DateColumn,Panel,Help}`, guardar/leer, validar contra el esquema. Tests: validación y guardado.
3. `bread.Spec.Summarize`: cuenta, sumas y grupos con una consulta de agregación; periodo, búsqueda y filtros. Tests: resultados, rango, grupos, permisos.
4. Handler `GET /b/{bread}/summary` (JSON) con permiso «Listar».
5. Editor del BREAD: sección «Panel».
6. Panel derecho de la pantalla con la pestaña «Resumen».

Verificación: `go test ./...`, `go vet`, `gofmt`, `npm run check/types:check/build` y recorrido en navegador.

# Listas con paginado y búsqueda desde el servidor — diseño corto

## Intención
Que las listas crezcan sin que el servidor mande todas las filas ni el navegador las filtre. El paginado y la búsqueda se resuelven en el servidor, y la búsqueda encuentra datos en cualquier página.

## Alcance
- **Registros de las tablas BREAD** (Clientes, Profesiones y toda tabla nueva): ya paginan en el servidor (15 por página, `bread.Spec.List`). Solo cambia el buscador.
- **Usuarios** y **Roles**: pasan de filtrar en el navegador a paginar y buscar en el servidor.

## No-objetivos
Empresas, Tablas de base de datos, la lista de tablas del panel central (BREAD) y Menú quedan como están. El Menú es un árbol que se reordena arrastrando: paginarlo rompe ese arrastre.

## Enfoques considerados
1. **Paginado en el servidor con `?q=&page=`, reutilizando el patrón de los registros** (elegido). Ya está probado en la app y reutiliza el componente `Pagination`.
2. Cargar todo y filtrar en el navegador (lo actual): no escala. Descartado por el usuario.
3. Una API JSON aparte con carga en pantalla: más piezas, sin ventaja aquí. Descartado.

## Diseño
- **Registros:** `Spec.searched` busca en todas las columnas listadas: texto, correo, número, decimal, fecha, fecha-hora (convertidos a texto), «Sí/No» para booleanos y la etiqueta de las relaciones (la profesión de un cliente).
- **Usuarios:** `?q=` (nombre, correo), `?role=` y `?page=`. El servidor devuelve 15 usuarios, el total y los roles extra solo de esa página.
- **Roles:** `?q=` (nombre) y `?page=`.
- **Filas por página:** el usuario elige 10, 15, 25, 50 o 100 en un selector junto al paginado (`?per=`). El servidor solo acepta esos valores y usa 15 si llega otro. Al cambiarlo se vuelve a la página 1. Vale para Registros, Usuarios y Roles.
- **Frontend:** el buscador espera ~300 ms tras la última tecla, pide la página con `router.get(..., { preserveState, replace })` y vuelve a la página 1 al cambiar la búsqueda. Sin resultados muestra «Ningún registro coincide con «…»».
- **Tests:** por pantalla, la página 2 trae las filas correctas; la búsqueda encuentra filas que no están en la primera página; una búsqueda sin coincidencias devuelve la lista vacía.

## Decisiones mías (no confirmadas por el usuario)
- 15 por página por defecto, como el resto de la app, y las opciones 10/15/25/50/100.
- Búsqueda de relaciones por la etiqueta de la tabla relacionada; si una relación fuera muy costosa de buscar, queda fuera y se avisa.

## Pendiente del que construye
Detalles de la consulta SQL para convertir fechas y números a texto según el motor (MySQL).

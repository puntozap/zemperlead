# Pantallas propias de un BREAD

Para cambiar las pantallas de una tabla (por ejemplo `clients`, la dirección `/b/clients`):

1. Copia `resources/js/records/stock/` a `resources/js/pages/Custom/clients/`.
2. Edita `Index.tsx` (listado), `Show.tsx` (detalle) o `Form.tsx` (crear y editar).
   Deja solo los que cambies: los que borres vuelven a ser los de siempre.

La carpeta se llama como la dirección del BREAD (`/b/<nombre>`), que no cambia al renombrar el BREAD.
Rige para todas las empresas que tengan esa tabla. Los permisos siguen aplicándose en el servidor.

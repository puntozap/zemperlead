# Panel alterno de cada pantalla de BREAD — diseño

Fecha: 2026-12-17. Estado: **pendiente de aprobación**.

## Para qué

Cada pantalla de BREAD (`/b/<slug>`) hoy es solo un listado con buscador y un formulario aparte. La persona que usa el sistema necesita, sin salir del listado:

1. **Crear rápido** un registro.
2. **Ver el resultado de un periodo** (por defecto el mes en curso) con rango de fechas, buscador y filtros, y desglosado por una columna, por ejemplo por cliente o por estado.
3. **Pedir ayuda**: un chat que le explica cómo funciona esa pantalla y qué debe hacer.

Todo debe ser **genérico** (sirve para cualquier tabla) y **configurable por el superadmin** desde el editor del BREAD, sin escribir código.

## Metas

- Un panel lateral derecho con tres pestañas: **Nuevo**, **Resumen**, **Ayuda**. Vive en el riel derecho, junto a «Empresa y cuenta» y «Chat».
- El superadmin configura por BREAD: columna de fecha, columnas que se suman o promedian, columna de agrupación, columnas de filtro y un texto de ayuda.
- Una pantalla de BREAD sin configurar funciona con valores por defecto sensatos.
- Cada pestaña respeta los permisos del rol: Nuevo exige «Crear», Resumen exige «Listar», Ayuda exige el permiso «Chat con IA» y que la empresa tenga asistente.

## Fuera de alcance

- Constructor libre de gráficas o tarjetas (tipo Metabase).
- Reportes que cruzan varias tablas, exportar a Excel/PDF, correos programados.
- Que el asistente consulte o modifique datos del condominio: solo explica.
- Permisos por fila: quien puede listar un BREAD ve todos sus registros.

## Lo que sería un fracaso aunque «funcione»

- Que una columna elegida en la configuración abra una puerta a datos que el rol no puede ver o a SQL armado con texto de la petición.
- Que un resumen lento bloquee la pantalla en tablas grandes.
- Que la ayuda invente pasos que el sistema no tiene.

## Alternativas consideradas

- **A. Panel con tres pestañas configurado en el editor del BREAD (elegida).** Genérico, dinámico y con costo acotado: una consulta de agregación por resumen.
- **B. Constructor de widgets libres.** Más flexible, mucho más grande y con más superficie de error.
- **C. Resumen fijo (contar registros del mes).** Más rápido, pero no cumple «dinámico y configurable» ni el desglose por cliente.

## Diseño

### Configuración (editor del BREAD, solo superadmin)

Nueva sección **Panel** en la columna derecha del editor, con:

| Opción | Qué es | Por defecto |
|---|---|---|
| Columna de fecha | Una columna `date` o `datetime` de la tabla, o `created_at` | `created_at` si la tabla tiene fechas automáticas; si no, la primera columna de fecha; si no hay, el resumen no ofrece periodo |
| Se suma | Cero o más columnas numéricas (entero o decimal) | ninguna |
| Se agrupa por | Una columna de texto, sí/no, fecha o **relación** | ninguna |
| Filtros | Cero o más columnas de texto corto, sí/no o relación | ninguna |
| Texto de ayuda | Texto libre, hasta 2000 caracteres: qué hace esta pantalla y qué debe hacer la persona | vacío |

Se guarda en la base de cada empresa, en nuevas columnas de `breads`: `date_column`, `panel` (JSON con `sum`, `group_by`, `filters`) y `help`. Las columnas elegidas se validan contra el esquema real y contra los campos del BREAD, igual que el resto del editor: una columna que no existe o que no está en el BREAD se rechaza.

### Resumen

`GET /b/{slug}/summary?from=&to=&q=&group=&<filtro>=` devuelve JSON:

- `count`: registros del periodo.
- `sums`: la suma de cada columna elegida.
- `groups`: hasta 10 grupos, cada uno con su etiqueta, su cantidad y sus sumas, ordenados por cantidad. Si la columna es una relación, la etiqueta es la columna de título de la tabla relacionada.
- El periodo por defecto es el mes en curso; el rango máximo es de 366 días.
- Todos los nombres de columna salen de la configuración validada; ningún nombre llega de la petición. Los valores van como parámetros.
- Exige el permiso «Listar» del BREAD. Una consulta de agregación con `GROUP BY` y límite; no recorre filas en Go.

### Nuevo

Reutiliza el formulario de «Crear» del BREAD dentro del panel y el mismo endpoint de guardado, con las mismas validaciones. Al guardar, el listado y el resumen se recargan. Exige el permiso «Crear».

### Ayuda

Es el chat del asistente de la empresa (DeepSeek, ya montado), con contexto de la pantalla:

- Al mensaje del sistema se le agregan el nombre del BREAD, sus campos con la etiqueta y el tipo, y el texto de ayuda del superadmin, con la instrucción de explicar solo lo que ahí consta y decir «no lo sé» si no.
- Comparte el historial de conversación del usuario con el chat existente, sin tabla nueva.
- Si la empresa no tiene asistente, la pestaña no aparece.

### Pantalla

El panel se abre desde un ícono nuevo del riel derecho («Panel de la pantalla») que solo aparece en pantallas de BREAD. En móvil se abre como superposición, como el resto de paneles.

## Entrega por partes

1. **Resumen + configuración en el editor.** Es lo más valioso y se prueba solo.
2. **Pestaña Nuevo.**
3. **Pestaña Ayuda.**

Cada parte deja la app funcionando, con tests y recorrido en navegador.

## Decisiones mías, corrígelas si no te sirven

- Sin librería de gráficas en la primera versión: barras horizontales simples con CSS.
- Máximo 10 grupos y 366 días, para acotar el costo.
- El historial de ayuda se mezcla con el del chat general.
- Un BREAD con fechas manuales usa la primera columna de fecha; si hay varias, el superadmin elige.

## Pendientes que quedan abiertos

- Si más adelante hay tablas muy grandes, hará falta un índice sobre la columna de fecha y quizá un tope de tiempo de consulta.
- Mensajes de validación del framework siguen en inglés.

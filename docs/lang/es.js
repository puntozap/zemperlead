/* Español. Para agregar un idioma, copia este archivo con otro código (por ejemplo fr.js) y tradúcelo. */
(window.DOCS_LANGS = window.DOCS_LANGS || {}).es = {
  name: 'Español',
  ui: {
    siteTitle: 'Documentación de zemperLEAD',
    docs: 'docs',
    searchPlaceholder: 'Buscar en la documentación…',
    search: 'Buscar',
    menu: 'Menú',
    openMenu: 'Abrir el menú',
    theme: 'Tema',
    themeLabel: 'Cambiar entre tema claro y oscuro',
    language: 'Idioma',
    sideLabel: 'Menú de la documentación',
    onThisPage: 'En esta página',
    previous: 'Anterior',
    next: 'Siguiente',
    copy: 'Copiar',
    copied: 'Copiado',
    copyManual: 'Selecciona y copia',
    noResults: 'Sin resultados',
    tryAnother: 'Prueba con otra palabra',
    untranslated: 'Esta página todavía no está traducida a este idioma. Se muestra la versión original.'
  },
  groups: { start: 'Empezar', concepts: 'Conceptos', tutorial: 'Tutorial', dev: 'Desarrollo', advanced: 'Avanzado', reference: 'Referencia' },
  pages: [
  {
    id: 'introduction', group: 'start', title: 'Introducción',
    html: `
<p class="lead">zemperLEAD es un panel de administración para varias empresas a la vez. Tú eliges una tabla de la base de datos y el sistema crea solo las pantallas para verla, crearla, editarla y borrarla.</p>

<h2 id="que-es-lead">¿Qué es LEAD?</h2>
<p>LEAD son las iniciales de <strong>L</strong>ist (listar), <strong>E</strong>dit (editar), <strong>A</strong>dd (agregar) y <strong>D</strong>elete (borrar). Son las cuatro cosas que haces con casi cualquier dato: verlo en una lista, cambiarlo, crear uno nuevo y borrarlo.</p>
<p>Imagina que tienes una tabla <code>clients</code> con nombre y DNI. Sin zemperLEAD tendrías que programar cada pantalla a mano. Con zemperLEAD le dices "haz un LEAD de <code>clients</code>" y ya tienes todo, con sus permisos incluidos.</p>

<h2 id="que-incluye">Qué incluye</h2>
<div class="cards">
  <div class="card"><b>Varias empresas</b><span>Cada empresa tiene su propia base de datos y su propia dirección web.</span></div>
  <div class="card"><b>Roles y permisos</b><span>Decides quién puede ver, crear, editar o borrar en cada pantalla.</span></div>
  <div class="card"><b>Constructor de tablas</b><span>Creas tablas y columnas desde el navegador, sin escribir SQL.</span></div>
  <div class="card"><b>Constructor de menú</b><span>Armas el menú lateral de cada empresa arrastrando y ordenando.</span></div>
  <div class="card"><b>Tema por empresa</b><span>Cada empresa puede tener sus colores y su forma de mostrar formularios.</span></div>
  <div class="card"><b>Asistente de IA</b><span>Un chat de ayuda que se puede activar por empresa.</span></div>
</div>

<h2 id="con-que-esta-hecho">Con qué está hecho</h2>
<p>El servidor está escrito en <strong>Go</strong> con el framework Laravel for Go. Las pantallas usan <strong>Inertia, React, TypeScript y Tailwind</strong>. La base de datos es <strong>MySQL 8</strong>.</p>
<div class="note"><p><strong>No necesitas saber Go para usarlo.</strong>Crear tablas, pantallas, roles y menús se hace desde el navegador. Solo necesitas programar si quieres personalizar una pantalla o añadir lógica propia.</p></div>

<h2 id="como-leer">Cómo leer esta documentación</h2>
<ol class="steps">
  <li><strong>Empezar</strong>Instala la app y crea tu primera empresa.</li>
  <li><strong>Conceptos</strong>Entiende cómo se organiza todo. Léelo antes del tutorial: ahorra dudas.</li>
  <li><strong>Tutorial</strong>Crea un módulo completo de Clientes, paso a paso.</li>
  <li><strong>Avanzado y referencia</strong>Consulta cuando lo necesites.</li>
</ol>`
  },
  {
    id: 'requirements', group: 'start', title: 'Requisitos',
    html: `
<p class="lead">Antes de instalar, comprueba que tienes estos tres programas.</p>
<div class="table-wrap"><table>
<tr><th>Programa</th><th>Versión</th><th>Para qué sirve</th></tr>
<tr><td>Go</td><td>1.27 o superior</td><td>Ejecuta el servidor</td></tr>
<tr><td>Node.js y npm</td><td>Una versión actual</td><td>Prepara las pantallas (React)</td></tr>
<tr><td>MySQL</td><td>8</td><td>Guarda los datos</td></tr>
</table></div>
<p>Si usas Laragon en Windows, MySQL ya viene incluido: solo tienes que iniciarlo.</p>
<div class="note"><p><strong>¿Cómo sé si ya los tengo?</strong>Abre una terminal y escribe <code>go version</code>, <code>node -v</code> y <code>mysql --version</code>. Si cada uno responde con un número de versión, está instalado.</p></div>`
  },
  {
    id: 'installation', group: 'start', title: 'Instalación',
    html: `
<p class="lead">Son cinco pasos. Al terminar tendrás la app abierta en <code>http://localhost:8000</code> y tu usuario administrador listo.</p>

<ol class="steps">
  <li><strong>Crea la base de datos central</strong>
    Entra a MySQL y ejecuta:
<pre><code>CREATE DATABASE zemperlead CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;</code></pre>
    Esta base guarda las empresas y al superadmin. Las demás bases se crean solas, una por empresa.</li>
  <li><strong>Crea el archivo de configuración</strong>
    Copia el archivo de ejemplo. En Windows:
<pre><code>copy .env.example .env</code></pre>
    En Mac o Linux: <code>cp .env.example .env</code></li>
  <li><strong>Completa el archivo .env</strong>
    Ábrelo con tu editor y rellena los valores. Mira la tabla de abajo.</li>
  <li><strong>Instala y prepara</strong>
<pre><code>npm install
go run . migrate
go run . db:seed</code></pre>
    <code>migrate</code> crea las tablas de la base central. <code>db:seed</code> crea tu usuario superadmin.</li>
  <li><strong>Arranca la app</strong>
<pre><code>npm run dev</code></pre>
    Abre <code>http://localhost:8000</code> e inicia sesión con el correo y la contraseña que pusiste en el .env.</li>
</ol>

<h2 id="variables">Qué poner en el archivo .env</h2>
<div class="table-wrap"><table>
<tr><th>Variable</th><th>Qué es</th><th>Ejemplo</th></tr>
<tr><td><code>DATABASE_URL</code></td><td>Dónde está la base central</td><td><code>mysql://root@127.0.0.1:3306/zemperlead</code></td></tr>
<tr><td><code>TENANCY_DOMAIN</code></td><td>Dominio bajo el que viven las empresas. En tu computadora usa <code>localhost</code></td><td><code>localhost</code></td></tr>
<tr><td><code>TENANT_DB_PREFIX</code></td><td>Prefijo del nombre de la base de cada empresa. La app solo toca bases con este prefijo</td><td><code>tenant_</code></td></tr>
<tr><td><code>SUPERADMIN_EMAIL</code></td><td>Tu correo de superadmin</td><td><code>tu@correo.com</code></td></tr>
<tr><td><code>SUPERADMIN_PASSWORD</code></td><td>Tu contraseña. Mínimo 8 caracteres. <strong>Obligatoria</strong></td><td><code>una-clave-larga</code></td></tr>
</table></div>

<h2 id="comprobar">Comprobar que funcionó</h2>
<ul>
  <li>Al abrir <code>http://localhost:8000</code> ves la página de inicio y puedes entrar con tu superadmin.</li>
  <li>Tras entrar, el menú muestra Dashboard, Empresas, Base de datos y LEAD.</li>
  <li>Si la página no carga, mira la terminal donde ejecutaste <code>npm run dev</code>: ahí aparece el error.</li>
</ul>
<div class="note"><p><strong>Para producción</strong>Ejecuta <code>npm run build</code> para compilar las pantallas y <code>go run . tenant:migrate</code> en cada despliegue, para que todas las empresas reciban las tablas nuevas.</p></div>

<div class="warn"><p><strong>Si db:seed dice "SUPERADMIN_PASSWORD es obligatorio"</strong>Falta la contraseña en el .env, o tiene menos de 8 caracteres. Escríbela sin comillas ni espacios, por ejemplo <code>SUPERADMIN_PASSWORD=una-clave-larga</code>, y vuelve a ejecutar <code>go run . db:seed</code>. La app se niega a crear un superadmin sin clave para que nadie entre con una contraseña vacía.</p></div>`
  },
  {
    id: 'first-company', group: 'start', title: 'Tu primera empresa',
    html: `
<p class="lead">Una empresa es un cliente de tu sistema, con sus propios usuarios, roles y datos. Vamos a crear una llamada "Sol".</p>

<h2 id="desde-el-navegador">Opción A: desde el navegador</h2>
<ol class="steps">
  <li><strong>Entra al sitio central</strong>Abre <code>http://localhost:8000</code> con tu usuario superadmin.</li>
  <li><strong>Abre Empresas</strong>Está en el menú lateral.</li>
  <li><strong>Crea una nueva</strong>Escribe el nombre (Sol) y la dirección corta, llamada <em>slug</em> (<code>sol</code>). También puedes crear su primer usuario.</li>
</ol>

<h2 id="desde-terminal">Opción B: desde la terminal</h2>
<pre><code>go run . tenant:create sol --name="Sol" --admin-email=admin@sol.test --admin-password=cambia-esta-clave</code></pre>

<h2 id="entrar">Entrar a la empresa</h2>
<p>Cada empresa tiene su propia dirección: el slug va delante del dominio.</p>
<pre><code>http://sol.localhost:8000</code></pre>
<p>Inicia sesión con el correo y la contraseña que pusiste para esa empresa. Vas a ver un panel nuevo y vacío, aislado del resto.</p>

<div class="note"><p><strong>Reglas del slug</strong>Solo minúsculas, números y guiones; empieza con una letra; entre 2 y 31 caracteres. Ejemplos válidos: <code>sol</code>, <code>mi-empresa</code>, <code>tienda2</code>.</p></div>

<p>Lo que pasa por dentro: el sistema crea una base de datos llamada <code>tenant_sol</code>, le aplica todas las migraciones y registra la empresa. Si algo falla en el camino, borra la base a medio crear para no dejar basura.</p>`
  },
  {
    id: 'how-it-works', group: 'concepts', title: 'Cómo funciona',
    html: `
<p class="lead">zemperLEAD tiene dos "lugares": el sitio central, donde mandas tú, y las empresas, donde trabajan tus clientes. Entender esta diferencia resuelve el 80% de las dudas.</p>

<h2 id="dos-lugares">Dos lugares</h2>
<div class="map">
  <div class="box central"><strong>Sitio central</strong> <code>localhost:8000</code><small>Lo usa solo el superadmin. Aquí creas empresas, tablas y pantallas LEAD. Guarda la base "zemperlead".</small></div>
  <div class="arrow">crea y administra ↓</div>
  <div class="row">
    <div class="box"><strong>Empresa Sol</strong> <code>sol.localhost:8000</code><small>Base propia: tenant_sol<br>Sus usuarios, roles, menú y datos</small></div>
    <div class="box"><strong>Empresa Luna</strong> <code>luna.localhost:8000</code><small>Base propia: tenant_luna<br>Sus usuarios, roles, menú y datos</small></div>
    <div class="box"><strong>Empresa …</strong> <code>otra.localhost:8000</code><small>Cada una aislada de las demás</small></div>
  </div>
</div>
<p>Un usuario de Sol nunca ve datos de Luna, porque están en bases de datos distintas. Es como tener un edificio con apartamentos: cada uno tiene su llave y sus muebles.</p>

<h2 id="que-pasa-al-entrar">Qué pasa cuando abres una página</h2>
<ol class="steps">
  <li><strong>Mira la dirección</strong>El sistema lee el subdominio. <code>localhost</code> es el sitio central; <code>sol.localhost</code> es la empresa Sol; una dirección desconocida da error 404.</li>
  <li><strong>Conecta a la base correcta</strong>Si es una empresa, todas las consultas siguientes usan la base de esa empresa.</li>
  <li><strong>Comprueba quién eres</strong>Carga tu sesión. Si la página exige estar dentro y no lo estás, te manda a iniciar sesión.</li>
  <li><strong>Comprueba qué puedes hacer</strong>Mira los permisos de tu rol. Si no tienes permiso, ves el aviso "No tienes permiso para esta acción".</li>
  <li><strong>Dibuja la página</strong>El servidor manda los datos y React dibuja la pantalla, incluido tu menú ya filtrado.</li>
</ol>

<h2 id="que-hay-donde">Qué se hace en cada lugar</h2>
<div class="table-wrap"><table>
<tr><th>Tarea</th><th>Dónde</th></tr>
<tr><td>Crear empresas</td><td>Sitio central</td></tr>
<tr><td>Crear tablas y columnas</td><td>Sitio central (se crean en todas las empresas)</td></tr>
<tr><td>Crear pantallas LEAD</td><td>Sitio central</td></tr>
<tr><td>Usuarios, roles y menú</td><td>Dentro de cada empresa</td></tr>
<tr><td>Usar las pantallas LEAD (listar, crear, editar…)</td><td>Dentro de cada empresa</td></tr>
</table></div>
<div class="note"><p><strong>Por qué da 404</strong>Si entras a <code>/users</code> en el sitio central, o a <code>/tenants</code> dentro de una empresa, verás un 404. No es un fallo: esas páginas solo existen en su lugar.</p></div>

<h2 id="dos-migraciones">Dos carpetas de migraciones</h2>
<p>Una <em>migración</em> es un archivo que describe un cambio en la base de datos. Hay dos carpetas:</p>
<div class="table-wrap"><table>
<tr><th>Carpeta</th><th>Se aplica a</th></tr>
<tr><td><code>database/migrations</code></td><td>La base central</td></tr>
<tr><td><code>database/tenantmigrations</code></td><td>Cada empresa, también las que crees en el futuro</td></tr>
</table></div>
<p>Cuando creas una tabla desde el navegador, el sistema escribe su migración en <code>tenantmigrations</code>. Así las empresas nuevas reciben la misma tabla.</p>`
  },
  {
    id: 'roles-permissions', group: 'concepts', title: 'Roles y permisos',
    html: `
<p class="lead">Un rol es un "puesto" (Administrador, Residente…). Cada rol dice qué acciones permite en cada pantalla. Los usuarios reciben uno o más roles.</p>

<h2 id="acciones">Las cinco acciones</h2>
<p>Para cada pantalla, un rol puede tener estos cinco permisos:</p>
<div class="table-wrap"><table>
<tr><th>Acción</th><th>Qué permite</th></tr>
<tr><td><code>browse</code></td><td>Ver la lista, y que la pantalla aparezca en el menú</td></tr>
<tr><td><code>read</code></td><td>Abrir el detalle de un registro</td></tr>
<tr><td><code>edit</code></td><td>Editar un registro</td></tr>
<tr><td><code>add</code></td><td>Crear un registro nuevo</td></tr>
<tr><td><code>delete</code></td><td>Borrar un registro</td></tr>
</table></div>

<h2 id="que-son-recursos">Sobre qué se dan permisos</h2>
<p>Los permisos se dan sobre <strong>recursos</strong>. Un recurso es una pantalla o sección:</p>
<ul>
  <li>Cuatro fijos: <code>users</code> (Usuarios), <code>roles</code> (Roles), <code>menu</code> (Menú) y <code>chat</code> (Chat con IA).</li>
  <li>Uno más por cada pantalla LEAD que crees. Se llama igual que su slug: si creas el LEAD de clientes con slug <code>clients</code>, aparece el recurso <code>clients</code>.</li>
</ul>

<h2 id="roles-iniciales">Roles con los que nace cada empresa</h2>
<div class="table-wrap"><table>
<tr><th>Rol</th><th>Permisos</th></tr>
<tr><td><strong>Administrador</strong></td><td>Todos. Está protegido: no se le pueden quitar, para que nadie se bloquee a sí mismo.</td></tr>
<tr><td><strong>Residente</strong></td><td>Ninguno al inicio. Tú le das los que quieras.</td></tr>
</table></div>

<h2 id="varios-roles">Un usuario con varios roles</h2>
<p>Un usuario tiene un rol principal y puede tener roles extra. Si <strong>cualquiera</strong> de sus roles permite una acción, el usuario puede hacerla. Los permisos se suman, nunca se restan.</p>

<h2 id="donde-se-configura">Dónde se configura</h2>
<p>Dentro de la empresa: <strong>Administración → Roles</strong>. Verás una tabla con los recursos en filas y las cinco acciones en columnas. Marca lo que cada rol puede hacer y guarda.</p>
<div class="note"><p><strong>Y el superadmin</strong>En el sitio central no existen roles: el superadmin puede hacer todo.</p></div>`
  },
  {
    id: 'menu', group: 'concepts', title: 'El menú',
    html: `
<p class="lead">El menú lateral de cada empresa se arma desde una pantalla de edición. Cada usuario ve solo lo que su rol le permite.</p>

<h2 id="de-donde-sale">De dónde sale el menú</h2>
<ul>
  <li><strong>Sitio central:</strong> el menú es fijo (Dashboard, Empresas, Base de datos y LEAD).</li>
  <li><strong>Dentro de una empresa:</strong> el menú viene de una lista que tú editas. Al crear la empresa trae Dashboard y un grupo "Administración" con Usuarios, Roles y Menú.</li>
</ul>
<p>Si editas ese menú, tus cambios se conservan: el sistema no lo vuelve a poner como estaba.</p>

<h2 id="campos">Qué lleva cada ítem</h2>
<div class="table-wrap"><table>
<tr><th>Campo</th><th>Qué significa</th></tr>
<tr><td>Etiqueta</td><td>El texto que se ve en el menú</td></tr>
<tr><td>Icono</td><td>Uno de: home, shield, users, folder, list, cog, building, document, database</td></tr>
<tr><td>Color</td><td>Un color propio, o <code>brand</code> para usar el color principal de la empresa</td></tr>
<tr><td>URL</td><td>A dónde lleva. Si la dejas vacía, el ítem es un <strong>grupo</strong> que despliega otros ítems dentro</td></tr>
<tr><td>Recurso</td><td>El permiso que decide quién lo ve (por ejemplo <code>clients</code>). Vacío: lo ve cualquier usuario con sesión</td></tr>
<tr><td>Padre</td><td>El grupo en el que va dentro</td></tr>
<tr><td>Activo</td><td>Apágalo para ocultarlo sin borrarlo</td></tr>
</table></div>

<h2 id="reglas">Cuándo aparece un ítem</h2>
<ul>
  <li>Si tiene recurso, aparece solo si algún rol del usuario tiene <code>browse</code> sobre ese recurso.</li>
  <li>Un grupo sin ningún hijo visible se oculta solo.</li>
  <li>Para que una pantalla LEAD aparezca, crea un ítem con URL <code>/b/slug</code> y como recurso el mismo slug.</li>
</ul>
<p>Se edita en <strong>Administración → Menú</strong>: puedes crear, editar, borrar y reordenar.</p>`
  },
  {
    id: 'what-is-a-lead', group: 'concepts', title: 'Qué es una pantalla LEAD',
    html: `
<p class="lead">Un LEAD es la "receta" que le dice al sistema cómo mostrar una tabla: qué columnas listar, cuáles editar y cómo llamarlas.</p>

<h2 id="receta">La receta</h2>
<p>Piensa en la tabla <code>clients</code>. La base de datos solo sabe que tiene columnas <code>name</code>, <code>dni</code> y <code>birthdate</code>. El LEAD añade lo que falta para una pantalla humana:</p>
<ul>
  <li>Cómo se llama en singular y plural ("Cliente", "Clientes").</li>
  <li>Qué dirección tiene: <code>/b/clients</code>.</li>
  <li>Qué columnas aparecen en la lista, en el detalle y en el formulario.</li>
  <li>Cuáles son obligatorias.</li>
  <li>Qué tipo de campo usar para cada una (texto, fecha, desplegable…).</li>
</ul>

<h2 id="tipos">Tipos de campo</h2>
<div class="table-wrap"><table>
<tr><th>Tipo</th><th>Se usa para</th></tr>
<tr><td><code>text</code></td><td>Texto corto</td></tr>
<tr><td><code>textarea</code></td><td>Texto largo</td></tr>
<tr><td><code>email</code></td><td>Correos</td></tr>
<tr><td><code>number</code></td><td>Números enteros</td></tr>
<tr><td><code>decimal</code></td><td>Números con decimales</td></tr>
<tr><td><code>boolean</code></td><td>Sí o no</td></tr>
<tr><td><code>date</code> / <code>datetime</code></td><td>Fecha / fecha con hora</td></tr>
<tr><td><code>relation</code></td><td>Un desplegable con registros de otra tabla</td></tr>
</table></div>
<p>No tienes que elegirlos todos a mano: el sistema <strong>propone</strong> una definición leyendo las columnas, y tú solo la ajustas.</p>

<h2 id="relaciones">Relaciones entre tablas</h2>
<p>Si una columna se llama <code>profession_id</code> y existe una tabla <code>professions</code>, el sistema las relaciona solo y muestra un desplegable con los nombres de las profesiones. También se pueden definir relaciones que no son una columna:</p>
<div class="table-wrap"><table>
<tr><th>Relación</th><th>Significa</th><th>Se puede editar</th></tr>
<tr><td><code>has_one</code></td><td>Un registro tiene uno relacionado</td><td>Solo lectura</td></tr>
<tr><td><code>has_many</code></td><td>Un registro tiene muchos relacionados</td><td>Solo lectura</td></tr>
<tr><td><code>many_to_many</code></td><td>Muchos con muchos, mediante una tabla intermedia</td><td>Sí</td></tr>
</table></div>

<h2 id="limites">Qué tablas se pueden usar</h2>
<ul>
  <li>Debe tener una columna <code>id</code> numérica y automática.</li>
  <li>No puede ser una tabla del sistema (usuarios, roles, permisos, menú, sesiones…). Es una protección: así nadie puede leer contraseñas ni cambiar permisos desde una pantalla LEAD.</li>
</ul>
<div class="note"><p><strong>Nota sobre nombres</strong>En las direcciones y en el código, LEAD aparece como <code>bread</code> (por ejemplo <code>/breads</code> y <code>/b/clients</code>). Es el mismo concepto con su nombre anterior.</p></div>`
  },
  {
    id: 'tutorial', group: 'tutorial', title: 'Crear tu primer módulo',
    html: `
<p class="lead">Vamos a construir el módulo <strong>Clientes</strong>: una lista, un detalle, un formulario para crear y editar, y borrado. Todo desde el navegador, sin programar.</p>

<div class="note"><p><strong>Antes de empezar</strong>Ten la app corriendo, tu superadmin creado y una empresa (mira "Tu primera empresa"). Con <code>APP_ENV=local</code> el constructor de tablas está activo. En producción necesitas definir <code>TABLES_MIGRATIONS_DIR</code>.</p></div>

<h2 id="paso-1">Paso 1. Crear la tabla</h2>
<ol class="steps">
  <li><strong>Entra al sitio central</strong>Como superadmin, abre <strong>Base de datos</strong> y elige crear una tabla nueva.</li>
  <li><strong>Ponle nombre</strong>Escribe <code>clients</code>. Usa minúsculas, números y guion bajo, empezando por una letra.</li>
  <li><strong>Agrega las columnas</strong>No agregues <code>id</code>, <code>created_at</code> ni <code>updated_at</code>: se crean solas.</li>
</ol>
<div class="table-wrap"><table>
<tr><th>Columna</th><th>Tipo</th><th>Opciones</th></tr>
<tr><td><code>name</code></td><td>string</td><td>Longitud 255</td></tr>
<tr><td><code>dni</code></td><td>string</td><td>Único</td></tr>
<tr><td><code>birthdate</code></td><td>date</td><td>Permite vacío</td></tr>
<tr><td><code>active</code></td><td>boolean</td><td></td></tr>
</table></div>
<p>Tipos de columna disponibles: <code>string</code>, <code>text</code>, <code>integer</code>, <code>decimal</code>, <code>boolean</code>, <code>date</code>, <code>datetime</code> y <code>reference</code>. Con <code>reference</code> la columna apunta a otra tabla, por ejemplo <code>profession_id</code> hacia <code>professions</code>.</p>
<p>Al guardar, la tabla se crea <strong>en todas las empresas</strong> y se escribe su migración en <code>database/tenantmigrations/</code>.</p>
<div class="warn"><p><strong>Guarda esa migración en git</strong>Haz commit del archivo nuevo. Así las empresas que crees después, y tu servidor de producción, reciben la misma tabla. Si no se puede escribir el archivo, la tabla se deshace sola para no dejar nada a medias.</p></div>
<p>Para cambiar la tabla más tarde, entra en <strong>Base de datos → columnas</strong>: puedes agregar o quitar columnas, y cada cambio también escribe su migración.</p>

<h2 id="paso-2">Paso 2. Crear la pantalla LEAD</h2>
<ol class="steps">
  <li><strong>Abre LEAD</strong>En el menú del sitio central. Verás la lista de tablas. Solo se pueden usar las que tienen <code>id</code> automático y no son del sistema.</li>
  <li><strong>Elige clients</strong>El sistema propone una definición leyendo las columnas. Tú la ajustas.</li>
  <li><strong>Revisa los ajustes generales</strong></li>
</ol>
<div class="table-wrap"><table>
<tr><th>Ajuste</th><th>Qué hace</th><th>Para Clientes</th></tr>
<tr><td>Slug</td><td>La dirección: <code>/b/slug</code></td><td><code>clients</code></td></tr>
<tr><td>Singular y plural</td><td>Nombres que se ven en pantalla</td><td>Cliente / Clientes</td></tr>
<tr><td>Icono y color</td><td>Aspecto en el menú</td><td>El que prefieras</td></tr>
<tr><td>Columna de título</td><td>Qué texto nombra a cada registro</td><td><code>name</code></td></tr>
<tr><td>Orden</td><td>Cómo se ordena la lista</td><td><code>name</code>, ascendente</td></tr>
<tr><td>Ayuda</td><td>Texto de ayuda para quien use la pantalla</td><td>Opcional</td></tr>
</table></div>
<p>Para cada columna decide qué hacer con ella:</p>
<ul>
  <li><strong>Browse:</strong> aparece en la lista. El sistema marca hasta 5 por defecto.</li>
  <li><strong>Read:</strong> aparece en el detalle.</li>
  <li><strong>Add:</strong> se pide al crear. <strong>Edit:</strong> se puede cambiar al editar.</li>
  <li><strong>Required:</strong> es obligatoria.</li>
  <li><strong>Tipo:</strong> cómo se muestra (texto, fecha, desplegable…).</li>
</ul>
<div class="note"><p><strong>Cada empresa tiene sus LEAD</strong>El LEAD se guarda dentro de una empresa. Para llevarlo a las demás empresas que tengan esa tabla usa <strong>Copiar</strong> (mira "Copiar un LEAD a otras empresas").</p></div>

<h2 id="paso-3">Paso 3. Dar permisos a un rol</h2>
<p>Crear la pantalla no basta: nadie puede usarla hasta que un rol tenga permisos. El Administrador ya los tiene todos; los demás roles empiezan sin ninguno.</p>
<ol class="steps">
  <li><strong>Entra en la empresa</strong>Por ejemplo <code>sol.localhost:8000</code>, como administrador.</li>
  <li><strong>Abre Administración → Roles</strong>Edita el rol que quieras, por ejemplo Residente. Verás la fila "Clientes" en la tabla de permisos.</li>
  <li><strong>Marca las acciones</strong>Por ejemplo <code>browse</code> y <code>read</code> si solo debe consultar. Guarda.</li>
</ol>

<h2 id="paso-4">Paso 4. Ponerlo en el menú</h2>
<ol class="steps">
  <li><strong>Abre Administración → Menú</strong>Y crea un ítem nuevo.</li>
  <li><strong>Rellena los campos</strong>Etiqueta: <code>Clientes</code>. URL: <code>/b/clients</code>. Recurso: <code>clients</code>. Elige icono y color.</li>
  <li><strong>Guarda y ordénalo</strong>Arrástralo a la posición que quieras.</li>
</ol>
<p>Poner el recurso es importante: así el ítem solo se ve para quien tenga <code>browse</code>.</p>

<h2 id="paso-5">Paso 5. Probarlo</h2>
<p>Entra con un usuario del rol que configuraste y comprueba:</p>
<ul>
  <li>Aparece <strong>Clientes</strong> en el menú lateral.</li>
  <li>Puedes crear, editar y borrar solo si tu rol lo permite.</li>
  <li>Si quitas <code>browse</code> al rol, el ítem desaparece. Si alguien escribe <code>/b/clients</code> a mano, ve el aviso "No tienes permiso para esta acción".</li>
</ul>
<div class="note"><p><strong>¡Listo!</strong>Ya sabes el ciclo completo: tabla → LEAD → permisos → menú. Repítelo para cualquier módulo nuevo.</p></div>`
  },
  {
    id: 'pieces', group: 'dev', title: 'Las piezas y cuándo usar cada una',
    html: `
<p class="lead">Para hacer un módulo intervienen varias piezas. No siempre necesitas todas: según lo que quieras, usas más o menos. Esta página te ayuda a elegir el camino.</p>

<h2 id="las-piezas">Las piezas</h2>
<div class="table-wrap"><table>
<tr><th>Pieza</th><th>Qué es, en simple</th><th>Dónde vive</th><th>Cómo se crea</th></tr>
<tr><td><strong>Tabla</strong></td><td>Donde se guardan los datos (filas y columnas)</td><td>La base de datos de cada empresa</td><td>Desde el navegador, o con una migración</td></tr>
<tr><td><strong>Migración</strong></td><td>Un archivo que cuenta cómo crear o cambiar una tabla</td><td><code>database/tenantmigrations/</code></td><td>Sola (constructor de tablas) o con <code>make:migration</code></td></tr>
<tr><td><strong>Modelo</strong></td><td>La tabla vista desde Go: una estructura con un campo por columna</td><td><code>models/</code></td><td>A mano</td></tr>
<tr><td><strong>LEAD</strong></td><td>La receta que convierte una tabla en pantallas</td><td>Se guarda en la base de datos</td><td>Desde el navegador</td></tr>
<tr><td><strong>Modelo de LEAD</strong></td><td>Reglas extra para un LEAD: filtrar filas, validar, modificar antes de guardar</td><td><code>custom/</code></td><td><code>make:controller</code></td></tr>
<tr><td><strong>Controlador de LEAD</strong></td><td>Cambia lo que hace una acción del LEAD (listar, crear…)</td><td><code>custom/</code></td><td><code>make:controller</code></td></tr>
<tr><td><strong>Handler</strong></td><td>El controlador de una página propia: recibe la petición y responde</td><td><code>handlers/</code></td><td>A mano</td></tr>
<tr><td><strong>Ruta</strong></td><td>Une una dirección web con un handler</td><td><code>routes/web.go</code></td><td>A mano</td></tr>
<tr><td><strong>Vista</strong></td><td>La pantalla que ve el usuario, en React</td><td><code>resources/js/pages/</code></td><td>A mano, o <code>make:screen</code> para copiar la de un LEAD</td></tr>
<tr><td><strong>Permiso</strong></td><td>Quién puede hacer qué sobre una pantalla</td><td><code>rbac/</code> (o automático en un LEAD)</td><td>Automático en un LEAD; a mano en una página propia</td></tr>
</table></div>

<div class="note"><p><strong>Una palabra que verás en el código: bread</strong>En pantalla todo se llama LEAD, pero en el código el nombre interno sigue siendo <code>bread</code> (la carpeta <code>bread/</code>, <code>bread.RegisterController</code>, la dirección <code>/breads</code>). Es exactamente lo mismo que LEAD.</p></div>

<h2 id="que-camino">Qué camino tomar</h2>
<div class="table-wrap"><table>
<tr><th>Lo que necesitas</th><th>Camino</th><th>Código</th></tr>
<tr><td>Ver, crear, editar y borrar datos de una tabla</td><td><strong>Solo un LEAD</strong> (mira el Tutorial)</td><td>Ninguno</td></tr>
<tr><td>Lo mismo, pero con reglas: no permitir ciertos valores, filtrar filas, completar campos al guardar</td><td><strong>LEAD + modelo de LEAD</strong></td><td>Un poco de Go</td></tr>
<tr><td>Cambiar lo que hace una acción (por ejemplo, redirigir o añadir datos al listar)</td><td><strong>LEAD + controlador de LEAD</strong></td><td>Un poco de Go</td></tr>
<tr><td>Que la pantalla se vea distinta (otras columnas, otro diseño)</td><td><strong>LEAD + pantallas propias</strong> (<code>make:screen</code>)</td><td>React</td></tr>
<tr><td>Una pantalla que reúne varias tablas (un resumen, un panel, un reporte)</td><td><strong><code>make:page</code></strong> (mira "Páginas que combinan tablas")</td><td>Un poco de Go y React</td></tr>
<tr><td>Algo que no es "una tabla con CRUD": un asistente de pasos, un flujo propio</td><td><strong>Handler + ruta + vista + permiso</strong></td><td>Go y React</td></tr>
</table></div>
<div class="note"><p><strong>Regla práctica</strong>Empieza siempre por un LEAD. Solo sube al siguiente nivel cuando la pantalla estándar de verdad no alcance. Casi todo se resuelve con las dos primeras filas.</p></div>

<h2 id="donde-esta-cada-cosa">Cómo se conectan</h2>
<p>El camino de una petición, de la dirección hasta la pantalla, en una página propia:</p>
<ol class="steps">
  <li><strong>Ruta</strong>En <code>routes/web.go</code>: "la dirección <code>/notes</code> la atiende <code>notes.Index</code>".</li>
  <li><strong>Handler</strong>En <code>handlers/notes/</code>: comprueba el permiso, pide los datos al modelo y los manda a la vista.</li>
  <li><strong>Modelo</strong>En <code>models/</code>: lee las filas de la tabla.</li>
  <li><strong>Vista</strong>En <code>resources/js/pages/Notes/Index.tsx</code>: dibuja los datos que recibió.</li>
</ol>`
  },
  {
    id: 'migrations', group: 'dev', title: 'Migraciones y tablas',
    html: `
<p class="lead">Una migración es un archivo de código que crea o cambia una tabla. Se guardan en el proyecto, así todos los entornos (tu computadora, el servidor, una empresa nueva) quedan con las mismas tablas.</p>

<h2 id="dos-formas">Dos formas de tener una tabla</h2>
<ul>
  <li><strong>Desde el navegador</strong> (sitio central → Base de datos). El sistema crea la tabla y escribe la migración por ti. Es lo más rápido y está explicado en el Tutorial.</li>
  <li><strong>Escribiendo la migración tú</strong>. Úsalo cuando la tabla necesita algo que el constructor no ofrece, por ejemplo índices especiales.</li>
</ul>

<h2 id="central-o-empresa">Central o empresa</h2>
<div class="table-wrap"><table>
<tr><th>Carpeta</th><th>Lista donde se registra</th><th>Se aplica con</th></tr>
<tr><td><code>database/migrations/</code></td><td><code>migrations.All</code></td><td><code>go run . migrate</code> (base central)</td></tr>
<tr><td><code>database/tenantmigrations/</code></td><td><code>tenantmigrations.All</code></td><td><code>go run . tenant:migrate</code> (todas las empresas)</td></tr>
</table></div>
<p>Las tablas de negocio (clientes, notas, facturas…) van siempre en <code>tenantmigrations</code>: cada empresa debe tener la suya.</p>

<h2 id="crear-migracion">Crear una migración</h2>
<ol class="steps">
  <li><strong>Genera el archivo</strong>
<pre><code>go run . make:migration create_notes_table</code></pre>
  El comando crea el archivo con la fecha delante del nombre. Revisa en qué carpeta lo dejó y, si hace falta, muévelo a <code>database/tenantmigrations/</code>.</li>
  <li><strong>Escribe qué debe hacer</strong>
<pre><code>package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

func createNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(120)
		table.Text("body").Nullable()
		table.Timestamps()
	})
}</code></pre>
  <code>ID()</code> crea la columna <code>id</code> automática. <code>Timestamps()</code> crea <code>created_at</code> y <code>updated_at</code>. <code>Nullable()</code> permite dejar el campo vacío.</li>
  <li><strong>Regístrala en la lista</strong>
  Una migración que no está en la lista no se ejecuta. Añádela al final de <code>tenantmigrations.All</code>, en <code>database/tenantmigrations/tenantmigrations.go</code>:
<pre><code>{Name: "2026_12_20_120000_create_notes_table", Run: createNotesTable},</code></pre>
  El nombre debe ser único y mantener el orden por fecha.</li>
  <li><strong>Aplícala</strong>
<pre><code>go run . tenant:migrate</code></pre></li>
</ol>

<h2 id="cambiar-tabla">Cambiar una tabla existente</h2>
<p>No edites una migración que ya se ejecutó. Crea una nueva que haga el cambio. Por ejemplo, para añadir una fecha de nacimiento a <code>clients</code>:</p>
<pre><code>func addBirthdateToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.Date("birthdate").Nullable()
	})
}</code></pre>
<p>Y se registra igual que la anterior.</p>

<h2 id="relaciones-fk">Relacionar con otra tabla</h2>
<p>Para que una fila apunte a otra (una nota que pertenece a un usuario):</p>
<pre><code>table.ForeignID("user_id").References("users").CascadeOnDelete()</code></pre>
<p><code>CascadeOnDelete()</code> borra las notas si se borra el usuario. Si usas el nombre <code>profession_id</code> para apuntar a <code>professions</code>, el LEAD detecta la relación solo.</p>

<div class="warn"><p><strong>Regla de oro</strong>Una migración se escribe una vez y no se edita después de ejecutarse en algún servidor. Si te equivocaste, crea otra que lo corrija.</p></div>`
  },
  {
    id: 'models', group: 'dev', title: 'Modelos',
    html: `
<p class="lead">En este proyecto la palabra "modelo" se usa para dos cosas parecidas. Aquí las separamos para que no se confundan.</p>

<h2 id="modelo-go">1. El modelo de Go: la tabla como código</h2>
<p>Es una estructura que tiene un campo por cada columna. Sirve para leer y guardar filas desde tu código. Se escribe en <code>models/</code>:</p>
<pre><code>package models

import "time"

type Note struct {
	ID        int64     \`json:"id"\`
	Title     string    \`json:"title"\`
	Body      *string   \`json:"body"\`
	CreatedAt time.Time \`json:"created_at"\`
	UpdatedAt time.Time \`json:"updated_at"\`
}</code></pre>
<ul>
  <li>El nombre de la estructura (<code>Note</code>) corresponde a la tabla en plural (<code>notes</code>), igual que <code>Role</code> usa <code>roles</code> y <code>MenuItem</code> usa <code>menu_items</code>.</li>
  <li>Las etiquetas <code>json</code> son el nombre con el que el dato viaja a la pantalla.</li>
  <li>Una columna que admite vacío se declara como puntero (<code>*string</code>, <code>*int64</code>). Por eso <code>Body</code> es <code>*string</code>.</li>
</ul>

<h2 id="usar-modelo">Usar el modelo</h2>
<p>Dentro de un handler, <code>r</code> es la petición actual. Pasarlo a las funciones hace que la consulta use la base de la empresa correcta.</p>
<div class="table-wrap"><table>
<tr><th>Quiero…</th><th>Código</th></tr>
<tr><td>Listar todo, ordenado</td><td><code>model.Query[models.Note]().OrderBy("id").Get(r)</code></td></tr>
<tr><td>Filtrar por una columna</td><td><code>model.Query[models.Note]().WhereEq("title", "Hola").Get(r)</code></td></tr>
<tr><td>Traer la primera coincidencia</td><td><code>model.Query[models.Role]().WhereEq("slug", "admin").First(r)</code></td></tr>
<tr><td>Saber si existe</td><td><code>model.Query[models.Role]().WhereEq("slug", "admin").Exists(r)</code></td></tr>
<tr><td>Contar</td><td><code>model.Query[models.MenuItem]().Count(r)</code></td></tr>
<tr><td>Crear una fila</td><td><code>note := models.Note{Title: "Hola"}</code> y luego <code>model.Create(r, &amp;note)</code></td></tr>
<tr><td>Buscar por el número de la dirección</td><td><code>model.FromRoute[models.Note](r, "note")</code> (para rutas como <code>/notes/{note}/edit</code>)</td></tr>
<tr><td>Borrar con un filtro</td><td><code>model.Query[models.Note]().WhereEq("id", id).Delete(r)</code></td></tr>
</table></div>
<p>Cuando varios cambios deben ir juntos (todos o ninguno), envuélvelos en <code>db.Transaction</code>. Así lo hace el handler de roles al crear un rol con todos sus permisos.</p>

<h2 id="modelo-lead">2. El modelo de LEAD: reglas para una pantalla</h2>
<p>Es otra cosa: un conjunto de "ganchos" que se enganchan a un LEAD para cambiar cómo se leen y guardan sus filas. Se crea con:</p>
<pre><code>go run . make:controller notes</code></pre>
<p>y queda en <code>custom/notes.go</code>. Todos los ganchos son opcionales; el que no pongas no hace nada.</p>
<div class="table-wrap"><table>
<tr><th>Gancho</th><th>Cuándo corre</th><th>Para qué sirve</th></tr>
<tr><td><code>Scope</code></td><td>En cada lectura, cambio o borrado</td><td>Limitar a qué filas llega el LEAD</td></tr>
<tr><td><code>Rules</code></td><td>Al recibir un formulario, antes de guardar</td><td>Validar y devolver errores</td></tr>
<tr><td><code>Saving</code></td><td>Justo antes de guardar</td><td>Cambiar los valores que se van a guardar. Si devuelve error, no se guarda</td></tr>
<tr><td><code>Saved</code></td><td>Después de guardar, en la misma transacción</td><td>Hacer algo más (por ejemplo, registrar un aviso). Si devuelve error, se deshace el guardado</td></tr>
</table></div>

<h3 id="ejemplo-modelo-lead">Ejemplo</h3>
<pre><code>bread.RegisterModel(bread.Model{
	Name:  "Note",
	Table: "notes",

	// Solo se ven las notas que no están archivadas.
	Scope: func(q *db.Query) *db.Query {
		return q.WhereEq("archived", false)
	},

	// No se permite un título prohibido.
	Rules: func(ctx context.Context, id int64, values db.Values) validation.Errors {
		var invalid validation.Errors
		if strings.EqualFold(values["title"].(string), "prohibido") {
			invalid.Add("title", "Ese título no se puede usar.")
		}
		return invalid
	},

	// El título siempre se guarda en mayúsculas.
	Saving: func(ctx context.Context, id int64, values db.Values) error {
		values["title"] = strings.ToUpper(values["title"].(string))
		return nil
	},
})</code></pre>
<p>En <code>Rules</code>, el número <code>id</code> vale 0 cuando se está creando una fila nueva. En <code>Saved</code>, el valor <code>adding</code> es verdadero si fue una creación.</p>
<div class="note"><p><strong>Para activarlo</strong>Recompila la app, abre el LEAD en el sitio central y elige el modelo <code>Note</code> en su lista. Un modelo solo se puede elegir en un LEAD de su misma tabla.</p></div>`
  },
  {
    id: 'controllers', group: 'dev', title: 'Controladores y rutas',
    html: `
<p class="lead">Un controlador recibe lo que el usuario pide y decide qué responder. Aquí hay dos tipos: los de los LEAD (para ajustar una pantalla ya creada) y los handlers (para páginas propias).</p>

<h2 id="controlador-lead">Controlador de un LEAD</h2>
<p>Un LEAD ya trae siete acciones listas. Con un controlador cambias solo las que quieras. Se crea con <code>go run . make:controller notes</code> y se escribe en <code>custom/notes.go</code>:</p>
<pre><code>bread.RegisterController(bread.Controller{
	Name: "NotesController",

	Index: func(r *web.Request, spec bread.Spec, generic bread.Handler) *web.Response {
		// Aquí puedes hacer algo antes o después de la lista normal.
		return generic(r)
	},

	Destroy: func(r *web.Request, spec bread.Spec, generic bread.Handler) *web.Response {
		// Impedir el borrado: volver a la lista sin borrar.
		return web.Redirect("/b/" + spec.Bread.Slug)
	},
})</code></pre>
<div class="table-wrap"><table>
<tr><th>Acción</th><th>Cuándo se llama</th></tr>
<tr><td><code>Index</code></td><td>La lista de registros</td></tr>
<tr><td><code>Show</code></td><td>El detalle de uno</td></tr>
<tr><td><code>Create</code></td><td>Mostrar el formulario vacío</td></tr>
<tr><td><code>Store</code></td><td>Guardar uno nuevo</td></tr>
<tr><td><code>Edit</code></td><td>Mostrar el formulario para editar</td></tr>
<tr><td><code>Update</code></td><td>Guardar los cambios</td></tr>
<tr><td><code>Destroy</code></td><td>Borrar</td></tr>
</table></div>
<ul>
  <li><code>generic(r)</code> ejecuta lo que la pantalla haría por defecto. Llámalo cuando solo quieras añadir algo.</li>
  <li><code>spec</code> trae la definición del LEAD: su slug, sus campos, etc.</li>
  <li>Una acción que no declares sigue siendo la genérica.</li>
</ul>
<div class="warn"><p><strong>Seguridad incluida</strong>Cada acción corre <em>después</em> de comprobar el permiso del rol. Si el usuario no puede, tu código ni se ejecuta.</p></div>

<h2 id="handler">Handler: una página propia</h2>
<p>Cuando lo que necesitas no es un CRUD de tabla, escribes un handler. Es una función por cada acción, en su propia carpeta dentro de <code>handlers/</code>. Siguen siempre los mismos nombres: <code>Index</code>, <code>Create</code>, <code>Store</code>, <code>Edit</code>, <code>Update</code> y <code>Destroy</code>.</p>
<p>Cada función hace lo mismo, en este orden:</p>
<ol class="steps">
  <li><strong>Comprueba el permiso</strong>
<pre><code>if err := auth.Authorize(r, policies.Can("notes", rbac.Browse)); err != nil {
	return web.Fail(err)
}</code></pre></li>
  <li><strong>Valida lo que llegó</strong> (en las acciones que reciben un formulario)
<pre><code>form, err := r.Validate[StoreNote]()
if err != nil {
	return web.Fail(err)
}</code></pre></li>
  <li><strong>Trabaja con los datos</strong>Lee o guarda usando el modelo.</li>
  <li><strong>Responde</strong>Con una pantalla (<code>inertia.Render</code>) o redirigiendo (<code>web.RedirectRoute</code>).</li>
</ol>

<h3 id="validar">Cómo se valida un formulario</h3>
<p>Se declara una estructura con los campos esperados y una función <code>Rules</code> con las reglas:</p>
<pre><code>type StoreNote struct {
	Title string \`json:"title"\`
	Body  string \`json:"body"\`
}

func (f *StoreNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&amp;f.Title, rule.Required, rule.Max(120)),
	)
}</code></pre>
<p>Reglas que usa el proyecto: <code>rule.Required</code>, <code>rule.Max(n)</code>, <code>rule.Min(n)</code> y <code>rule.Email</code>. Si algo no cumple, el usuario ve el error junto al campo.</p>

<h3 id="respuestas">Qué puede responder un handler</h3>
<div class="table-wrap"><table>
<tr><th>Respuesta</th><th>Qué hace</th></tr>
<tr><td><code>inertia.Render("Notes/Index", props)</code></td><td>Muestra la pantalla React <code>Notes/Index</code> con esos datos</td></tr>
<tr><td><code>web.RedirectRoute("notes.index")</code></td><td>Lleva al usuario a otra ruta por su nombre</td></tr>
<tr><td><code>web.Redirect("/dashboard")</code></td><td>Lleva a una dirección escrita</td></tr>
<tr><td><code>inertia.Flash(r, "toast", "Nota creada.")</code></td><td>Deja un aviso que aparece una vez, tras redirigir</td></tr>
<tr><td><code>web.Fail(err)</code></td><td>Responde con el error (sin permiso, no encontrado, validación…)</td></tr>
<tr><td><code>web.Abort(404)</code></td><td>Responde con un código de error</td></tr>
</table></div>

<h2 id="rutas">Rutas</h2>
<p>Una ruta une una dirección con un handler. Se escriben en <code>routes/web.go</code>, dentro del grupo que corresponda:</p>
<pre><code>route.Middleware(auth.Authenticate{}, tenants.RequireTenant{}).Group(func(route *routing.Router) {
	route.Get("/notes", notes.Index).Name("notes.index")
	route.Get("/notes/create", notes.Create).Name("notes.create")
	route.Post("/notes", notes.Store).Name("notes.store")
	route.Get("/notes/{note}/edit", notes.Edit).Name("notes.edit")
	route.Put("/notes/{note}", notes.Update).Name("notes.update")
	route.Delete("/notes/{note}", notes.Destroy).Name("notes.destroy")
})</code></pre>
<ul>
  <li><strong>Verbo:</strong> <code>Get</code> para mostrar, <code>Post</code> para crear, <code>Put</code> para cambiar, <code>Delete</code> para borrar.</li>
  <li><strong>{note}:</strong> un trozo variable de la dirección. Con <code>model.FromRoute[models.Note](r, "note")</code> traes esa fila.</li>
  <li><strong>Name:</strong> el nombre de la ruta, para redirigir sin escribir la dirección.</li>
  <li><strong>Grupo:</strong> elige el correcto. Para una página de empresa usa el grupo con <code>RequireTenant</code>; para una del sitio central, el de <code>RequireCentral</code>.</li>
</ul>
<p>Comprueba que quedó registrada con <code>go run . route:list</code>.</p>`
  },
  {
    id: 'views', group: 'dev', title: 'Vistas (pantallas)',
    html: `
<p class="lead">Una vista es una pantalla escrita en React. El servidor no manda HTML: manda datos, y la vista los dibuja. Esa unión se llama Inertia.</p>

<h2 id="como-se-conecta">Cómo se conecta con el servidor</h2>
<p>El nombre que pones en el handler es la ruta del archivo dentro de <code>resources/js/pages/</code>:</p>
<div class="table-wrap"><table>
<tr><th>En el handler</th><th>Archivo que se muestra</th></tr>
<tr><td><code>inertia.Render("Notes/Index", …)</code></td><td><code>resources/js/pages/Notes/Index.tsx</code></td></tr>
<tr><td><code>inertia.Render("Roles/Edit", …)</code></td><td><code>resources/js/pages/Roles/Edit.tsx</code></td></tr>
</table></div>
<p>Los datos del segundo parámetro llegan a la vista como <em>props</em>: <code>inertia.Props{"notes": notes}</code> se recibe como <code>notes</code>.</p>

<h2 id="esqueleto">El esqueleto de una vista</h2>
<pre><code>import { Head } from '@inertiajs/react';

import Window from '../../components/window/Window';

interface Note {
    id: number;
    title: string;
}

interface Props {
    notes: Note[];
}

export default function Index({ notes }: Props) {
    return (
        &lt;&gt;
            &lt;Head title="Notas" /&gt;
            &lt;Window title="Notas"&gt;
                &lt;ul&gt;
                    {notes.map((note) =&gt; (
                        &lt;li key={note.id}&gt;{note.title}&lt;/li&gt;
                    ))}
                &lt;/ul&gt;
            &lt;/Window&gt;
        &lt;/&gt;
    );
}</code></pre>
<ul>
  <li><strong>Head</strong> pone el título de la pestaña del navegador.</li>
  <li><strong>Window</strong> es el marco que usan todas las pantallas de la app: título, barra de acciones y contenido.</li>
  <li><strong>Props</strong> describe qué datos recibe la vista. Debe coincidir con lo que manda el handler.</li>
</ul>
<div class="note"><p><strong>No añades el menú ni la barra</strong>El diseño general (menú lateral, barra de título) lo pone solo <code>AppLayout</code> a todas las pantallas. Las de inicio de sesión usan <code>GuestLayout</code>. Tu vista solo dibuja su contenido.</p></div>

<h2 id="mostrar-segun-permisos">Mostrar botones según permisos</h2>
<p>El servidor ya comparte con cada pantalla los permisos del usuario. Con <code>useCan</code> preguntas si puede hacer algo:</p>
<pre><code>import { Link } from '@inertiajs/react';
import { useCan } from '../../components/Can';

const can = useCan();

{can('notes', 'add') &amp;&amp; (
    &lt;Link href="/notes/create" className="btn btn-primary"&gt;Nueva nota&lt;/Link&gt;
)}</code></pre>
<p>Ocultar un botón es solo comodidad. La seguridad real está en el handler, que comprueba el permiso otra vez.</p>

<h2 id="navegar">Navegar y enviar</h2>
<div class="table-wrap"><table>
<tr><th>Quiero…</th><th>Uso</th></tr>
<tr><td>Un enlace a otra pantalla</td><td><code>&lt;Link href="/notes"&gt;</code></td></tr>
<tr><td>Borrar y recargar</td><td><code>router.delete('/notes/' + note.id)</code></td></tr>
<tr><td>Un formulario con errores y estado de envío</td><td><code>useForm</code> de Inertia</td></tr>
</table></div>
<pre><code>import { useForm } from '@inertiajs/react';

const { data, setData, post, processing, errors } = useForm({ title: '', body: '' });

function submit(e: React.FormEvent) {
    e.preventDefault();
    post('/notes');
}</code></pre>
<p>Si el handler devuelve errores de validación, llegan solos en <code>errors</code>, por ejemplo <code>errors.title</code>.</p>

<h2 id="vistas-de-lead">Vistas de un LEAD</h2>
<p>Un LEAD usa tres pantallas estándar que reciben siempre datos con esta forma:</p>
<div class="table-wrap"><table>
<tr><th>Pantalla</th><th>Props principales</th></tr>
<tr><td><code>Index</code></td><td><code>bread</code> (la definición), <code>fields</code> (columnas), <code>listing</code> (filas y paginación), <code>search</code>, <code>panel</code></td></tr>
<tr><td><code>Show</code></td><td><code>bread</code>, <code>fields</code>, <code>record</code> (la fila), <code>title</code></td></tr>
<tr><td><code>Form</code></td><td>Las mismas, más lo que necesita el formulario (se usa para crear y para editar)</td></tr>
</table></div>
<p>No las escribas desde cero. Cópialas y modifícalas:</p>
<pre><code>go run . make:screen notes</code></pre>
<p>Quedan en <code>resources/js/pages/Custom/notes/</code> y la app las usa automáticamente solo para esa tabla. Los originales están en <code>resources/js/records/stock/</code> si quieres verlos como ejemplo.</p>

<h2 id="compilar">Ver tus cambios</h2>
<p>Con <code>npm run dev</code> activo, la pantalla se actualiza sola al guardar el archivo. Antes de subir a producción, ejecuta:</p>
<pre><code>npm run types:check
npm run build</code></pre>
<p>El primero revisa que los tipos coincidan; el segundo prepara la versión final.</p>`
  },
  {
    id: 'code-module', group: 'dev', title: 'Ejemplo: un módulo con código',
    html: `
<p class="lead">Vamos a construir el módulo <strong>Notas</strong> escribiendo cada pieza: tabla, modelo, handler, ruta, vista, permiso y menú. Es el mismo ciclo que usarías para cualquier página propia.</p>
<div class="note"><p><strong>Si solo necesitas ver y editar datos</strong>no hace falta nada de esto: un LEAD lo resuelve sin código. Usa este camino para páginas que no son un CRUD de tabla, o para entender cómo encaja todo.</p></div>

<h2 id="n1">1. La tabla</h2>
<p>Crea la migración y regístrala, como se explica en "Migraciones y tablas":</p>
<pre><code>func createNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(120)
		table.Text("body").Nullable()
		table.Timestamps()
	})
}</code></pre>
<pre><code>go run . tenant:migrate</code></pre>

<h2 id="n2">2. El modelo</h2>
<p>En <code>models/note.go</code>:</p>
<pre><code>package models

import "time"

type Note struct {
	ID        int64     \`json:"id"\`
	Title     string    \`json:"title"\`
	Body      *string   \`json:"body"\`
	CreatedAt time.Time \`json:"created_at"\`
	UpdatedAt time.Time \`json:"updated_at"\`
}</code></pre>

<h2 id="n3">3. El permiso</h2>
<p>Una página propia no es un LEAD, así que su permiso no aparece solo. Añádelo a la lista de recursos en <code>rbac/rbac.go</code>:</p>
<pre><code>var Resources = []Resource{
	{Key: "users", Label: "Usuarios"},
	{Key: "roles", Label: "Roles"},
	{Key: "menu", Label: "Menú"},
	{Key: "chat", Label: "Chat con IA"},
	{Key: "notes", Label: "Notas"},
}</code></pre>
<p>Las empresas que ya existen no tienen todavía la fila de permisos de Notas. Se crean con una migración de empresa, igual que se hizo para el chat:</p>
<pre><code>func grantNotesPermissions(ctx context.Context) error {
	return rbac.SeedDefaultRoles(ctx)
}</code></pre>
<p>Regístrala en <code>tenantmigrations.All</code> y ejecuta <code>go run . tenant:migrate</code>. El rol Administrador recibe todos los permisos; los demás empiezan sin ninguno.</p>

<h2 id="n4">4. El handler</h2>
<p>En <code>handlers/notes/notes.go</code>:</p>
<pre><code>package notes

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/models"
	"zemperlead/policies"
	"zemperlead/rbac"
)

type StoreNote struct {
	Title string \`json:"title"\`
	Body  string \`json:"body"\`
}

func (f *StoreNote) Rules() validation.Rules {
	return validation.For(f, rule.Field(&amp;f.Title, rule.Required, rule.Max(120)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("notes", rbac.Browse)); err != nil {
		return web.Fail(err)
	}

	notes, err := model.Query[models.Note]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notes/Index", inertia.Props{"notes": notes})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("notes", rbac.Add)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreNote]()
	if err != nil {
		return web.Fail(err)
	}

	note := models.Note{Title: form.Title}
	if form.Body != "" {
		note.Body = &amp;form.Body
	}
	if err := model.Create(r, &amp;note); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Nota «"+note.Title+"» creada.")

	return web.RedirectRoute("notes.index")
}</code></pre>

<h2 id="n5">5. La ruta</h2>
<p>En <code>routes/web.go</code>, añade el import <code>"zemperlead/handlers/notes"</code> y las rutas dentro del grupo de empresa (el que usa <code>RequireTenant</code>):</p>
<pre><code>route.Get("/notes", notes.Index).Name("notes.index")
route.Post("/notes", notes.Store).Name("notes.store")</code></pre>

<h2 id="n6">6. La vista</h2>
<p>En <code>resources/js/pages/Notes/Index.tsx</code>:</p>
<pre><code>import { Head, useForm } from '@inertiajs/react';

import { useCan } from '../../components/Can';
import Window from '../../components/window/Window';

interface Note {
    id: number;
    title: string;
    body: string | null;
}

export default function Index({ notes }: { notes: Note[] }) {
    const can = useCan();
    const { data, setData, post, processing, errors, reset } = useForm({ title: '', body: '' });

    function submit(e: React.FormEvent) {
        e.preventDefault();
        post('/notes', { onSuccess: () =&gt; reset() });
    }

    return (
        &lt;&gt;
            &lt;Head title="Notas" /&gt;
            &lt;Window title="Notas"&gt;
                {can('notes', 'add') &amp;&amp; (
                    &lt;form onSubmit={submit} className="mb-6 grid max-w-xl gap-3"&gt;
                        &lt;input
                            value={data.title}
                            onChange={(e) =&gt; setData('title', e.target.value)}
                            placeholder="Título"
                        /&gt;
                        {errors.title &amp;&amp; &lt;p className="text-sm text-red-600"&gt;{errors.title}&lt;/p&gt;}
                        &lt;textarea
                            value={data.body}
                            onChange={(e) =&gt; setData('body', e.target.value)}
                            placeholder="Contenido"
                        /&gt;
                        &lt;button className="btn btn-primary" disabled={processing}&gt;Guardar nota&lt;/button&gt;
                    &lt;/form&gt;
                )}

                &lt;ul className="divide-y"&gt;
                    {notes.map((note) =&gt; (
                        &lt;li key={note.id} className="py-3"&gt;
                            &lt;strong&gt;{note.title}&lt;/strong&gt;
                            {note.body &amp;&amp; &lt;p&gt;{note.body}&lt;/p&gt;}
                        &lt;/li&gt;
                    ))}
                &lt;/ul&gt;
            &lt;/Window&gt;
        &lt;/&gt;
    );
}</code></pre>

<h2 id="n7">7. El menú</h2>
<p>Entra en la empresa y abre <strong>Administración → Menú</strong>. Crea un ítem con etiqueta <code>Notas</code>, URL <code>/notes</code> y recurso <code>notes</code>. Luego, en <strong>Roles</strong>, marca <code>browse</code> y <code>add</code> para el rol que deba usarlo.</p>

<h2 id="n8">8. Probarlo</h2>
<ol class="steps">
  <li><strong>Compila y arranca</strong>Detén la app y ejecuta <code>npm run dev</code>.</li>
  <li><strong>Revisa la ruta</strong><code>go run . route:list</code> debe mostrar <code>/notes</code>.</li>
  <li><strong>Entra con el rol</strong>Aparece "Notas" en el menú, puedes guardar una nota y verla en la lista.</li>
  <li><strong>Prueba sin permiso</strong>Con un rol sin <code>browse</code> el ítem no aparece, y entrar a <code>/notes</code> a mano muestra "No tienes permiso para esta acción".</li>
</ol>
<div class="warn"><p><strong>Si algo no sale</strong>Revisa en este orden: que la migración esté en la lista <code>All</code>, que el recurso esté en <code>rbac.Resources</code>, que la ruta esté dentro del grupo de empresa, y que el nombre en <code>inertia.Render</code> coincida con el archivo de <code>pages/</code>.</p></div>`
  },
  {
    id: 'custom-screens', group: 'advanced', title: 'Pantallas propias',
    html: `
<p class="lead">Las pantallas LEAD sirven para casi todo. Si necesitas que una tabla se vea distinta, puedes copiar las pantallas estándar y editarlas.</p>
<h2 id="comando">El comando</h2>
<pre><code>go run . make:screen clients</code></pre>
<p>Crea tres archivos de React en <code>resources/js/pages/Custom/clients/</code>:</p>
<div class="table-wrap"><table>
<tr><th>Archivo</th><th>Pantalla</th></tr>
<tr><td><code>Index.tsx</code></td><td>La lista</td></tr>
<tr><td><code>Show.tsx</code></td><td>El detalle</td></tr>
<tr><td><code>Form.tsx</code></td><td>El formulario de crear y editar</td></tr>
</table></div>
<p>Desde ese momento la app usa tus copias para esa tabla y las estándar para las demás.</p>
<h2 id="solo-algunas">Copiar solo algunas</h2>
<pre><code>go run . make:screen clients --only=Index,Form</code></pre>
<div class="note"><p><strong>No sobrescribe nada</strong>Si ya existen esos archivos, el comando se detiene y te avisa. Bórralos primero si quieres empezar de nuevo.</p></div>
<div class="warn"><p><strong>Crea primero el LEAD</strong>El comando se niega a ejecutarse si ninguna empresa tiene ya un LEAD con esa dirección. Así un error de escritura no deja pantallas que nadie ve nunca. Crea el LEAD en el sitio central y luego ejecuta el comando.</p></div>
<div class="note"><p><strong>Todas las empresas comparten estas pantallas</strong>Los archivos son parte del proyecto, así que toda empresa que tenga un LEAD con esa dirección usa las mismas pantallas. Los datos siguen siendo los de cada empresa. Para una pantalla que no esté atada a una tabla, mira "Páginas que combinan tablas".</p></div>`
  },
  {
    id: 'custom-logic', group: 'advanced', title: 'Lógica propia (controladores)',
    html: `
<p class="lead">Si necesitas cambiar lo que pasa al listar, crear o editar (validaciones, filtros, acciones extra), puedes darle a un LEAD su propio modelo y controlador en Go.</p>
<h2 id="crear">Crear el esqueleto</h2>
<pre><code>go run . make:controller clients</code></pre>
<p>Escribe el archivo <code>custom/clients.go</code> con un modelo y un controlador ya registrados. Opcionalmente, <code>--table=nombre</code> indica la tabla si no coincide con el slug.</p>
<h2 id="activar">Activarlo</h2>
<ol class="steps">
  <li><strong>Recompila</strong>Detén y vuelve a arrancar la app.</li>
  <li><strong>Edita el LEAD</strong>En el sitio central, abre el LEAD de clientes.</li>
  <li><strong>Elige modelo y controlador</strong>Verás <code>Clients</code> y <code>ClientsController</code> en las listas.</li>
</ol>
<h2 id="como-actua">Cómo actúa</h2>
<p>Cada acción del controlador (<code>Index</code>, <code>Show</code>, <code>Create</code>, <code>Edit</code>…) puede reemplazar a la acción genérica. Si no defines una, se usa la genérica.</p>
<div class="warn"><p><strong>La seguridad no se salta</strong>Tu controlador siempre se ejecuta <em>después</em> de comprobar el permiso del rol. No hace falta que repitas esa comprobación.</p></div>`
  },
  {
    id: 'standalone-page', group: 'advanced', title: 'Páginas que combinan tablas',
    html: `
<p class="lead">Un LEAD muestra una tabla. Cuando necesitas una pantalla que reúna varias tablas (un resumen, un panel, un reporte), creas una página propia. El comando <code>make:page</code> escribe el punto de partida.</p>

<h2 id="comando">El comando</h2>
<pre><code>go run . make:page summary --tables=unidades,residentes</code></pre>
<p>Lee las columnas reales de esas tablas y crea dos archivos:</p>
<div class="table-wrap"><table>
<tr><th>Archivo</th><th>Qué tiene</th></tr>
<tr><td><code>handlers/summary/summary.go</code></td><td>Un handler <code>Index</code> que comprueba el permiso y lee las primeras 100 filas de cada tabla. Una estructura por tabla, con un campo por columna</td></tr>
<tr><td><code>resources/js/pages/Summary/Index.tsx</code></td><td>Una página de React que muestra cada tabla en su propia sección</td></tr>
</table></div>
<p>A diferencia de <code>make:screen</code>, <strong>no</strong> necesita un LEAD: la página no está atada a una sola tabla.</p>

<h2 id="tres-pasos">Los tres pasos que faltan a mano</h2>
<p>El comando los imprime al terminar. No toca tus archivos existentes, así tú mantienes el control:</p>
<ol class="steps">
  <li><strong>Añade la ruta</strong>En <code>routes/web.go</code>, importa el handler y añade, dentro del grupo que usa <code>RequireTenant</code>:
<pre><code>route.Get("/summary", summary.Index).Name("summary.index")</code></pre></li>
  <li><strong>Añade el permiso</strong>En <code>rbac/rbac.go</code>, añade <code>{Key: "summary", Label: "Summary"}</code> a <code>Resources</code>. Luego añade una migración de empresa que llame a <code>rbac.SeedDefaultRoles(ctx)</code>, para que las empresas que ya existen reciban la fila de permisos (mira "Ejemplo: un módulo con código").</li>
  <li><strong>Ponla en el menú</strong>En la empresa, crea un ítem de menú con la URL <code>/summary</code> y el recurso <code>summary</code>.</li>
</ol>

<h2 id="combinar">Combinar las tablas</h2>
<p>La página generada muestra cada tabla por separado. Es el punto de partida: desde ahí editas el handler para unirlas con el constructor de consultas (<code>Join</code>, <code>LeftJoin</code>), y cambias la página para mostrar el resultado como quieras.</p>

<h2 id="reglas">Reglas y límites</h2>
<ul>
  <li>El nombre solo lleva letras y números, empieza con una letra y no puede ser una palabra reservada de Go (<code>type</code>, <code>map</code>…).</li>
  <li>Las tablas deben existir en al menos una empresa activa. Las columnas se leen de la primera empresa que las tiene todas.</li>
  <li>Las tablas del sistema (usuarios, roles, permisos, menú…) se rechazan, para que una página no pueda exponer contraseñas.</li>
  <li>Nunca sobrescribe: si el handler o la página ya existen, el comando se detiene.</li>
  <li>Como toda pantalla, la página la comparten todas las empresas. Los datos que muestra son los de cada empresa, porque cada una tiene su propia base de datos.</li>
</ul>`
  },
  {
    id: 'copy-lead', group: 'advanced', title: 'Copiar un LEAD a otras empresas',
    html: `
<p class="lead">Un LEAD se define dentro de una empresa. Cuando ya lo tienes a tu gusto, puedes llevarlo a todas las demás de una vez.</p>
<h2 id="como">Cómo funciona</h2>
<ol class="steps">
  <li><strong>Prepara el LEAD</strong>Ajústalo en una empresa hasta que esté como quieres.</li>
  <li><strong>Pulsa Copiar</strong>En la lista de LEAD (<code>/breads</code>).</li>
  <li><strong>El sistema recorre las otras empresas</strong>En las que tengan esa tabla, crea el LEAD si no existe o reemplaza sus ajustes si ya existe.</li>
</ol>
<div class="note"><p><strong>¿Por qué ves "bread" en la dirección?</strong>LEAD y <code>bread</code> son lo mismo. En pantalla se llama LEAD, pero el nombre interno del código y de las direcciones sigue siendo <code>bread</code>: por eso la lista de LEAD está en <code>/breads</code>.</p></div>
<div class="note"><p><strong>Si una empresa falla</strong>Esa empresa se queda como estaba y el aviso final te dice cuál y por qué. Las demás se actualizan igualmente.</p></div>`
  },
  {
    id: 'commands', group: 'reference', title: 'Comandos',
    html: `
<p class="lead">Se ejecutan desde la carpeta del proyecto, con <code>go run . comando</code>.</p>
<div class="table-wrap"><table>
<tr><th>Comando</th><th>Qué hace</th></tr>
<tr><td><code>migrate</code></td><td>Crea o actualiza las tablas de la base central</td></tr>
<tr><td><code>db:seed</code></td><td>Crea el superadmin con los datos del .env</td></tr>
<tr><td><code>tenant:create sol --name="Sol" --admin-email=… --admin-password=…</code></td><td>Crea una empresa con su base y su primer usuario</td></tr>
<tr><td><code>tenant:migrate</code></td><td>Aplica migraciones pendientes a todas las empresas</td></tr>
<tr><td><code>make:screen slug</code></td><td>Copia las pantallas estándar de un LEAD para editarlas. Debe existir ya un LEAD con esa dirección</td></tr>
<tr><td><code>make:page nombre --tables=a,b</code></td><td>Crea una página propia que reúne varias tablas</td></tr>
<tr><td><code>make:controller slug</code></td><td>Crea modelo y controlador para un LEAD</td></tr>
<tr><td><code>route:list</code></td><td>Lista todas las rutas de la app</td></tr>
<tr><td><code>list</code></td><td>Muestra todos los comandos disponibles</td></tr>
</table></div>
<h2 id="npm-go">Otros comandos útiles</h2>
<div class="table-wrap"><table>
<tr><th>Comando</th><th>Qué hace</th></tr>
<tr><td><code>npm run dev</code></td><td>Arranca la app para desarrollar</td></tr>
<tr><td><code>npm run build</code></td><td>Compila las pantallas para producción</td></tr>
<tr><td><code>npm run types:check</code></td><td>Revisa los tipos de TypeScript</td></tr>
<tr><td><code>go test ./...</code></td><td>Corre todas las pruebas</td></tr>
<tr><td><code>go vet ./...</code></td><td>Busca errores en el código Go</td></tr>
<tr><td><code>gofmt -w .</code></td><td>Da formato al código Go</td></tr>
</table></div>
<p>Para correr solo un grupo de pruebas: <code>go test ./tests/feature -run Menu</code>.</p>`
  },
  {
    id: 'structure', group: 'reference', title: 'Estructura del proyecto',
    html: `
<p class="lead">Qué hay en cada carpeta, para saber dónde mirar.</p>
<div class="table-wrap"><table>
<tr><th>Carpeta</th><th>Qué contiene</th></tr>
<tr><td><code>bootstrap/app.go</code></td><td>El punto donde se conecta todo: rutas, middleware, base de datos y los datos que se envían a todas las páginas</td></tr>
<tr><td><code>routes/</code></td><td>Las direcciones de la app (<code>web.go</code>, <code>api.go</code>)</td></tr>
<tr><td><code>handlers/</code></td><td>Una carpeta por recurso (users, roles, menuitems, records, breads, tables, tenants, chat…) con lo que pasa en cada dirección</td></tr>
<tr><td><code>models/</code></td><td>Las tablas como código: User, Role, Permission, MenuItem, Bread, Tenant</td></tr>
<tr><td><code>tenants/</code></td><td>Detecta la empresa por el subdominio y protege rutas del sitio central o de empresa</td></tr>
<tr><td><code>tenancy/</code></td><td>Crea, migra, abre y borra la base de cada empresa</td></tr>
<tr><td><code>rbac/</code></td><td>Roles y la tabla de permisos</td></tr>
<tr><td><code>policies/</code></td><td>La regla "¿puede este usuario hacer esto?"</td></tr>
<tr><td><code>menu/</code></td><td>Construye el menú según los permisos</td></tr>
<tr><td><code>bread/</code></td><td>El motor de los LEAD</td></tr>
<tr><td><code>tables/</code></td><td>El constructor de tablas y columnas, que escribe las migraciones</td></tr>
<tr><td><code>custom/</code></td><td>Modelos y controladores propios de cada LEAD</td></tr>
<tr><td><code>theme/</code></td><td>Colores por empresa</td></tr>
<tr><td><code>ai/</code></td><td>Asistente de IA</td></tr>
<tr><td><code>commands/</code></td><td>Los comandos de consola</td></tr>
<tr><td><code>database/migrations/</code></td><td>Cambios de la base central</td></tr>
<tr><td><code>database/tenantmigrations/</code></td><td>Cambios que se aplican a cada empresa</td></tr>
<tr><td><code>database/seeders/</code></td><td>Datos iniciales (el superadmin)</td></tr>
<tr><td><code>resources/js/pages/</code></td><td>Las pantallas en React</td></tr>
<tr><td><code>tests/feature/</code></td><td>Pruebas automáticas</td></tr>
</table></div>`
  },
  {
    id: 'troubleshooting', group: 'reference', title: 'Problemas frecuentes',
    html: `
<p class="lead">Si algo no funciona, busca aquí tu síntoma.</p>
<div class="table-wrap"><table>
<tr><th>Qué ves</th><th>Por qué pasa y cómo arreglarlo</th></tr>
<tr><td><code>SUPERADMIN_PASSWORD es obligatorio en .env…</code></td><td>Falta la contraseña en el .env, o tiene menos de 8 caracteres. Defínela y repite <code>go run . db:seed</code>.</td></tr>
<tr><td>404 en <code>sol.localhost:8000</code></td><td>La empresa no existe o está inactiva. Revisa la lista de Empresas en el sitio central, y que <code>TENANCY_DOMAIN</code> sea <code>localhost</code>.</td></tr>
<tr><td>404 en <code>/users</code>, <code>/roles</code>, <code>/menu</code> o <code>/b/…</code> en el sitio central</td><td>Esas páginas son solo de empresa. Entra por el subdominio de una empresa.</td></tr>
<tr><td>404 en <code>/tenants</code>, <code>/breads</code> o <code>/database</code> dentro de una empresa</td><td>Esas páginas son solo del sitio central.</td></tr>
<tr><td>No puedo crear tablas desde el navegador</td><td>Solo funciona con <code>APP_ENV=local</code>. En producción define <code>TABLES_MIGRATIONS_DIR</code>.</td></tr>
<tr><td>Mi módulo nuevo no aparece en el menú</td><td>Falta crear el ítem en Menú, o el rol del usuario no tiene <code>browse</code> sobre ese recurso.</td></tr>
<tr><td>"No tienes permiso para esta acción"</td><td>El rol no tiene esa acción sobre el recurso. Ajusta la tabla de permisos en Roles.</td></tr>
<tr><td>Una tabla no se puede usar como LEAD</td><td>Necesita una columna <code>id</code> numérica y automática, y no ser una tabla del sistema.</td></tr>
<tr><td>Una empresa nueva no tiene mi tabla</td><td>Falta la migración en <code>database/tenantmigrations</code>. Haz commit de la que escribió el constructor y ejecuta <code>go run . tenant:migrate</code>.</td></tr>
</table></div>`
  }
  ]
};

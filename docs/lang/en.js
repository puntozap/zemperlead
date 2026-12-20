/* English. This is the default language: the page order and any missing translation come from here. */
(window.DOCS_LANGS = window.DOCS_LANGS || {}).en = {
  name: 'English',
  ui: {
    siteTitle: 'zemperLEAD docs',
    docs: 'docs',
    searchPlaceholder: 'Search the documentation…',
    search: 'Search',
    menu: 'Menu',
    openMenu: 'Open the menu',
    theme: 'Theme',
    themeLabel: 'Switch between light and dark theme',
    language: 'Language',
    sideLabel: 'Documentation menu',
    onThisPage: 'On this page',
    previous: 'Previous',
    next: 'Next',
    copy: 'Copy',
    copied: 'Copied',
    copyManual: 'Select and copy',
    noResults: 'No results',
    tryAnother: 'Try another word',
    untranslated: 'This page is not translated into this language yet. The original version is shown.'
  },
  groups: { start: 'Getting started', concepts: 'Concepts', tutorial: 'Tutorial', dev: 'Development', advanced: 'Advanced', reference: 'Reference' },
  pages: [
  {
    id: 'introduction', group: 'start', title: 'Introduction',
    html: `
<p class="lead">zemperLEAD is an admin panel for several companies at once. You pick a database table and the system builds the screens to view, create, edit and delete its rows.</p>

<h2 id="what-is-lead">What is LEAD?</h2>
<p>LEAD stands for <strong>L</strong>ist, <strong>E</strong>dit, <strong>A</strong>dd and <strong>D</strong>elete. Those are the four things you do with almost any data: see it in a list, change it, create a new one and remove it.</p>
<p>Imagine a <code>clients</code> table with a name and an ID number. Without zemperLEAD you would code every screen by hand. With zemperLEAD you say "make a LEAD for <code>clients</code>" and you get everything, permissions included.</p>

<h2 id="what-is-included">What is included</h2>
<div class="cards">
  <div class="card"><b>Several companies</b><span>Each company has its own database and its own web address.</span></div>
  <div class="card"><b>Roles and permissions</b><span>You decide who can view, create, edit or delete on each screen.</span></div>
  <div class="card"><b>Table builder</b><span>Create tables and columns from the browser, with no SQL.</span></div>
  <div class="card"><b>Menu builder</b><span>Arrange each company's sidebar menu by ordering and dragging.</span></div>
  <div class="card"><b>Theme per company</b><span>Each company can have its own colors and form layout.</span></div>
  <div class="card"><b>AI assistant</b><span>A help chat you can turn on per company.</span></div>
</div>

<h2 id="built-with">Built with</h2>
<p>The server is written in <strong>Go</strong> with the Laravel for Go framework. The screens use <strong>Inertia, React, TypeScript and Tailwind</strong>. The database is <strong>MySQL 8</strong>.</p>
<div class="note"><p><strong>You do not need to know Go to use it.</strong>Creating tables, screens, roles and menus is done from the browser. You only need to code if you want to customize a screen or add your own logic.</p></div>

<h2 id="how-to-read">How to read this documentation</h2>
<ol class="steps">
  <li><strong>Getting started</strong>Install the app and create your first company.</li>
  <li><strong>Concepts</strong>Understand how everything is organized. Read it before the tutorial: it saves questions.</li>
  <li><strong>Tutorial</strong>Build a complete Clients module, step by step.</li>
  <li><strong>Development, advanced and reference</strong>Look things up when you need them.</li>
</ol>`
  },
  {
    id: 'requirements', group: 'start', title: 'Requirements',
    html: `
<p class="lead">Before installing, check that you have these three programs.</p>
<div class="table-wrap"><table>
<tr><th>Program</th><th>Version</th><th>What it is for</th></tr>
<tr><td>Go</td><td>1.27 or newer</td><td>Runs the server</td></tr>
<tr><td>Node.js and npm</td><td>A current version</td><td>Builds the screens (React)</td></tr>
<tr><td>MySQL</td><td>8</td><td>Stores the data</td></tr>
</table></div>
<p>If you use Laragon on Windows, MySQL is already included: you only need to start it.</p>
<div class="note"><p><strong>How do I know if I already have them?</strong>Open a terminal and type <code>go version</code>, <code>node -v</code> and <code>mysql --version</code>. If each one answers with a version number, it is installed.</p></div>`
  },
  {
    id: 'installation', group: 'start', title: 'Installation',
    html: `
<p class="lead">It takes five steps. At the end you will have the app open at <code>http://localhost:8000</code> and your administrator user ready.</p>

<ol class="steps">
  <li><strong>Create the central database</strong>
    Open MySQL and run:
<pre><code>CREATE DATABASE zemperlead CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;</code></pre>
    This database stores the companies and the superadmin. The other databases are created automatically, one per company.</li>
  <li><strong>Create the settings file</strong>
    Copy the example file. On Windows:
<pre><code>copy .env.example .env</code></pre>
    On Mac or Linux: <code>cp .env.example .env</code></li>
  <li><strong>Fill in the .env file</strong>
    Open it in your editor and fill in the values. See the table below.</li>
  <li><strong>Install and prepare</strong>
<pre><code>npm install
go run . migrate
go run . db:seed</code></pre>
    <code>migrate</code> creates the central database tables. <code>db:seed</code> creates your superadmin user.</li>
  <li><strong>Start the app</strong>
<pre><code>npm run dev</code></pre>
    Open <code>http://localhost:8000</code> and sign in with the email and password you put in the .env file.</li>
</ol>

<h2 id="variables">What to put in the .env file</h2>
<div class="table-wrap"><table>
<tr><th>Variable</th><th>What it is</th><th>Example</th></tr>
<tr><td><code>DATABASE_URL</code></td><td>Where the central database is</td><td><code>mysql://root@127.0.0.1:3306/zemperlead</code></td></tr>
<tr><td><code>TENANCY_DOMAIN</code></td><td>The domain the companies live under. On your computer use <code>localhost</code></td><td><code>localhost</code></td></tr>
<tr><td><code>TENANT_DB_PREFIX</code></td><td>Prefix of each company's database name. The app only touches databases with this prefix</td><td><code>tenant_</code></td></tr>
<tr><td><code>SUPERADMIN_EMAIL</code></td><td>Your superadmin email</td><td><code>you@email.com</code></td></tr>
<tr><td><code>SUPERADMIN_PASSWORD</code></td><td>Your password. At least 8 characters. <strong>Required</strong></td><td><code>a-long-password</code></td></tr>
</table></div>

<h2 id="check">Check that it worked</h2>
<ul>
  <li>When you open <code>http://localhost:8000</code> you see the home page and can sign in with your superadmin.</li>
  <li>After signing in, the menu shows Dashboard, Companies, Database and LEAD.</li>
  <li>If the page does not load, look at the terminal where you ran <code>npm run dev</code>: the error appears there.</li>
</ul>
<div class="note"><p><strong>For production</strong>Run <code>npm run build</code> to build the screens, and <code>go run . tenant:migrate</code> on every deploy, so all companies receive the new tables.</p></div>

<div class="warn"><p><strong>If db:seed says "SUPERADMIN_PASSWORD es obligatorio"</strong>The password is missing from the .env file, or it has fewer than 8 characters. Write it without quotes or spaces, for example <code>SUPERADMIN_PASSWORD=a-long-password</code>, and run <code>go run . db:seed</code> again. The app refuses to create a superadmin without a password so nobody can sign in with an empty one.</p></div>`
  },
  {
    id: 'first-company', group: 'start', title: 'Your first company',
    html: `
<p class="lead">A company is a customer of your system, with its own users, roles and data. Let's create one called "Sol".</p>

<h2 id="from-the-browser">Option A: from the browser</h2>
<ol class="steps">
  <li><strong>Enter the central site</strong>Open <code>http://localhost:8000</code> with your superadmin user.</li>
  <li><strong>Open Companies</strong>It is in the sidebar menu.</li>
  <li><strong>Create a new one</strong>Type the name (Sol) and the short address, called the <em>slug</em> (<code>sol</code>). You can also create its first user.</li>
</ol>

<h2 id="from-the-terminal">Option B: from the terminal</h2>
<pre><code>go run . tenant:create sol --name="Sol" --admin-email=admin@sol.test --admin-password=change-this-password</code></pre>

<h2 id="sign-in">Sign in to the company</h2>
<p>Each company has its own address: the slug goes in front of the domain.</p>
<pre><code>http://sol.localhost:8000</code></pre>
<p>Sign in with the email and password you set for that company. You will see a new, empty panel, isolated from everything else.</p>

<div class="note"><p><strong>Slug rules</strong>Only lowercase letters, numbers and hyphens; it starts with a letter; 2 to 31 characters. Valid examples: <code>sol</code>, <code>my-company</code>, <code>shop2</code>.</p></div>

<p>What happens inside: the system creates a database called <code>tenant_sol</code>, applies all the migrations to it and registers the company. If something fails along the way, it drops the half-created database so no leftovers remain.</p>`
  },
  {
    id: 'how-it-works', group: 'concepts', title: 'How it works',
    html: `
<p class="lead">zemperLEAD has two "places": the central site, where you are in charge, and the companies, where your customers work. Understanding this difference solves 80% of the questions.</p>

<h2 id="two-places">Two places</h2>
<div class="map">
  <div class="box central"><strong>Central site</strong> <code>localhost:8000</code><small>Used only by the superadmin. Here you create companies, tables and LEAD screens. It stores the "zemperlead" database.</small></div>
  <div class="arrow">creates and manages ↓</div>
  <div class="row">
    <div class="box"><strong>Company Sol</strong> <code>sol.localhost:8000</code><small>Own database: tenant_sol<br>Its users, roles, menu and data</small></div>
    <div class="box"><strong>Company Luna</strong> <code>luna.localhost:8000</code><small>Own database: tenant_luna<br>Its users, roles, menu and data</small></div>
    <div class="box"><strong>Company …</strong> <code>other.localhost:8000</code><small>Each one isolated from the others</small></div>
  </div>
</div>
<p>A user of Sol never sees Luna's data, because they live in different databases. It is like a building with apartments: each one has its own key and its own furniture.</p>

<h2 id="what-happens-on-a-request">What happens when you open a page</h2>
<ol class="steps">
  <li><strong>Look at the address</strong>The system reads the subdomain. <code>localhost</code> is the central site; <code>sol.localhost</code> is the company Sol; an unknown address gives a 404 error.</li>
  <li><strong>Connect to the right database</strong>If it is a company, every following query uses that company's database.</li>
  <li><strong>Check who you are</strong>It loads your session. If the page requires you to be signed in and you are not, you are sent to the sign-in page.</li>
  <li><strong>Check what you can do</strong>It looks at your role's permissions. If you have no permission, you see the message "You do not have permission for this action".</li>
  <li><strong>Draw the page</strong>The server sends the data and React draws the screen, including your menu already filtered.</li>
</ol>

<h2 id="what-is-where">What is done in each place</h2>
<div class="table-wrap"><table>
<tr><th>Task</th><th>Where</th></tr>
<tr><td>Create companies</td><td>Central site</td></tr>
<tr><td>Create tables and columns</td><td>Central site (they are created in all companies)</td></tr>
<tr><td>Create LEAD screens</td><td>Central site</td></tr>
<tr><td>Users, roles and menu</td><td>Inside each company</td></tr>
<tr><td>Use the LEAD screens (list, create, edit…)</td><td>Inside each company</td></tr>
</table></div>
<div class="note"><p><strong>Why you get a 404</strong>If you open <code>/users</code> on the central site, or <code>/tenants</code> inside a company, you will see a 404. It is not a bug: those pages only exist in their own place.</p></div>

<h2 id="two-migration-folders">Two migration folders</h2>
<p>A <em>migration</em> is a file that describes a change in the database. There are two folders:</p>
<div class="table-wrap"><table>
<tr><th>Folder</th><th>Applied to</th></tr>
<tr><td><code>database/migrations</code></td><td>The central database</td></tr>
<tr><td><code>database/tenantmigrations</code></td><td>Each company, including the ones you create in the future</td></tr>
</table></div>
<p>When you create a table from the browser, the system writes its migration in <code>tenantmigrations</code>. That way new companies receive the same table.</p>`
  },
  {
    id: 'roles-permissions', group: 'concepts', title: 'Roles and permissions',
    html: `
<p class="lead">A role is a "position" (Administrator, Resident…). Each role says which actions it allows on each screen. Users receive one or more roles.</p>

<h2 id="actions">The five actions</h2>
<p>For each screen, a role can have these five permissions:</p>
<div class="table-wrap"><table>
<tr><th>Action</th><th>What it allows</th></tr>
<tr><td><code>browse</code></td><td>See the list, and have the screen appear in the menu</td></tr>
<tr><td><code>read</code></td><td>Open a record's detail</td></tr>
<tr><td><code>edit</code></td><td>Edit a record</td></tr>
<tr><td><code>add</code></td><td>Create a new record</td></tr>
<tr><td><code>delete</code></td><td>Delete a record</td></tr>
</table></div>

<h2 id="resources">What permissions are given on</h2>
<p>Permissions are given on <strong>resources</strong>. A resource is a screen or section:</p>
<ul>
  <li>Four fixed ones: <code>users</code> (Users), <code>roles</code> (Roles), <code>menu</code> (Menu) and <code>chat</code> (AI chat).</li>
  <li>One more for each LEAD screen you create. It is named like its slug: if you create the clients LEAD with slug <code>clients</code>, the resource <code>clients</code> appears.</li>
</ul>

<h2 id="starting-roles">Roles each company starts with</h2>
<div class="table-wrap"><table>
<tr><th>Role</th><th>Permissions</th></tr>
<tr><td><strong>Administrator</strong></td><td>All of them. It is protected: they cannot be removed, so nobody locks themselves out.</td></tr>
<tr><td><strong>Resident</strong></td><td>None at first. You give it the ones you want.</td></tr>
</table></div>

<h2 id="several-roles">A user with several roles</h2>
<p>A user has a main role and can have extra roles. If <strong>any</strong> of their roles allows an action, the user can do it. Permissions add up; they are never subtracted.</p>

<h2 id="where-to-set-it">Where to set it up</h2>
<p>Inside the company: <strong>Administration → Roles</strong>. You will see a table with resources in rows and the five actions in columns. Tick what each role can do and save.</p>
<div class="note"><p><strong>And the superadmin</strong>On the central site there are no roles: the superadmin can do everything.</p></div>`
  },
  {
    id: 'menu', group: 'concepts', title: 'The menu',
    html: `
<p class="lead">Each company's sidebar menu is built from an editing screen. Each user sees only what their role allows.</p>

<h2 id="where-it-comes-from">Where the menu comes from</h2>
<ul>
  <li><strong>Central site:</strong> the menu is fixed (Dashboard, Companies, Database and LEAD).</li>
  <li><strong>Inside a company:</strong> the menu comes from a list you edit. When the company is created it has Dashboard and an "Administration" group with Users, Roles and Menu.</li>
</ul>
<p>If you edit that menu, your changes are kept: the system does not put it back the way it was.</p>

<h2 id="fields">What each item has</h2>
<div class="table-wrap"><table>
<tr><th>Field</th><th>What it means</th></tr>
<tr><td>Label</td><td>The text shown in the menu</td></tr>
<tr><td>Icon</td><td>One of: home, shield, users, folder, list, cog, building, document, database</td></tr>
<tr><td>Color</td><td>A color of its own, or <code>brand</code> to use the company's main color</td></tr>
<tr><td>URL</td><td>Where it leads. If you leave it empty, the item is a <strong>group</strong> that opens other items inside it</td></tr>
<tr><td>Resource</td><td>The permission that decides who sees it (for example <code>clients</code>). Empty: any signed-in user sees it</td></tr>
<tr><td>Parent</td><td>The group it sits in</td></tr>
<tr><td>Active</td><td>Turn it off to hide it without deleting it</td></tr>
</table></div>

<h2 id="rules">When an item appears</h2>
<ul>
  <li>If it has a resource, it appears only if some role of the user has <code>browse</code> on that resource.</li>
  <li>A group with no visible children hides itself.</li>
  <li>For a LEAD screen to appear, create an item with URL <code>/b/slug</code> and the same slug as the resource.</li>
</ul>
<p>It is edited in <strong>Administration → Menu</strong>: you can create, edit, delete and reorder.</p>`
  },
  {
    id: 'what-is-a-lead', group: 'concepts', title: 'What is a LEAD screen',
    html: `
<p class="lead">A LEAD is the "recipe" that tells the system how to show a table: which columns to list, which to edit and what to call them.</p>

<h2 id="recipe">The recipe</h2>
<p>Think of the <code>clients</code> table. The database only knows it has <code>name</code>, <code>dni</code> and <code>birthdate</code> columns. The LEAD adds what is missing for a human screen:</p>
<ul>
  <li>What it is called in singular and plural ("Client", "Clients").</li>
  <li>What address it has: <code>/b/clients</code>.</li>
  <li>Which columns appear in the list, in the detail and in the form.</li>
  <li>Which ones are required.</li>
  <li>Which type of field to use for each one (text, date, dropdown…).</li>
</ul>

<h2 id="types">Field types</h2>
<div class="table-wrap"><table>
<tr><th>Type</th><th>Used for</th></tr>
<tr><td><code>text</code></td><td>Short text</td></tr>
<tr><td><code>textarea</code></td><td>Long text</td></tr>
<tr><td><code>email</code></td><td>Emails</td></tr>
<tr><td><code>number</code></td><td>Whole numbers</td></tr>
<tr><td><code>decimal</code></td><td>Numbers with decimals</td></tr>
<tr><td><code>boolean</code></td><td>Yes or no</td></tr>
<tr><td><code>date</code> / <code>datetime</code></td><td>Date / date with time</td></tr>
<tr><td><code>relation</code></td><td>A dropdown with records from another table</td></tr>
</table></div>
<p>You do not have to choose them all by hand: the system <strong>suggests</strong> a definition by reading the columns, and you only adjust it.</p>

<h2 id="relations">Relations between tables</h2>
<p>If a column is called <code>profession_id</code> and a <code>professions</code> table exists, the system relates them on its own and shows a dropdown with the profession names. You can also define relations that are not a column:</p>
<div class="table-wrap"><table>
<tr><th>Relation</th><th>Means</th><th>Can be edited</th></tr>
<tr><td><code>has_one</code></td><td>A record has one related record</td><td>Read only</td></tr>
<tr><td><code>has_many</code></td><td>A record has many related records</td><td>Read only</td></tr>
<tr><td><code>many_to_many</code></td><td>Many to many, through an intermediate table</td><td>Yes</td></tr>
</table></div>

<h2 id="limits">Which tables can be used</h2>
<ul>
  <li>It must have a numeric, automatic <code>id</code> column.</li>
  <li>It cannot be a system table (users, roles, permissions, menu, sessions…). This is a protection: it stops anyone from reading passwords or changing permissions through a LEAD screen.</li>
</ul>
<div class="note"><p><strong>Note on names</strong>In addresses and in the code, LEAD appears as <code>bread</code> (for example <code>/breads</code> and <code>/b/clients</code>). It is the same concept under its former name.</p></div>`
  },
  {
    id: 'tutorial', group: 'tutorial', title: 'Create your first module',
    html: `
<p class="lead">We will build the <strong>Clients</strong> module: a list, a detail page, a form to create and edit, and deleting. All from the browser, with no coding.</p>

<div class="note"><p><strong>Before you start</strong>Have the app running, your superadmin created and a company (see "Your first company"). With <code>APP_ENV=local</code> the table builder is active. In production you need to set <code>TABLES_MIGRATIONS_DIR</code>.</p></div>

<h2 id="step-1">Step 1. Create the table</h2>
<ol class="steps">
  <li><strong>Enter the central site</strong>As superadmin, open <strong>Database</strong> and choose to create a new table.</li>
  <li><strong>Name it</strong>Type <code>clients</code>. Use lowercase letters, numbers and underscores, starting with a letter.</li>
  <li><strong>Add the columns</strong>Do not add <code>id</code>, <code>created_at</code> or <code>updated_at</code>: they are created automatically.</li>
</ol>
<div class="table-wrap"><table>
<tr><th>Column</th><th>Type</th><th>Options</th></tr>
<tr><td><code>name</code></td><td>string</td><td>Length 255</td></tr>
<tr><td><code>dni</code></td><td>string</td><td>Unique</td></tr>
<tr><td><code>birthdate</code></td><td>date</td><td>Allows empty</td></tr>
<tr><td><code>active</code></td><td>boolean</td><td></td></tr>
</table></div>
<p>Available column types: <code>string</code>, <code>text</code>, <code>integer</code>, <code>decimal</code>, <code>boolean</code>, <code>date</code>, <code>datetime</code> and <code>reference</code>. With <code>reference</code> the column points to another table, for example <code>profession_id</code> to <code>professions</code>.</p>
<p>When you save, the table is created <strong>in all companies</strong> and its migration is written to <code>database/tenantmigrations/</code>.</p>
<div class="warn"><p><strong>Commit that migration to git</strong>Commit the new file. That way the companies you create later, and your production server, receive the same table. If the file cannot be written, the table is undone automatically so nothing is left half done.</p></div>
<p>To change the table later, open <strong>Database → columns</strong>: you can add or remove columns, and each change also writes its migration.</p>

<h2 id="step-2">Step 2. Create the LEAD screen</h2>
<ol class="steps">
  <li><strong>Open LEAD</strong>In the central site menu. You will see the list of tables. Only those with an automatic <code>id</code> that are not system tables can be used.</li>
  <li><strong>Choose clients</strong>The system suggests a definition by reading the columns. You adjust it. The LEAD is defined inside a company; to bring it to the others use copy between companies (at the end of this tutorial).</li>
  <li><strong>Review the general settings</strong></li>
</ol>
<div class="table-wrap"><table>
<tr><th>Setting</th><th>What it does</th><th>For Clients</th></tr>
<tr><td>Slug</td><td>The address: <code>/b/slug</code></td><td><code>clients</code></td></tr>
<tr><td>Singular and plural</td><td>Names shown on screen</td><td>Client / Clients</td></tr>
<tr><td>Icon and color</td><td>Look in the menu</td><td>Whatever you prefer</td></tr>
<tr><td>Title column</td><td>Which text names each record</td><td><code>name</code></td></tr>
<tr><td>Order</td><td>How the list is sorted</td><td><code>name</code>, ascending</td></tr>
<tr><td>Help</td><td>Help text for whoever uses the screen</td><td>Optional</td></tr>
</table></div>
<p>For each column, decide what to do with it:</p>
<ul>
  <li><strong>Browse:</strong> appears in the list. The system ticks up to 5 by default.</li>
  <li><strong>Read:</strong> appears in the detail.</li>
  <li><strong>Add:</strong> asked for when creating. <strong>Edit:</strong> can be changed when editing.</li>
  <li><strong>Required:</strong> it is mandatory.</li>
  <li><strong>Type:</strong> how it is shown (text, date, dropdown…).</li>
</ul>
<div class="note"><p><strong>Each company has its own LEADs</strong>The LEAD is stored inside a company. To bring it to the other companies that have that table, use <strong>Copy</strong> (see "Copy a LEAD to other companies").</p></div>

<h2 id="step-3">Step 3. Give permissions to a role</h2>
<p>Creating the screen is not enough: nobody can use it until a role has permissions. The Administrator already has them all; the other roles start with none.</p>
<ol class="steps">
  <li><strong>Enter the company</strong>For example <code>sol.localhost:8000</code>, as administrator.</li>
  <li><strong>Open Administration → Roles</strong>Edit the role you want, for example Resident. You will see the "Clients" row in the permissions table.</li>
  <li><strong>Tick the actions</strong>For example <code>browse</code> and <code>read</code> if it should only look things up. Save.</li>
</ol>

<h2 id="step-4">Step 4. Put it in the menu</h2>
<ol class="steps">
  <li><strong>Open Administration → Menu</strong>And create a new item.</li>
  <li><strong>Fill in the fields</strong>Label: <code>Clients</code>. URL: <code>/b/clients</code>. Resource: <code>clients</code>. Pick an icon and color.</li>
  <li><strong>Save and order it</strong>Drag it to the position you want.</li>
</ol>
<p>Setting the resource matters: that way the item is only visible to whoever has <code>browse</code>.</p>

<h2 id="step-5">Step 5. Test it</h2>
<p>Sign in with a user of the role you configured and check:</p>
<ul>
  <li><strong>Clients</strong> appears in the sidebar menu.</li>
  <li>You can create, edit and delete records only if your role allows it.</li>
  <li>If you remove <code>browse</code> from the role, the item disappears. If someone types <code>/b/clients</code> by hand, they see the message "You do not have permission for this action".</li>
</ul>
<div class="note"><p><strong>Done!</strong>You now know the full cycle: table → LEAD → permissions → menu. Repeat it for any new module.</p></div>`
  },
  {
    id: 'pieces', group: 'dev', title: 'The pieces and when to use each',
    html: `
<p class="lead">Several pieces take part in a module. You do not always need all of them: depending on what you want, you use more or fewer. This page helps you choose the path.</p>

<h2 id="the-pieces">The pieces</h2>
<div class="table-wrap"><table>
<tr><th>Piece</th><th>What it is, simply</th><th>Where it lives</th><th>How it is created</th></tr>
<tr><td><strong>Table</strong></td><td>Where the data is stored (rows and columns)</td><td>Each company's database</td><td>From the browser, or with a migration</td></tr>
<tr><td><strong>Migration</strong></td><td>A file that tells how to create or change a table</td><td><code>database/tenantmigrations/</code></td><td>Automatically (table builder) or with <code>make:migration</code></td></tr>
<tr><td><strong>Model</strong></td><td>The table seen from Go: a structure with one field per column</td><td><code>models/</code></td><td>By hand</td></tr>
<tr><td><strong>LEAD</strong></td><td>The recipe that turns a table into screens</td><td>Stored in the database</td><td>From the browser</td></tr>
<tr><td><strong>LEAD model</strong></td><td>Extra rules for a LEAD: filter rows, validate, change values before saving</td><td><code>custom/</code></td><td><code>make:controller</code></td></tr>
<tr><td><strong>LEAD controller</strong></td><td>Changes what a LEAD action does (list, create…)</td><td><code>custom/</code></td><td><code>make:controller</code></td></tr>
<tr><td><strong>Handler</strong></td><td>The controller of a page of your own: receives the request and answers</td><td><code>handlers/</code></td><td>By hand</td></tr>
<tr><td><strong>Route</strong></td><td>Joins a web address with a handler</td><td><code>routes/web.go</code></td><td>By hand</td></tr>
<tr><td><strong>View</strong></td><td>The screen the user sees, in React</td><td><code>resources/js/pages/</code></td><td>By hand, or <code>make:screen</code> to copy a LEAD's</td></tr>
<tr><td><strong>Permission</strong></td><td>Who can do what on a screen</td><td><code>rbac/</code> (or automatic in a LEAD)</td><td>Automatic in a LEAD; by hand on your own page</td></tr>
</table></div>

<div class="note"><p><strong>A word you will see in the code: bread</strong>On screen everything is called LEAD, but in the code the internal name is still <code>bread</code> (the <code>bread/</code> folder, <code>bread.RegisterController</code>, the <code>/breads</code> address). It is exactly the same thing as LEAD.</p></div>

<h2 id="which-path">Which path to take</h2>
<div class="table-wrap"><table>
<tr><th>What you need</th><th>Path</th><th>Code</th></tr>
<tr><td>View, create, edit and delete a table's data</td><td><strong>Just a LEAD</strong> (see the Tutorial)</td><td>None</td></tr>
<tr><td>The same, but with rules: forbid certain values, filter rows, fill in fields when saving</td><td><strong>LEAD + LEAD model</strong></td><td>A little Go</td></tr>
<tr><td>Change what an action does (for example redirect, or add data when listing)</td><td><strong>LEAD + LEAD controller</strong></td><td>A little Go</td></tr>
<tr><td>Make the screen look different (other columns, other design)</td><td><strong>LEAD + custom screens</strong> (<code>make:screen</code>)</td><td>React</td></tr>
<tr><td>One screen that brings together several tables (a summary, a panel, a report)</td><td><strong><code>make:page</code></strong> (see "Pages that combine tables")</td><td>A little Go and React</td></tr>
<tr><td>Something that is not "a table with CRUD": a wizard, a custom flow</td><td><strong>Handler + route + view + permission</strong></td><td>Go and React</td></tr>
</table></div>
<div class="note"><p><strong>Rule of thumb</strong>Always start with a LEAD. Move up to the next level only when the standard screen really is not enough. Almost everything is solved with the first two rows.</p></div>

<h2 id="how-they-connect">How they connect</h2>
<p>The path of a request, from the address to the screen, on a page of your own:</p>
<ol class="steps">
  <li><strong>Route</strong>In <code>routes/web.go</code>: "the address <code>/notes</code> is served by <code>notes.Index</code>".</li>
  <li><strong>Handler</strong>In <code>handlers/notes/</code>: checks the permission, asks the model for the data and sends it to the view.</li>
  <li><strong>Model</strong>In <code>models/</code>: reads the table's rows.</li>
  <li><strong>View</strong>In <code>resources/js/pages/Notes/Index.tsx</code>: draws the data it received.</li>
</ol>`
  },
  {
    id: 'migrations', group: 'dev', title: 'Migrations and tables',
    html: `
<p class="lead">A migration is a code file that creates or changes a table. They are stored in the project, so every environment (your computer, the server, a new company) ends up with the same tables.</p>

<h2 id="two-ways">Two ways to have a table</h2>
<ul>
  <li><strong>From the browser</strong> (central site → Database). The system creates the table and writes the migration for you. It is the fastest and is explained in the Tutorial.</li>
  <li><strong>Writing the migration yourself</strong>. Use it when the table needs something the builder does not offer, for example special indexes.</li>
</ul>

<h2 id="central-or-company">Central or company</h2>
<div class="table-wrap"><table>
<tr><th>Folder</th><th>List where it is registered</th><th>Applied with</th></tr>
<tr><td><code>database/migrations/</code></td><td><code>migrations.All</code></td><td><code>go run . migrate</code> (central database)</td></tr>
<tr><td><code>database/tenantmigrations/</code></td><td><code>tenantmigrations.All</code></td><td><code>go run . tenant:migrate</code> (all companies)</td></tr>
</table></div>
<p>Business tables (clients, notes, invoices…) always go in <code>tenantmigrations</code>: each company must have its own.</p>

<h2 id="create-a-migration">Create a migration</h2>
<ol class="steps">
  <li><strong>Generate the file</strong>
<pre><code>go run . make:migration create_notes_table</code></pre>
  The command creates the file with the date in front of the name. Check which folder it left it in and, if needed, move it to <code>database/tenantmigrations/</code>.</li>
  <li><strong>Write what it must do</strong>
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
  <code>ID()</code> creates the automatic <code>id</code> column. <code>Timestamps()</code> creates <code>created_at</code> and <code>updated_at</code>. <code>Nullable()</code> allows leaving the field empty.</li>
  <li><strong>Register it in the list</strong>
  A migration that is not in the list does not run. Add it at the end of <code>tenantmigrations.All</code>, in <code>database/tenantmigrations/tenantmigrations.go</code>:
<pre><code>{Name: "2026_12_20_120000_create_notes_table", Run: createNotesTable},</code></pre>
  The name must be unique and keep the date order.</li>
  <li><strong>Apply it</strong>
<pre><code>go run . tenant:migrate</code></pre></li>
</ol>

<h2 id="change-a-table">Change an existing table</h2>
<p>Do not edit a migration that has already run. Create a new one that makes the change. For example, to add a birth date to <code>clients</code>:</p>
<pre><code>func addBirthdateToClientsTable(ctx context.Context) error {
	return schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.Date("birthdate").Nullable()
	})
}</code></pre>
<p>And register it the same way as the previous one.</p>

<h2 id="relate-tables">Relate to another table</h2>
<p>So that one row points to another (a note that belongs to a user):</p>
<pre><code>table.ForeignID("user_id").References("users").CascadeOnDelete()</code></pre>
<p><code>CascadeOnDelete()</code> deletes the notes if the user is deleted. If you use the name <code>profession_id</code> to point to <code>professions</code>, the LEAD detects the relation by itself.</p>

<div class="warn"><p><strong>Golden rule</strong>A migration is written once and is not edited after it has run on any server. If you made a mistake, create another one that fixes it.</p></div>`
  },
  {
    id: 'models', group: 'dev', title: 'Models',
    html: `
<p class="lead">In this project the word "model" is used for two similar things. Here we separate them so they do not get mixed up.</p>

<h2 id="go-model">1. The Go model: the table as code</h2>
<p>It is a structure with one field for each column. It is used to read and save rows from your code. It is written in <code>models/</code>:</p>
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
  <li>The structure's name (<code>Note</code>) matches the table in plural (<code>notes</code>), just as <code>Role</code> uses <code>roles</code> and <code>MenuItem</code> uses <code>menu_items</code>.</li>
  <li>The <code>json</code> tags are the name the data travels with to the screen.</li>
  <li>A column that allows empty values is declared as a pointer (<code>*string</code>, <code>*int64</code>). That is why <code>Body</code> is <code>*string</code>.</li>
</ul>

<h2 id="use-the-model">Use the model</h2>
<p>Inside a handler, <code>r</code> is the current request. Passing it to the functions makes the query use the right company's database.</p>
<div class="table-wrap"><table>
<tr><th>I want to…</th><th>Code</th></tr>
<tr><td>List everything, ordered</td><td><code>model.Query[models.Note]().OrderBy("id").Get(r)</code></td></tr>
<tr><td>Filter by a column</td><td><code>model.Query[models.Note]().WhereEq("title", "Hello").Get(r)</code></td></tr>
<tr><td>Get the first match</td><td><code>model.Query[models.Role]().WhereEq("slug", "admin").First(r)</code></td></tr>
<tr><td>Know whether it exists</td><td><code>model.Query[models.Role]().WhereEq("slug", "admin").Exists(r)</code></td></tr>
<tr><td>Count</td><td><code>model.Query[models.MenuItem]().Count(r)</code></td></tr>
<tr><td>Create a row</td><td><code>note := models.Note{Title: "Hello"}</code> and then <code>model.Create(r, &amp;note)</code></td></tr>
<tr><td>Find by the number in the address</td><td><code>model.FromRoute[models.Note](r, "note")</code> (for routes like <code>/notes/{note}/edit</code>)</td></tr>
<tr><td>Delete with a filter</td><td><code>model.Query[models.Note]().WhereEq("id", id).Delete(r)</code></td></tr>
</table></div>
<p>When several changes must go together (all or nothing), wrap them in <code>db.Transaction</code>. That is how the roles handler creates a role with all its permissions.</p>

<h2 id="lead-model">2. The LEAD model: rules for a screen</h2>
<p>This is something else: a set of "hooks" attached to a LEAD to change how its rows are read and saved. It is created with:</p>
<pre><code>go run . make:controller notes</code></pre>
<p>and it ends up in <code>custom/notes.go</code>. All hooks are optional; any you leave out does nothing.</p>
<div class="table-wrap"><table>
<tr><th>Hook</th><th>When it runs</th><th>What it is for</th></tr>
<tr><td><code>Scope</code></td><td>On every read, change or delete</td><td>Limit which rows the LEAD reaches</td></tr>
<tr><td><code>Rules</code></td><td>When a form is received, before saving</td><td>Validate and return errors</td></tr>
<tr><td><code>Saving</code></td><td>Right before saving</td><td>Change the values about to be saved. If it returns an error, nothing is saved</td></tr>
<tr><td><code>Saved</code></td><td>After saving, in the same transaction</td><td>Do something more (for example log a notice). If it returns an error, the save is undone</td></tr>
</table></div>

<h3 id="lead-model-example">Example</h3>
<pre><code>bread.RegisterModel(bread.Model{
	Name:  "Note",
	Table: "notes",

	// Only notes that are not archived are visible.
	Scope: func(q *db.Query) *db.Query {
		return q.WhereEq("archived", false)
	},

	// A forbidden title is not allowed.
	Rules: func(ctx context.Context, id int64, values db.Values) validation.Errors {
		var invalid validation.Errors
		if strings.EqualFold(values["title"].(string), "forbidden") {
			invalid.Add("title", "That title cannot be used.")
		}
		return invalid
	},

	// The title is always saved in uppercase.
	Saving: func(ctx context.Context, id int64, values db.Values) error {
		values["title"] = strings.ToUpper(values["title"].(string))
		return nil
	},
})</code></pre>
<p>In <code>Rules</code>, the number <code>id</code> is 0 when a new row is being created. In <code>Saved</code>, the value <code>adding</code> is true if it was a creation.</p>
<div class="note"><p><strong>To turn it on</strong>Rebuild the app, open the LEAD on the central site and choose the <code>Note</code> model from its list. A model can only be chosen on a LEAD of its own table.</p></div>`
  },
  {
    id: 'controllers', group: 'dev', title: 'Controllers and routes',
    html: `
<p class="lead">A controller receives what the user asks for and decides what to answer. There are two kinds here: LEAD controllers (to adjust an already created screen) and handlers (for pages of your own).</p>

<h2 id="lead-controller">A LEAD controller</h2>
<p>A LEAD already comes with seven actions ready. With a controller you change only the ones you want. It is created with <code>go run . make:controller notes</code> and written in <code>custom/notes.go</code>:</p>
<pre><code>bread.RegisterController(bread.Controller{
	Name: "NotesController",

	Index: func(r *web.Request, spec bread.Spec, generic bread.Handler) *web.Response {
		// Here you can do something before or after the normal list.
		return generic(r)
	},

	Destroy: func(r *web.Request, spec bread.Spec, generic bread.Handler) *web.Response {
		// Prevent deleting: go back to the list without deleting.
		return web.Redirect("/b/" + spec.Bread.Slug)
	},
})</code></pre>
<div class="table-wrap"><table>
<tr><th>Action</th><th>When it is called</th></tr>
<tr><td><code>Index</code></td><td>The list of records</td></tr>
<tr><td><code>Show</code></td><td>The detail of one</td></tr>
<tr><td><code>Create</code></td><td>Show the empty form</td></tr>
<tr><td><code>Store</code></td><td>Save a new one</td></tr>
<tr><td><code>Edit</code></td><td>Show the form to edit</td></tr>
<tr><td><code>Update</code></td><td>Save the changes</td></tr>
<tr><td><code>Destroy</code></td><td>Delete</td></tr>
</table></div>
<ul>
  <li><code>generic(r)</code> runs what the screen would do by default. Call it when you only want to add something.</li>
  <li><code>spec</code> carries the LEAD's definition: its slug, its fields, etc.</li>
  <li>An action you do not declare stays the generic one.</li>
</ul>
<div class="warn"><p><strong>Security included</strong>Each action runs <em>after</em> the role's permission has been checked. If the user cannot, your code does not even run.</p></div>

<h2 id="handler">Handler: a page of your own</h2>
<p>When what you need is not a table CRUD, you write a handler. It is one function per action, in its own folder inside <code>handlers/</code>. They always follow the same names: <code>Index</code>, <code>Create</code>, <code>Store</code>, <code>Edit</code>, <code>Update</code> and <code>Destroy</code>.</p>
<p>Each function does the same thing, in this order:</p>
<ol class="steps">
  <li><strong>Check the permission</strong>
<pre><code>if err := auth.Authorize(r, policies.Can("notes", rbac.Browse)); err != nil {
	return web.Fail(err)
}</code></pre></li>
  <li><strong>Validate what arrived</strong> (in actions that receive a form)
<pre><code>form, err := r.Validate[StoreNote]()
if err != nil {
	return web.Fail(err)
}</code></pre></li>
  <li><strong>Work with the data</strong>Read or save using the model.</li>
  <li><strong>Respond</strong>With a screen (<code>inertia.Render</code>) or by redirecting (<code>web.RedirectRoute</code>).</li>
</ol>

<h3 id="validate">How a form is validated</h3>
<p>You declare a structure with the expected fields and a <code>Rules</code> function with the rules:</p>
<pre><code>type StoreNote struct {
	Title string \`json:"title"\`
	Body  string \`json:"body"\`
}

func (f *StoreNote) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&amp;f.Title, rule.Required, rule.Max(120)),
	)
}</code></pre>
<p>Rules the project uses: <code>rule.Required</code>, <code>rule.Max(n)</code>, <code>rule.Min(n)</code> and <code>rule.Email</code>. If something fails, the user sees the error next to the field.</p>

<h3 id="responses">What a handler can answer</h3>
<div class="table-wrap"><table>
<tr><th>Response</th><th>What it does</th></tr>
<tr><td><code>inertia.Render("Notes/Index", props)</code></td><td>Shows the React screen <code>Notes/Index</code> with that data</td></tr>
<tr><td><code>web.RedirectRoute("notes.index")</code></td><td>Takes the user to another route by its name</td></tr>
<tr><td><code>web.Redirect("/dashboard")</code></td><td>Takes the user to a written address</td></tr>
<tr><td><code>inertia.Flash(r, "toast", "Note created.")</code></td><td>Leaves a message that shows once, after redirecting</td></tr>
<tr><td><code>web.Fail(err)</code></td><td>Answers with the error (no permission, not found, validation…)</td></tr>
<tr><td><code>web.Abort(404)</code></td><td>Answers with an error code</td></tr>
</table></div>

<h2 id="routes">Routes</h2>
<p>A route joins an address with a handler. They are written in <code>routes/web.go</code>, inside the right group:</p>
<pre><code>route.Middleware(auth.Authenticate{}, tenants.RequireTenant{}).Group(func(route *routing.Router) {
	route.Get("/notes", notes.Index).Name("notes.index")
	route.Get("/notes/create", notes.Create).Name("notes.create")
	route.Post("/notes", notes.Store).Name("notes.store")
	route.Get("/notes/{note}/edit", notes.Edit).Name("notes.edit")
	route.Put("/notes/{note}", notes.Update).Name("notes.update")
	route.Delete("/notes/{note}", notes.Destroy).Name("notes.destroy")
})</code></pre>
<ul>
  <li><strong>Verb:</strong> <code>Get</code> to show, <code>Post</code> to create, <code>Put</code> to change, <code>Delete</code> to delete.</li>
  <li><strong>{note}:</strong> a variable piece of the address. With <code>model.FromRoute[models.Note](r, "note")</code> you fetch that row.</li>
  <li><strong>Name:</strong> the route's name, to redirect without writing the address.</li>
  <li><strong>Group:</strong> pick the right one. For a company page use the group with <code>RequireTenant</code>; for a central site page, the one with <code>RequireCentral</code>.</li>
</ul>
<p>Check that it was registered with <code>go run . route:list</code>.</p>`
  },
  {
    id: 'views', group: 'dev', title: 'Views (screens)',
    html: `
<p class="lead">A view is a screen written in React. The server does not send HTML: it sends data, and the view draws it. That union is called Inertia.</p>

<h2 id="how-it-connects">How it connects to the server</h2>
<p>The name you put in the handler is the file path inside <code>resources/js/pages/</code>:</p>
<div class="table-wrap"><table>
<tr><th>In the handler</th><th>File that is shown</th></tr>
<tr><td><code>inertia.Render("Notes/Index", …)</code></td><td><code>resources/js/pages/Notes/Index.tsx</code></td></tr>
<tr><td><code>inertia.Render("Roles/Edit", …)</code></td><td><code>resources/js/pages/Roles/Edit.tsx</code></td></tr>
</table></div>
<p>The data in the second parameter reaches the view as <em>props</em>: <code>inertia.Props{"notes": notes}</code> is received as <code>notes</code>.</p>

<h2 id="skeleton">The skeleton of a view</h2>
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
            &lt;Head title="Notes" /&gt;
            &lt;Window title="Notes"&gt;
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
  <li><strong>Head</strong> sets the browser tab's title.</li>
  <li><strong>Window</strong> is the frame all the app's screens use: title, actions bar and content.</li>
  <li><strong>Props</strong> describes what data the view receives. It must match what the handler sends.</li>
</ul>
<div class="note"><p><strong>You do not add the menu or the bar</strong>The general layout (sidebar menu, title bar) is added by <code>AppLayout</code> to all screens. The sign-in screens use <code>GuestLayout</code>. Your view only draws its content.</p></div>

<h2 id="show-by-permissions">Show buttons according to permissions</h2>
<p>The server already shares the user's permissions with every screen. With <code>useCan</code> you ask whether they can do something:</p>
<pre><code>import { Link } from '@inertiajs/react';
import { useCan } from '../../components/Can';

const can = useCan();

{can('notes', 'add') &amp;&amp; (
    &lt;Link href="/notes/create" className="btn btn-primary"&gt;New note&lt;/Link&gt;
)}</code></pre>
<p>Hiding a button is only for convenience. Real security is in the handler, which checks the permission again.</p>

<h2 id="navigate">Navigate and submit</h2>
<div class="table-wrap"><table>
<tr><th>I want…</th><th>Use</th></tr>
<tr><td>A link to another screen</td><td><code>&lt;Link href="/notes"&gt;</code></td></tr>
<tr><td>Delete and reload</td><td><code>router.delete('/notes/' + note.id)</code></td></tr>
<tr><td>A form with errors and submit state</td><td><code>useForm</code> from Inertia</td></tr>
</table></div>
<pre><code>import { useForm } from '@inertiajs/react';

const { data, setData, post, processing, errors } = useForm({ title: '', body: '' });

function submit(e: React.FormEvent) {
    e.preventDefault();
    post('/notes');
}</code></pre>
<p>If the handler returns validation errors, they arrive by themselves in <code>errors</code>, for example <code>errors.title</code>.</p>

<h2 id="lead-views">A LEAD's views</h2>
<p>A LEAD uses three standard screens that always receive data shaped like this:</p>
<div class="table-wrap"><table>
<tr><th>Screen</th><th>Main props</th></tr>
<tr><td><code>Index</code></td><td><code>bread</code> (the definition), <code>fields</code> (columns), <code>listing</code> (rows and pagination), <code>search</code>, <code>panel</code></td></tr>
<tr><td><code>Show</code></td><td><code>bread</code>, <code>fields</code>, <code>record</code> (the row), <code>title</code></td></tr>
<tr><td><code>Form</code></td><td>The same ones, plus what the form needs (used both to create and to edit)</td></tr>
</table></div>
<p>Do not write them from scratch. Copy them and modify them:</p>
<pre><code>go run . make:screen notes</code></pre>
<p>They end up in <code>resources/js/pages/Custom/notes/</code> and the app uses them automatically only for that table. The originals are in <code>resources/js/records/stock/</code> if you want to see them as an example.</p>

<h2 id="build">See your changes</h2>
<p>With <code>npm run dev</code> running, the screen updates by itself when you save the file. Before going to production, run:</p>
<pre><code>npm run types:check
npm run build</code></pre>
<p>The first checks that the types match; the second prepares the final version.</p>`
  },
  {
    id: 'code-module', group: 'dev', title: 'Example: a module with code',
    html: `
<p class="lead">We will build the <strong>Notes</strong> module by writing every piece: table, model, handler, route, view, permission and menu. It is the same cycle you would use for any page of your own.</p>
<div class="note"><p><strong>If you only need to view and edit data</strong>none of this is needed: a LEAD solves it with no code. Use this path for pages that are not a table CRUD, or to understand how everything fits together.</p></div>

<h2 id="n1">1. The table</h2>
<p>Create the migration and register it, as explained in "Migrations and tables":</p>
<pre><code>func createNotesTable(ctx context.Context) error {
	return schema.Create(ctx, "notes", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(120)
		table.Text("body").Nullable()
		table.Timestamps()
	})
}</code></pre>
<pre><code>go run . tenant:migrate</code></pre>

<h2 id="n2">2. The model</h2>
<p>In <code>models/note.go</code>:</p>
<pre><code>package models

import "time"

type Note struct {
	ID        int64     \`json:"id"\`
	Title     string    \`json:"title"\`
	Body      *string   \`json:"body"\`
	CreatedAt time.Time \`json:"created_at"\`
	UpdatedAt time.Time \`json:"updated_at"\`
}</code></pre>

<h2 id="n3">3. The permission</h2>
<p>A page of your own is not a LEAD, so its permission does not appear by itself. Add it to the resources list in <code>rbac/rbac.go</code>:</p>
<pre><code>var Resources = []Resource{
	{Key: "users", Label: "Usuarios"},
	{Key: "roles", Label: "Roles"},
	{Key: "menu", Label: "Menú"},
	{Key: "chat", Label: "Chat con IA"},
	{Key: "notes", Label: "Notes"},
}</code></pre>
<p>Companies that already exist do not have the Notes permission row yet. They get it with a company migration, just as was done for the chat:</p>
<pre><code>func grantNotesPermissions(ctx context.Context) error {
	return rbac.SeedDefaultRoles(ctx)
}</code></pre>
<p>Register it in <code>tenantmigrations.All</code> and run <code>go run . tenant:migrate</code>. The Administrator role receives all permissions; the others start with none.</p>

<h2 id="n4">4. The handler</h2>
<p>In <code>handlers/notes/notes.go</code>:</p>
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

	inertia.Flash(r, "toast", "Note «"+note.Title+"» created.")

	return web.RedirectRoute("notes.index")
}</code></pre>

<h2 id="n5">5. The route</h2>
<p>In <code>routes/web.go</code>, add the import <code>"zemperlead/handlers/notes"</code> and the routes inside the company group (the one that uses <code>RequireTenant</code>):</p>
<pre><code>route.Get("/notes", notes.Index).Name("notes.index")
route.Post("/notes", notes.Store).Name("notes.store")</code></pre>

<h2 id="n6">6. The view</h2>
<p>In <code>resources/js/pages/Notes/Index.tsx</code>:</p>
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
            &lt;Head title="Notes" /&gt;
            &lt;Window title="Notes"&gt;
                {can('notes', 'add') &amp;&amp; (
                    &lt;form onSubmit={submit} className="mb-6 grid max-w-xl gap-3"&gt;
                        &lt;input
                            value={data.title}
                            onChange={(e) =&gt; setData('title', e.target.value)}
                            placeholder="Title"
                        /&gt;
                        {errors.title &amp;&amp; &lt;p className="text-sm text-red-600"&gt;{errors.title}&lt;/p&gt;}
                        &lt;textarea
                            value={data.body}
                            onChange={(e) =&gt; setData('body', e.target.value)}
                            placeholder="Content"
                        /&gt;
                        &lt;button className="btn btn-primary" disabled={processing}&gt;Save note&lt;/button&gt;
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

<h2 id="n7">7. The menu</h2>
<p>Enter the company and open <strong>Administration → Menu</strong>. Create an item with label <code>Notes</code>, URL <code>/notes</code> and resource <code>notes</code>. Then, in <strong>Roles</strong>, tick <code>browse</code> and <code>add</code> for the role that should use it.</p>

<h2 id="n8">8. Test it</h2>
<ol class="steps">
  <li><strong>Build and start</strong>Stop the app and run <code>npm run dev</code>.</li>
  <li><strong>Check the route</strong><code>go run . route:list</code> must show <code>/notes</code>.</li>
  <li><strong>Sign in with the role</strong>"Notes" appears in the menu, you can save a note and see it in the list.</li>
  <li><strong>Try without permission</strong>With a role without <code>browse</code> the item does not appear, and opening <code>/notes</code> by hand shows "You do not have permission for this action".</li>
</ol>
<div class="warn"><p><strong>If something does not work</strong>Check in this order: that the migration is in the <code>All</code> list, that the resource is in <code>rbac.Resources</code>, that the route is inside the company group, and that the name in <code>inertia.Render</code> matches the file in <code>pages/</code>.</p></div>`
  },
  {
    id: 'custom-screens', group: 'advanced', title: 'Custom screens',
    html: `
<p class="lead">LEAD screens work for almost everything. If you need a table to look different, you can copy the standard screens and edit them.</p>
<h2 id="command">The command</h2>
<pre><code>go run . make:screen clients</code></pre>
<p>It creates three React files in <code>resources/js/pages/Custom/clients/</code>:</p>
<div class="table-wrap"><table>
<tr><th>File</th><th>Screen</th></tr>
<tr><td><code>Index.tsx</code></td><td>The list</td></tr>
<tr><td><code>Show.tsx</code></td><td>The detail</td></tr>
<tr><td><code>Form.tsx</code></td><td>The create and edit form</td></tr>
</table></div>
<p>From then on the app uses your copies for that table and the standard ones for the rest.</p>
<h2 id="only-some">Copy only some</h2>
<pre><code>go run . make:screen clients --only=Index,Form</code></pre>
<div class="note"><p><strong>It overwrites nothing</strong>If those files already exist, the command stops and tells you. Delete them first if you want to start over.</p></div>
<div class="warn"><p><strong>Create the LEAD first</strong>The command refuses to run unless some company already has a LEAD with that address. That way a typo cannot leave screens that nobody ever sees. Create the LEAD in the central site first, then run the command.</p></div>
<div class="note"><p><strong>All companies share these screens</strong>The files are part of the project, so every company that has a LEAD with that address uses the same screens. The data is still each company's own. For a screen that is not tied to one table, see "Pages that combine tables".</p></div>`
  },
  {
    id: 'custom-logic', group: 'advanced', title: 'Custom logic (controllers)',
    html: `
<p class="lead">If you need to change what happens when listing, creating or editing (validations, filters, extra actions), you can give a LEAD its own model and controller in Go.</p>
<h2 id="create">Create the skeleton</h2>
<pre><code>go run . make:controller clients</code></pre>
<p>It writes the file <code>custom/clients.go</code> with a model and a controller already registered. Optionally, <code>--table=name</code> gives the table if it does not match the slug.</p>
<h2 id="activate">Turn it on</h2>
<ol class="steps">
  <li><strong>Rebuild</strong>Stop the app and start it again.</li>
  <li><strong>Edit the LEAD</strong>On the central site, open the clients LEAD.</li>
  <li><strong>Choose model and controller</strong>You will see <code>Clients</code> and <code>ClientsController</code> in the lists.</li>
</ol>
<h2 id="how-it-acts">How it acts</h2>
<p>Each controller action (<code>Index</code>, <code>Show</code>, <code>Create</code>, <code>Edit</code>…) can replace the generic one. If you do not define one, the generic one is used.</p>
<div class="warn"><p><strong>Security is not skipped</strong>Your controller always runs <em>after</em> the role's permission has been checked. You do not need to repeat that check.</p></div>`
  },
  {
    id: 'standalone-page', group: 'advanced', title: 'Pages that combine tables',
    html: `
<p class="lead">A LEAD shows one table. When you need one screen that brings together several tables (a summary, a panel, a report), you create a page of your own. The <code>make:page</code> command writes the starting point.</p>

<h2 id="command">The command</h2>
<pre><code>go run . make:page summary --tables=unidades,residentes</code></pre>
<p>It reads the real columns of those tables and creates two files:</p>
<div class="table-wrap"><table>
<tr><th>File</th><th>What it has</th></tr>
<tr><td><code>handlers/summary/summary.go</code></td><td>An <code>Index</code> handler that checks the permission and reads the first 100 rows of each table. One structure per table, with one field per column</td></tr>
<tr><td><code>resources/js/pages/Summary/Index.tsx</code></td><td>A React page that shows each table in its own section</td></tr>
</table></div>
<p>Unlike <code>make:screen</code>, it does <strong>not</strong> need a LEAD: the page is not tied to any one table.</p>

<h2 id="three-steps">The three steps left to do by hand</h2>
<p>The command prints them when it finishes. It does not touch your existing files, so you stay in control:</p>
<ol class="steps">
  <li><strong>Add the route</strong>In <code>routes/web.go</code>, import the handler and add, inside the group that uses <code>RequireTenant</code>:
<pre><code>route.Get("/summary", summary.Index).Name("summary.index")</code></pre></li>
  <li><strong>Add the permission</strong>In <code>rbac/rbac.go</code>, add <code>{Key: "summary", Label: "Summary"}</code> to <code>Resources</code>. Then add a company migration that calls <code>rbac.SeedDefaultRoles(ctx)</code>, so the companies that already exist get the permission row (see "Example: a module with code").</li>
  <li><strong>Add it to the menu</strong>In the company, create a menu item with URL <code>/summary</code> and resource <code>summary</code>.</li>
</ol>

<h2 id="combine">Combining the tables</h2>
<p>The generated page shows each table separately. That is the starting point: from there you edit the handler to join them with the query builder (<code>Join</code>, <code>LeftJoin</code>), and change the page to show the result the way you want.</p>

<h2 id="rules">Rules and limits</h2>
<ul>
  <li>The name is letters and numbers only, starting with a letter, and cannot be a reserved Go word (<code>type</code>, <code>map</code>…).</li>
  <li>The tables must exist in at least one active company. The columns are read from the first company that has all of them.</li>
  <li>System tables (users, roles, permissions, menu…) are refused, so a page cannot expose passwords.</li>
  <li>It never overwrites: if the handler or the page already exist, the command stops.</li>
  <li>Like every screen, the page is shared by all companies. The data shown is each company's own, because each one has its own database.</li>
</ul>`
  },
  {
    id: 'copy-lead', group: 'advanced', title: 'Copy a LEAD to other companies',
    html: `
<p class="lead">A LEAD is defined inside a company. Once you have it the way you want, you can bring it to all the others at once.</p>
<h2 id="how">How it works</h2>
<ol class="steps">
  <li><strong>Prepare the LEAD</strong>Adjust it in one company until it is the way you want.</li>
  <li><strong>Press Copy</strong>In the LEAD list (<code>/breads</code>).</li>
  <li><strong>The system goes through the other companies</strong>In the ones that have that table, it creates the LEAD if it does not exist, or replaces its settings if it already does.</li>
</ol>
<div class="note"><p><strong>Why do you see "bread" in the address?</strong>LEAD and <code>bread</code> are the same thing. On screen it is called LEAD, but the internal name in the code and in the addresses is still <code>bread</code>: that is why the LEAD list is at <code>/breads</code>.</p></div>
<div class="note"><p><strong>If a company fails</strong>That company stays as it was and the final message tells you which one and why. The others are updated anyway.</p></div>`
  },
  {
    id: 'commands', group: 'reference', title: 'Commands',
    html: `
<p class="lead">They are run from the project folder, with <code>go run . command</code>.</p>
<div class="table-wrap"><table>
<tr><th>Command</th><th>What it does</th></tr>
<tr><td><code>migrate</code></td><td>Creates or updates the central database tables</td></tr>
<tr><td><code>db:seed</code></td><td>Creates the superadmin with the .env data</td></tr>
<tr><td><code>tenant:create sol --name="Sol" --admin-email=… --admin-password=…</code></td><td>Creates a company with its database and first user</td></tr>
<tr><td><code>tenant:migrate</code></td><td>Applies pending migrations to all companies</td></tr>
<tr><td><code>make:migration name</code></td><td>Creates a migration file</td></tr>
<tr><td><code>make:screen slug</code></td><td>Copies a LEAD's standard screens so you can edit them. A LEAD with that address must already exist</td></tr>
<tr><td><code>make:page name --tables=a,b</code></td><td>Creates a page of your own that brings together several tables</td></tr>
<tr><td><code>make:controller slug</code></td><td>Creates a model and controller for a LEAD</td></tr>
<tr><td><code>route:list</code></td><td>Lists all the app's routes</td></tr>
<tr><td><code>list</code></td><td>Shows all the available commands</td></tr>
</table></div>
<h2 id="npm-go">Other useful commands</h2>
<div class="table-wrap"><table>
<tr><th>Command</th><th>What it does</th></tr>
<tr><td><code>npm run dev</code></td><td>Starts the app for development</td></tr>
<tr><td><code>npm run build</code></td><td>Builds the screens for production</td></tr>
<tr><td><code>npm run types:check</code></td><td>Checks the TypeScript types</td></tr>
<tr><td><code>go test ./...</code></td><td>Runs all the tests</td></tr>
<tr><td><code>go vet ./...</code></td><td>Looks for errors in the Go code</td></tr>
<tr><td><code>gofmt -w .</code></td><td>Formats the Go code</td></tr>
</table></div>
<p>To run only one group of tests: <code>go test ./tests/feature -run Menu</code>.</p>`
  },
  {
    id: 'structure', group: 'reference', title: 'Project structure',
    html: `
<p class="lead">What is in each folder, so you know where to look.</p>
<div class="table-wrap"><table>
<tr><th>Folder</th><th>What it contains</th></tr>
<tr><td><code>bootstrap/app.go</code></td><td>The place where everything is connected: routes, middleware, database and the data sent to every page</td></tr>
<tr><td><code>routes/</code></td><td>The app's addresses (<code>web.go</code>, <code>api.go</code>)</td></tr>
<tr><td><code>handlers/</code></td><td>One folder per resource (users, roles, menuitems, records, breads, tables, tenants, chat…) with what happens at each address</td></tr>
<tr><td><code>models/</code></td><td>The tables as code: User, Role, Permission, MenuItem, Bread, Tenant</td></tr>
<tr><td><code>tenants/</code></td><td>Detects the company from the subdomain and protects routes of the central site or of a company</td></tr>
<tr><td><code>tenancy/</code></td><td>Creates, migrates, opens and deletes each company's database</td></tr>
<tr><td><code>rbac/</code></td><td>Roles and the permissions table</td></tr>
<tr><td><code>policies/</code></td><td>The rule "can this user do this?"</td></tr>
<tr><td><code>menu/</code></td><td>Builds the menu according to permissions</td></tr>
<tr><td><code>bread/</code></td><td>The LEAD engine</td></tr>
<tr><td><code>tables/</code></td><td>The table and column builder, which writes the migrations</td></tr>
<tr><td><code>custom/</code></td><td>Each LEAD's own models and controllers</td></tr>
<tr><td><code>theme/</code></td><td>Colors per company</td></tr>
<tr><td><code>ai/</code></td><td>AI assistant</td></tr>
<tr><td><code>commands/</code></td><td>The console commands</td></tr>
<tr><td><code>database/migrations/</code></td><td>Changes to the central database</td></tr>
<tr><td><code>database/tenantmigrations/</code></td><td>Changes applied to each company</td></tr>
<tr><td><code>database/seeders/</code></td><td>Initial data (the superadmin)</td></tr>
<tr><td><code>resources/js/pages/</code></td><td>The screens in React</td></tr>
<tr><td><code>tests/feature/</code></td><td>Automated tests</td></tr>
</table></div>`
  },
  {
    id: 'troubleshooting', group: 'reference', title: 'Common problems',
    html: `
<p class="lead">If something does not work, look for your symptom here.</p>
<div class="table-wrap"><table>
<tr><th>What you see</th><th>Why it happens and how to fix it</th></tr>
<tr><td><code>SUPERADMIN_PASSWORD es obligatorio en .env…</code></td><td>The password is missing from the .env file, or has fewer than 8 characters. Set it and run <code>go run . db:seed</code> again.</td></tr>
<tr><td>404 at <code>sol.localhost:8000</code></td><td>The company does not exist or is inactive. Check the Companies list on the central site, and that <code>TENANCY_DOMAIN</code> is <code>localhost</code>.</td></tr>
<tr><td>404 at <code>/users</code>, <code>/roles</code>, <code>/menu</code> or <code>/b/…</code> on the central site</td><td>Those pages are for companies only. Enter through a company's subdomain.</td></tr>
<tr><td>404 at <code>/tenants</code>, <code>/breads</code> or <code>/database</code> inside a company</td><td>Those pages are for the central site only.</td></tr>
<tr><td>I cannot create tables from the browser</td><td>It only works with <code>APP_ENV=local</code>. In production set <code>TABLES_MIGRATIONS_DIR</code>.</td></tr>
<tr><td>My new module does not appear in the menu</td><td>The item is missing in Menu, or the user's role does not have <code>browse</code> on that resource.</td></tr>
<tr><td>"You do not have permission for this action"</td><td>The role does not have that action on the resource. Adjust the permissions table in Roles.</td></tr>
<tr><td>A table cannot be used as a LEAD</td><td>It needs a numeric, automatic <code>id</code> column and must not be a system table.</td></tr>
<tr><td>A new company does not have my table</td><td>The migration is missing from <code>database/tenantmigrations</code>. Commit the one the builder wrote and run <code>go run . tenant:migrate</code>.</td></tr>
</table></div>`
  }
  ]
};

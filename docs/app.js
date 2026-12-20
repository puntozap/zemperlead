/* Motor de la documentación. El contenido vive en lang/<código>.js (window.DOCS_LANGS). */
const LANGS = window.DOCS_LANGS || {};
const DEFAULT_LANG = 'en';
/* Orden de los grupos del menú. Los nombres visibles salen de cada idioma (groups). */
const GROUP_ORDER = ['start', 'concepts', 'tutorial', 'dev', 'advanced', 'reference'];

const $ = id => document.getElementById(id);
const side = $('side'), page = $('page'), toc = $('toc'), q = $('q'), results = $('results'), langSel = $('lang');
const textCache = {};

function pickLang() {
  let saved = null;
  try { saved = localStorage.getItem('docs.lang'); } catch (e) { /* sin almacenamiento */ }
  if (saved && LANGS[saved]) return saved;
  return LANGS[DEFAULT_LANG] ? DEFAULT_LANG : Object.keys(LANGS)[0];
}
let lang = pickLang();

/* Texto de la interfaz: el idioma actual, o el idioma por defecto si falta la clave. */
function t(key) {
  const own = LANGS[lang] && LANGS[lang].ui && LANGS[lang].ui[key];
  if (own !== undefined) return own;
  const base = LANGS[DEFAULT_LANG] && LANGS[DEFAULT_LANG].ui && LANGS[DEFAULT_LANG].ui[key];
  return base !== undefined ? base : key;
}
function groupName(key) {
  const own = LANGS[lang].groups && LANGS[lang].groups[key];
  if (own) return own;
  const base = LANGS[DEFAULT_LANG] && LANGS[DEFAULT_LANG].groups && LANGS[DEFAULT_LANG].groups[key];
  return base || key;
}

/* Las páginas de un idioma. El orden lo marca el idioma por defecto; lo que falte se muestra
   en ese idioma, con un aviso, para que un idioma a medio traducir siga siendo usable. */
function pagesFor(l) {
  const base = (LANGS[DEFAULT_LANG] || LANGS[l]).pages;
  const own = new Map((LANGS[l].pages || []).map(p => [p.id, p]));
  return base.map(b => own.has(b.id) ? { ...own.get(b.id), group: b.group, missing: false } : { ...b, missing: l !== DEFAULT_LANG });
}
function pages() { return pagesFor(lang); }

function plain(html) { const d = document.createElement('div'); d.innerHTML = html; return d.textContent.replace(/\s+/g, ' ').trim(); }
function searchText(p) {
  const k = lang + ':' + p.id;
  if (!(k in textCache)) textCache[k] = plain(p.html);
  return textCache[k];
}

function buildSide(current) {
  const list = pages();
  side.innerHTML = GROUP_ORDER.map(g => {
    const items = list.filter(p => p.group === g);
    if (!items.length) return '';
    return '<h4>' + groupName(g) + '</h4>' + items.map(p =>
      '<a href="#' + p.id + '"' + (p.id === current ? ' class="on" aria-current="page"' : '') + '>' + p.title + '</a>').join('');
  }).join('');
}

function applyUi() {
  document.documentElement.lang = lang;
  q.placeholder = t('searchPlaceholder');
  q.setAttribute('aria-label', t('search'));
  $('menu-btn').textContent = t('menu');
  $('menu-btn').setAttribute('aria-label', t('openMenu'));
  $('theme').textContent = t('theme');
  $('theme').setAttribute('aria-label', t('themeLabel'));
  $('brand-sub').textContent = t('docs');
  langSel.setAttribute('aria-label', t('language'));
  side.setAttribute('aria-label', t('sideLabel'));
  langSel.value = lang;
}

/* Direcciones de la primera versión (en español) que siguen funcionando. */
const LEGACY = {
  'introduccion': 'introduction', 'requisitos': 'requirements', 'instalacion': 'installation', 'primera-empresa': 'first-company',
  'como-funciona': 'how-it-works', 'roles-permisos': 'roles-permissions', 'que-es-un-lead': 'what-is-a-lead', 'piezas': 'pieces',
  'migraciones': 'migrations', 'modelos': 'models', 'controladores': 'controllers', 'vistas': 'views', 'modulo-con-codigo': 'code-module',
  'pantallas-propias': 'custom-screens', 'controladores-propios': 'custom-logic', 'copiar-lead': 'copy-lead', 'comandos': 'commands',
  'estructura': 'structure', 'problemas': 'troubleshooting'
};

function render(keepScroll) {
  const list = pages();
  const raw = location.hash.slice(1);
  const id = LEGACY[raw] || raw;
  const idx = Math.max(0, list.findIndex(p => p.id === id));
  const p = list[idx];
  buildSide(p.id);

  page.innerHTML = '<div class="crumb">' + groupName(p.group) + '</div><h1>' + p.title + '</h1>' +
    (p.missing ? '<div class="warn"><p>' + t('untranslated') + '</p></div>' : '') + p.html;

  const prev = list[idx - 1], next = list[idx + 1];
  page.insertAdjacentHTML('beforeend', '<div class="pager">' +
    (prev ? '<a href="#' + prev.id + '"><small>' + t('previous') + '</small>' + prev.title + '</a>' : '<span></span>') +
    (next ? '<a class="next" href="#' + next.id + '"><small>' + t('next') + '</small>' + next.title + '</a>' : '') + '</div>');

  page.querySelectorAll('pre').forEach(pre => {
    const b = document.createElement('button');
    b.type = 'button'; b.textContent = t('copy');
    b.addEventListener('click', async () => {
      try { await navigator.clipboard.writeText(pre.querySelector('code').textContent); b.textContent = t('copied'); }
      catch (e) { b.textContent = t('copyManual'); }
      setTimeout(() => { b.textContent = t('copy'); }, 1500);
    });
    pre.appendChild(b);
  });

  const heads = [...page.querySelectorAll('h2[id]')];
  toc.innerHTML = heads.length ? '<h5>' + t('onThisPage') + '</h5>' + heads.map(h => '<a href="#' + p.id + '" data-to="' + h.id + '">' + h.textContent + '</a>').join('') : '';
  toc.querySelectorAll('a').forEach(a => a.addEventListener('click', e => {
    e.preventDefault();
    const el = document.getElementById(a.dataset.to);
    if (el) el.scrollIntoView();
  }));

  document.title = p.title + ' · ' + t('siteTitle');
  side.classList.remove('open');
  if (!keepScroll) window.scrollTo(0, 0);
}

function search(term) {
  term = term.trim().toLowerCase();
  if (term.length < 2) { results.classList.remove('open'); return; }
  const hits = pages().map(p => {
    const text = searchText(p);
    const title = p.title.toLowerCase().includes(term) ? 2 : 0;
    const i = text.toLowerCase().indexOf(term);
    return { p, text, i, score: title + (i >= 0 ? 1 : 0) };
  }).filter(h => h.score > 0).sort((a, b) => b.score - a.score);
  results.innerHTML = hits.length
    ? hits.map(h => {
        const snip = h.i >= 0 ? '…' + h.text.slice(Math.max(0, h.i - 40), h.i + 90) + '…' : '';
        return '<a href="#' + h.p.id + '">' + h.p.title + '<small>' + groupName(h.p.group) + (snip ? ' · ' + snip.replace(/</g, '&lt;') : '') + '</small></a>';
      }).join('')
    : '<a href="#" onclick="return false">' + t('noResults') + '<small>' + t('tryAnother') + '</small></a>';
  results.classList.add('open');
}

/* Selector de idioma: una opción por cada archivo lang/*.js cargado. */
langSel.innerHTML = Object.keys(LANGS).map(code => '<option value="' + code + '">' + LANGS[code].name + '</option>').join('');
langSel.addEventListener('change', () => {
  lang = langSel.value;
  try { localStorage.setItem('docs.lang', lang); } catch (e) { /* sin almacenamiento */ }
  q.value = ''; results.classList.remove('open');
  applyUi();
  render(true);
});

q.addEventListener('input', () => search(q.value));
results.addEventListener('click', () => { results.classList.remove('open'); q.value = ''; });
document.addEventListener('click', e => { if (!e.target.closest('.search')) results.classList.remove('open'); });
$('menu-btn').addEventListener('click', () => side.classList.toggle('open'));
$('theme').addEventListener('click', () => {
  const root = document.documentElement;
  const dark = root.dataset.theme ? root.dataset.theme === 'dark' : matchMedia('(prefers-color-scheme: dark)').matches;
  root.dataset.theme = dark ? 'light' : 'dark';
});
addEventListener('hashchange', () => render(false));

if (Object.keys(LANGS).length) { applyUi(); render(false); }
else { page.textContent = 'No language files found in docs/lang/.'; }

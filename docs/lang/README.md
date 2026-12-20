# Idiomas de la documentación / Documentation languages

Cada idioma es un archivo en esta carpeta (`es.js`, `en.js`). La página los detecta sola y los muestra en el selector de idioma.

Each language is one file in this folder (`es.js`, `en.js`). The page finds them by itself and lists them in the language selector.

## Agregar un idioma / Add a language

1. Copia `en.js` con el código del idioma, por ejemplo `fr.js` (francés) o `pt.js` (portugués).
   Copy `en.js` using the language code, for example `fr.js` or `pt.js`.
2. Cambia `.en = {` por `.fr = {` (la primera línea de código) y `name: 'Français'`.
   Change `.en = {` to `.fr = {` (the first line of code) and set `name: 'Français'`.
3. Traduce `ui`, `groups` y el `title` y `html` de cada página. **No cambies** el `id` ni el `group` de cada página: son compartidos entre idiomas (el `id` es lo que va tras `#` en la dirección). Los `id="..."` de los `h2` sí puedes traducirlos.
   Translate `ui`, `groups` and each page's `title` and `html`. **Do not change** each page's `id` and `group`: they are shared across languages (the `id` is what follows `#` in the address). The `id="..."` of the `h2` headings may be translated.
4. En `docs/index.html`, añade una línea antes de `app.js`:
   In `docs/index.html`, add one line before `app.js`:

   ```html
   <script src="lang/fr.js"></script>
   ```

Listo / Done. No hay que tocar `app.js`.

## Traducción parcial / Partial translation

Una página que falte en tu archivo se muestra en inglés con un aviso, así que puedes traducir poco a poco. Lo mismo vale para las claves de `ui`.

A page missing from your file is shown in English with a notice, so you can translate gradually. The same applies to `ui` keys.

## Reglas / Rules

- El inglés (`en.js`) es el idioma por defecto: define el orden de las páginas. English is the default language: it sets the page order.
- No uses `${` ni comillas invertidas sin escapar dentro del HTML (están dentro de plantillas de JavaScript). Escribe `\`` para una comilla invertida. Do not use `${` or unescaped backticks inside the HTML; write `\`` for a literal backtick.
- En el código de ejemplo, escapa `&` como `&amp;` y `<` `>` como `&lt;` `&gt;`. In code samples, escape `&` as `&amp;` and `<` `>` as `&lt;` `&gt;`.

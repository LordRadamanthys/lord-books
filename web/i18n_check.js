// Lists interface texts without an English translation, and translations nothing uses.
// Run with: node web/i18n_check.js
const fs = require("fs");
const path = require("path");
const vm = require("vm");
const read = (f) => fs.readFileSync(path.join(__dirname, "static", f), "utf8");

// Same in both languages, or not shown as a sentence.
const SAME = new Set([
  "Lord Books", "Lord Books v0.1", "L//", "Teal", "Tags", "Status", "ISBN", "Normal", "Sepia", "PDF", "Aa", "PT", "EN",
  "Português", "English", "Project Gutenberg", "Standard Ebooks", "~/Calibre Library",
]);

const src = read("i18n.js");
const { EN } = vm.runInNewContext(src.slice(0, src.indexOf("function fillText")) + "\n;({ EN })", {
  localStorage: { getItem: () => "en" }, navigator: {},
});

const used = new Set();
const str = `"(?:[^"\\\\]|\\\\.)*"`;
for (const f of ["app.js", "reader.js"]) {
  const js = read(f);
  for (const m of js.matchAll(new RegExp(`\\btr\\((${str})`, "g"))) used.add(JSON.parse(m[1]));
  for (const m of js.matchAll(new RegExp(`\\btrn\\([^"]*?(${str}), (${str})`, "g"))) used.add(JSON.parse(m[1])).add(JSON.parse(m[2]));
}
let html = read("index.html").replace(/<head>[\s\S]*?<\/head>|<!--[\s\S]*?-->/g, "");
html = html.replace(/<(\w+)([^>]*?) data-i18n="([^"]+)"[^>]*>[\s\S]*?<\/\1>/g, (_, _tag, _attrs, key) => (used.add(key), ""));
for (const m of html.matchAll(/ (?:placeholder|title|aria-label)="([^"]+)"/g)) used.add(m[1]);
for (const m of html.matchAll(/>([^<]+)</g)) {
  const text = m[1].trim().replace(/\s+/g, " ");
  if (/[A-Za-zÀ-ú]{2}|N\.º/.test(text)) used.add(text);
}

const missing = [...used].filter((k) => !SAME.has(k) && !(k in EN));
const unused = Object.keys(EN).filter((k) => !used.has(k));
const broken = Object.entries(EN).filter(([pt, en]) =>
  / /.test(pt) && String(pt.match(/\{\w+\}/g)?.sort()) !== String(en.match(/\{\w+\}/g)?.sort()));
for (const k of missing) console.log("sem tradução:", k);
for (const k of unused) console.log("sem uso:", k);
for (const [k] of broken) console.log("variáveis diferentes:", k);
if (missing.length || unused.length || broken.length) process.exit(1);
console.log(`${used.size} textos conferidos`);

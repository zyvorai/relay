#!/usr/bin/env node
// Post-process site/dist: minify + content-hash CSS/JS, then inject a strict
// CSP <meta> whose hashes cover the page's two inline blocks.
//   node scripts/site-postprocess.mjs <dist-dir>
import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { readFileSync, writeFileSync, renameSync, rmSync } from 'node:fs';
import { join } from 'node:path';

const dist = process.argv[2];
if (!dist) { console.error('usage: site-postprocess.mjs <dist>'); process.exit(2); }

const hex = (buf) => createHash('sha256').update(buf).digest('hex').slice(0, 10);
const sri = (text) => `'sha256-${createHash('sha256').update(text).digest('base64')}'`;

function minify(src, out) {
  execFileSync('npx', ['--yes', 'esbuild@0.25.0', src, '--minify', '--log-level=warning', `--outfile=${out}`], { stdio: ['ignore', 'inherit', 'inherit'] });
}

const htmlPath = join(dist, 'index.html');
let html = readFileSync(htmlPath, 'utf8');

for (const rel of ['css/site.css', 'js/core.js', 'js/site.js']) {
  const src = join(dist, rel);
  const tmp = `${src}.min`;
  minify(src, tmp);
  const body = readFileSync(tmp);
  const dot = rel.lastIndexOf('.');
  const hashed = `${rel.slice(0, dot)}.${hex(body)}${rel.slice(dot)}`;
  renameSync(tmp, join(dist, hashed));
  rmSync(src);
  if (!html.includes(rel)) throw new Error(`index.html does not reference ${rel}`);
  html = html.replaceAll(rel, hashed);
}

// CSP: hash the exact text of the inline theme <script> and the <noscript><style>.
const inline = [];
const scriptRe = /<script>([\s\S]*?)<\/script>/g;
for (const m of html.matchAll(scriptRe)) inline.push({ kind: 'script', text: m[1] });
const styleRe = /<noscript><style>([\s\S]*?)<\/style><\/noscript>/g;
for (const m of html.matchAll(styleRe)) inline.push({ kind: 'style', text: m[1] });

const hashes = (kind) => inline.filter((i) => i.kind === kind).map((i) => sri(i.text)).join(' ');
const csp = [
  "default-src 'none'",
  `script-src 'self' ${hashes('script')}`.trim(),
  `style-src 'self' ${hashes('style')}`.trim(),
  "img-src 'self' data:",
  "font-src 'self'",
  "manifest-src 'self'",
  "connect-src 'self'",
  "base-uri 'none'",
  "form-action 'none'",
].join('; ');

if (!html.includes('<!--CSP-->')) throw new Error('index.html is missing the <!--CSP--> placeholder');
html = html.replace('<!--CSP-->', `<meta http-equiv="Content-Security-Policy" content="${csp}">`);
writeFileSync(htmlPath, html);
console.log(`postprocess: minified+hashed 3 assets, CSP with ${inline.length} inline hash(es)`);

// changelog.html: static page, one inline <style>, no scripts. Same policy, hashes for its own style.
const clPath = join(dist, 'changelog.html');
let cl = readFileSync(clPath, 'utf8');
if (!cl.includes('<!--CSP-->')) throw new Error('changelog.html is missing the <!--CSP--> placeholder');
if (/<script[\s>]/i.test(cl)) throw new Error('changelog.html must not contain scripts');
const clStyles = [...cl.matchAll(/<style>([\s\S]*?)<\/style>/g)].map((m) => sri(m[1])).join(' ');
const clCsp = [
  "default-src 'none'",
  "script-src 'none'",
  `style-src ${clStyles}`,
  "img-src 'self' data:",
  "base-uri 'none'",
  "form-action 'none'",
].join('; ');
cl = cl.replace('<!--CSP-->', `<meta http-equiv="Content-Security-Policy" content="${clCsp}">`);
writeFileSync(clPath, cl);
console.log('postprocess: changelog.html CSP injected');

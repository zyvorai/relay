// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

#!/usr/bin/env node
/**
 * Build colorful Fasal presentation PDFs from HTML slide decks.
 *
 * Usage: node scripts/build-fasal-pdfs.mjs
 *        make fasal-pdfs
 *
 * Prefers Playwright (hypersdk-web or local node_modules); falls back to Chrome --print-to-pdf.
 */
import { execFileSync, spawnSync } from 'node:child_process';
import { copyFileSync, existsSync, mkdirSync, writeFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { createRequire } from 'node:module';

const __dirname = dirname(fileURLToPath(import.meta.url));
const ROOT = resolve(__dirname, '..');
const PRESENTATIONS = join(ROOT, 'docs/presentations');
const DESKTOP = join(homedir(), 'Desktop');

const DECKS = [
  {
    folder: 'fasal',
    html: 'edge-stack.html',
    pdf: 'Zyvor-for-Fasal-Edge-Stack.pdf',
    title: 'Zyvor for Fasal — Lightweight edge stack',
  },
  {
    folder: 'fasal',
    html: 'control-loop.html',
    pdf: 'Zyvor-Relay-Fasal-Control-Loop.pdf',
    title: 'Zyvor Relay for Fasal — Control loop',
  },
  {
    folder: 'fasal',
    html: 'demo-explained.html',
    pdf: 'Zyvor-Relay-Fasal-Demo-Explained.pdf',
    title: 'Zyvor Relay for Fasal — Plain-language demo guide',
  },
  {
    folder: 'fasal',
    html: 'demo-technical.html',
    pdf: 'Zyvor-Relay-Fasal-Demo-Technical.pdf',
    title: 'Zyvor Relay for Fasal — Technical demo architecture',
  },
  {
    folder: 'relay',
    html: 'architecture.html',
    pdf: 'Zyvor-Relay-Architecture.pdf',
    title: 'Zyvor Relay — Product & architecture',
  },
];

const CHROME_CANDIDATES = [
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/Applications/Chromium.app/Contents/MacOS/Chromium',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
  '/usr/bin/chromium-browser',
];

function findChrome() {
  for (const c of CHROME_CANDIDATES) if (existsSync(c)) return c;
  return null;
}

function loadPlaywright() {
  const require = createRequire(import.meta.url);
  const candidates = [
    join(ROOT, 'node_modules/playwright'),
    join(homedir(), 'tt/hypersdk-web/node_modules/playwright'),
    join(homedir(), 'tt/forge/web-ui/node_modules/playwright'),
  ];
  for (const p of candidates) {
    if (existsSync(join(p, 'package.json'))) {
      try {
        return require(p);
      } catch {
        /* continue */
      }
    }
  }
  return null;
}

async function renderWithPlaywright(pw, htmlPath, pdfPath) {
  const { chromium } = pw;
  const browser = await chromium.launch({
    channel: existsSync(CHROME_CANDIDATES[0]) ? 'chrome' : undefined,
    headless: true,
  });
  try {
    const page = await browser.newPage({ viewport: { width: 960, height: 540 } });
    await page.goto(pathToFileURL(htmlPath).href, { waitUntil: 'networkidle' });
    // One PDF page per .slide via CSS page size + break-after
    await page.pdf({
      path: pdfPath,
      width: '13.333in',
      height: '7.5in',
      printBackground: true,
      margin: { top: '0', right: '0', bottom: '0', left: '0' },
      preferCSSPageSize: true,
    });
  } finally {
    await browser.close();
  }
}

function renderWithChrome(chrome, htmlPath, pdfPath) {
  execFileSync(
    chrome,
    [
      '--headless=new',
      '--disable-gpu',
      '--no-pdf-header-footer',
      '--print-to-pdf-no-header',
      `--print-to-pdf=${pdfPath}`,
      pathToFileURL(htmlPath).href,
    ],
    { stdio: 'inherit' },
  );
}

async function main() {
  const pw = loadPlaywright();
  const chrome = findChrome();
  if (!pw && !chrome) {
    console.error('ERROR: need Playwright or Google Chrome/Chromium to print PDFs');
    process.exit(1);
  }
  console.log(pw ? 'Using Playwright' : `Using Chrome: ${chrome}`);

  for (const deck of DECKS) {
    const outDir = join(PRESENTATIONS, deck.folder);
    mkdirSync(outDir, { recursive: true });
    const htmlPath = join(outDir, deck.html);
    const pdfPath = join(outDir, deck.pdf);
    if (!existsSync(htmlPath)) {
      console.error(`Missing ${htmlPath}`);
      process.exit(1);
    }
    console.log(`Printing ${deck.pdf} …`);
    if (pw) {
      await renderWithPlaywright(pw, htmlPath, pdfPath);
    } else {
      renderWithChrome(chrome, htmlPath, pdfPath);
    }
    if (!existsSync(pdfPath)) {
      console.error(`Failed to write ${pdfPath}`);
      process.exit(1);
    }
    const desk = join(DESKTOP, deck.pdf);
    try {
      copyFileSync(pdfPath, desk);
      console.log(`  → ${pdfPath}`);
      console.log(`  → ${desk}`);
    } catch (err) {
      console.warn(`  (Desktop copy skipped: ${err.message})`);
      console.log(`  → ${pdfPath}`);
    }
  }

  // Point legacy plain PDF name at the control-loop deck for existing links
  const legacy = join(ROOT, 'docs/FASAL_ACCOMMODATION.pdf');
  copyFileSync(join(PRESENTATIONS, 'fasal', 'Zyvor-Relay-Fasal-Control-Loop.pdf'), legacy);
  console.log(`Updated docs/FASAL_ACCOMMODATION.pdf → control-loop deck`);

  writeFileSync(
    join(PRESENTATIONS, 'fasal', 'README.md'),
    `# Fasal presentation PDFs

Colorful landscape decks for fasal.co sessions.

| File | Use |
|------|-----|
| [Zyvor-Relay-Fasal-Demo-Explained.pdf](Zyvor-Relay-Fasal-Demo-Explained.pdf) | **Non-tech guide** — what Relay does, how we simulate, talk track |
| [Zyvor-Relay-Fasal-Demo-Technical.pdf](Zyvor-Relay-Fasal-Demo-Technical.pdf) | **Technical architecture** — ports, wire contract, state machine, SQL, redeploy |
| [Zyvor-for-Fasal-Edge-Stack.pdf](Zyvor-for-Fasal-Edge-Stack.pdf) | Opening: k3s edge + Relay stack |
| [Zyvor-Relay-Fasal-Control-Loop.pdf](Zyvor-Relay-Fasal-Control-Loop.pdf) | Deep dive: Accept→Verify + policies |
| [DEMO_RUNBOOK.md](DEMO_RUNBOOK.md) | How to run the live lab |
| [Zyvor-Relay-Fasal-E2E-Demo.odt](Zyvor-Relay-Fasal-E2E-Demo.odt) | OpenDocument brief |

Also see product architecture: [../relay/Zyvor-Relay-Architecture.pdf](../relay/Zyvor-Relay-Architecture.pdf)

Sources: \`demo-explained.html\`, \`demo-technical.html\`, \`edge-stack.html\`, \`control-loop.html\`

Rebuild:

\`\`\`bash
make fasal-pdfs
# or
node scripts/build-fasal-pdfs.mjs
\`\`\`
`,
  );

  writeFileSync(
    join(PRESENTATIONS, 'relay', 'README.md'),
    `# Zyvor Relay presentations

| File | Use |
|------|-----|
| [Zyvor-Relay-Architecture.pdf](Zyvor-Relay-Architecture.pdf) | **Full product & architecture** — laws, loop, topology, workers, Postgres, Action Gateway, console, deploy, verification |

Source: \`architecture.html\`

Rebuild: \`make fasal-pdfs\` (builds all presentation PDFs) or \`node scripts/build-fasal-pdfs.mjs\`
`,
  );
  console.log('Done.');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});

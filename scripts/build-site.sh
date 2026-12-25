#!/usr/bin/env bash
# Build the public marketing site into site/dist (static, no deps).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT/site"

for f in index.html 404.html changelog.html robots.txt manifest.webmanifest css/site.css js/core.js js/site.js assets/og.png assets/zyvor-mark.svg assets/apple-touch-icon.png assets/console-light.webp assets/console-dark.webp; do
  [ -f "$f" ] || { echo "build-site: missing required file: $f" >&2; exit 1; }
done

rm -rf dist && mkdir dist
cp -R index.html 404.html changelog.html robots.txt manifest.webmanifest css js assets dist/
rm -f dist/assets/og.svg
cat > dist/sitemap.xml <<X
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://zyvorai.github.io/relay-site/</loc><lastmod>$(date -u +%Y-%m-%d)</lastmod></url><url><loc>https://zyvorai.github.io/relay-site/changelog.html</loc><lastmod>$(date -u +%Y-%m-%d)</lastmod></url></urlset>
X
touch dist/.nojekyll

# Minify + content-hash CSS/JS and inject the CSP.
node "$ROOT/scripts/site-postprocess.mjs" dist

# Leak guard: nothing internal may reach the public tree. Case-insensitive,
# text files only (-I); binaries are covered by the file allowlist above.
LEAK_RE='[a-z0-9_-]+@([0-9]{1,3}\.){3}[0-9]{1,3}|zyvorai/relay\.git|BEGIN [A-Z ]*PRIVATE|password|secret|api[_-]?key|ghp_[A-Za-z0-9]|github_pat_|AKIA[0-9A-Z]{12}|xox[baprs]-|Bearer [A-Za-z0-9._-]{20,}'
if grep -rIiEn "$LEAK_RE" dist; then
  echo "build-site: leak guard tripped" >&2; exit 1
fi
if find dist -name '.env*' -o -name '*.pem' -o -name '*.key' | grep -q .; then
  echo "build-site: forbidden file type in dist" >&2; exit 1
fi

# Size budget (bytes): keep the page light.
budget() { # glob-under-dist max
  local f sz; f=$(ls dist/$1 2>/dev/null | head -1)
  [ -n "$f" ] || { echo "build-site: nothing matches dist/$1" >&2; exit 1; }
  sz=$(wc -c < "$f")
  [ "$sz" -le "$2" ] || { echo "build-site: $f is $sz bytes (budget $2)" >&2; exit 1; }
}
budget index.html 45000
budget changelog.html 12000
budget 'css/site.*.css' 30000
budget 'js/site.*.js' 20000
budget 'js/core.*.js' 5000
budget assets/og.png 250000
budget assets/console-light.webp 60000
budget assets/console-dark.webp 60000
total=$(du -sk dist | cut -f1)
[ "$total" -le 1536 ] || { echo "build-site: dist is ${total}KB (budget 1536KB)" >&2; exit 1; }

echo "site built: $(pwd)/dist (${total}KB)"

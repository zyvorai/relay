#!/usr/bin/env bash
# Build the public marketing site into site/dist (static, no deps).
set -euo pipefail
cd "$(dirname "$0")/../site"

for f in index.html 404.html robots.txt css/site.css js/core.js js/site.js assets/og.png assets/zyvor-mark.svg; do
  [ -f "$f" ] || { echo "build-site: missing required file: $f" >&2; exit 1; }
done

rm -rf dist && mkdir dist
cp -R index.html 404.html robots.txt css js assets dist/
rm -f dist/assets/og.svg
cat > dist/sitemap.xml <<X
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://zyvorai.github.io/relay-site/</loc><lastmod>$(date -u +%Y-%m-%d)</lastmod></url></urlset>
X
touch dist/.nojekyll

# Leak guard: nothing internal may reach the public tree. Case-insensitive,
# text files only (-I); binaries are covered by the file allowlist above.
LEAK_RE='175\.110\.|sus@|zyvorai/relay\.git|BEGIN [A-Z ]*PRIVATE|password|secret|api[_-]?key|ghp_[A-Za-z0-9]|github_pat_|AKIA[0-9A-Z]{12}|xox[baprs]-|Bearer [A-Za-z0-9._-]{20,}'
if grep -rIiEn "$LEAK_RE" dist; then
  echo "build-site: leak guard tripped" >&2; exit 1
fi
if find dist -name '.env*' -o -name '*.pem' -o -name '*.key' | grep -q .; then
  echo "build-site: forbidden file type in dist" >&2; exit 1
fi

# Size budget (bytes): keep the page light.
budget() { # file max
  local sz; sz=$(wc -c < "dist/$1")
  [ "$sz" -le "$2" ] || { echo "build-site: $1 is $sz bytes (budget $2)" >&2; exit 1; }
}
budget index.html 40000
budget css/site.css 40000
budget js/site.js 30000
budget js/core.js 10000
budget assets/og.png 250000
total=$(du -sk dist | cut -f1)
[ "$total" -le 1024 ] || { echo "build-site: dist is ${total}KB (budget 1024KB)" >&2; exit 1; }

echo "site built: $(pwd)/dist (${total}KB)"

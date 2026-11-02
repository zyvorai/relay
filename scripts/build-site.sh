#!/usr/bin/env bash
# Build the public marketing site into site/dist (static, no deps).
set -euo pipefail
cd "$(dirname "$0")/../site"
rm -rf dist && mkdir dist
cp -R index.html 404.html robots.txt css js assets dist/
rm -f dist/assets/og.svg
cat > dist/sitemap.xml <<X
<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9"><url><loc>https://zyvorai.github.io/relay-site/</loc></url></urlset>
X
touch dist/.nojekyll
# Leak guard: nothing internal may reach the public tree.
if grep -rIEn '175\.110\.|sus@|zyvorai/relay\.git|BEGIN [A-Z ]*PRIVATE|password|secret' dist; then
  echo "build-site: leak guard tripped" >&2; exit 1
fi
echo "site built: $(pwd)/dist"

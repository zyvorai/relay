#!/usr/bin/env bash
# Publish ONLY site/dist + public README to the public repo. Outward-facing: run deliberately.
set -euo pipefail
REPO="${SITE_REPO:-zyvorai/relay-site}"
root="$(cd "$(dirname "$0")/.." && pwd)"
"$root/scripts/build-site.sh"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
gh repo clone "$REPO" "$tmp/repo" -- --quiet 2>/dev/null || { git init -q -b main "$tmp/repo"; git -C "$tmp/repo" remote add origin "https://github.com/$REPO.git"; }
find "$tmp/repo" -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +
cp -R "$root/site/dist/." "$tmp/repo/"
cp "$root/site/PUBLIC_README.md" "$tmp/repo/README.md"
cp "$root/LICENSE" "$tmp/repo/LICENSE"
git -C "$tmp/repo" add -A
git -C "$tmp/repo" commit -qm "Update site" || { echo "no changes"; exit 0; }
git -C "$tmp/repo" push -u origin main

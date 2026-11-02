#!/usr/bin/env bash
# Publish ONLY site/dist + public README to the public repo. Outward-facing: run deliberately.
set -euo pipefail
REPO="${SITE_REPO:-zyvorai/relay-site}"
root="$(cd "$(dirname "$0")/.." && pwd)"

# Only publish what is committed on main: no half-edited or branch-only site.
if [ "${ALLOW_DIRTY:-0}" != "1" ]; then
  branch="$(git -C "$root" rev-parse --abbrev-ref HEAD)"
  [ "$branch" = "main" ] || { echo "publish-site: on '$branch', not main (ALLOW_DIRTY=1 to override)" >&2; exit 1; }
  if [ -n "$(git -C "$root" status --porcelain -- site scripts LICENSE)" ]; then
    echo "publish-site: uncommitted changes under site/, scripts/ or LICENSE" >&2
    git -C "$root" status --short -- site scripts LICENSE >&2
    exit 1
  fi
fi

"$root/scripts/build-site.sh"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
gh repo clone "$REPO" "$tmp/repo" -- --quiet 2>/dev/null || { git init -q -b main "$tmp/repo"; git -C "$tmp/repo" remote add origin "https://github.com/$REPO.git"; }
find "$tmp/repo" -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +
cp -R "$root/site/dist/." "$tmp/repo/"
cp "$root/site/PUBLIC_README.md" "$tmp/repo/README.md"
cp "$root/LICENSE" "$tmp/repo/LICENSE"
git -C "$tmp/repo" add -A
if git -C "$tmp/repo" diff --cached --quiet; then
  echo "no changes"; exit 0
fi
git -C "$tmp/repo" commit -qm "Update site"
git -C "$tmp/repo" push -u origin main

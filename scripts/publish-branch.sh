#!/usr/bin/env bash
# Publishes the generated rule-sets ($TREE, default out/tree: cmd/build's tree plus the compiled sing-box/)
# as one orphan commit on the `release` branch, only when the content changed. The branch is force-pushed
# on purpose: it always holds a single commit, so thousands of files never pile up as history.
# Layout (one folder per format; <tag> is a v2fly geosite tag, a country code or one of ours):
#   sing-box/domain/<name>.srs           sing-box/ip/<name>.srs   (<name>: geosite-/geoip- prefix for countries only)
#   shadowrocket/domain/<tag>.list       shadowrocket/ip/<tag>.list
#   txt/domain/<tag>.txt                 txt/ip/<tag>.txt
#   v2ray/geosite.dat                    v2ray/geoip.dat
#   mikrotik/<tag>.rsc                   adguard/<tag>.txt, adguard/default.txt
#   SHA256SUMS                           every file, by its path in the branch
# Run it from the repo root after the build and compile steps.
# Needs GH_TOKEN, GITHUB_REPOSITORY, GITHUB_SHA, BOT_NAME and BOT_EMAIL.
# PUBLISH_DRY_RUN=1 builds the tree and prints what it would do, without pushing.
set -euo pipefail

branch=release
src=${TREE:-out/tree}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tree=$work/tree
cp -R "$src" "$tree"

# A partial tree must never replace a good branch: refuse before pushing.
for f in sing-box/domain/geosite-ir.srs sing-box/ip/geoip-ir.srs v2ray/geosite.dat v2ray/geoip.dat \
  txt/domain/geosite-ir.txt txt/ip/geoip-ir.txt shadowrocket/domain/geosite-ir.list shadowrocket/ip/geoip-ir.list adguard/default.txt; do
  [ -s "$tree/$f" ] || { echo "::error::$f is missing or empty; $branch branch left as it is"; exit 1; }
done
n=$(find "$tree" -type f | wc -l | tr -d ' ')
[ "$n" -ge 4000 ] || { echo "::error::only $n files (want 4000+); $branch branch left as it is"; exit 1; }

# GitHub rejects files over 100 MB; fail before the push with a clear message.
big=$(find "$tree" -type f -size +95M)
if [ -n "$big" ]; then
  echo "::error::files too large for a git push (over 95 MB): $big"
  exit 1
fi

# Unchanged sources give an identical SHA256SUMS.
(cd "$tree" && find . -type f -print0 | LC_ALL=C sort -z | xargs -0 sha256sum | sed 's#  \./#  #' > "$work/SHA256SUMS")
mv "$work/SHA256SUMS" "$tree/SHA256SUMS"
echo "$branch branch: $(wc -l < "$tree/SHA256SUMS") files, $(du -sm "$tree" | cut -f1) MB"

if [ "${PUBLISH_DRY_RUN:-}" = 1 ]; then
  echo "dry run: not pushing"
  exit 0
fi

if gh api "repos/$GITHUB_REPOSITORY/contents/SHA256SUMS?ref=$branch" -H 'Accept: application/vnd.github.raw' > "$work/prev" 2>/dev/null \
  && cmp -s "$work/prev" "$tree/SHA256SUMS"; then
  echo "No changes since the last push to $branch."
  exit 0
fi

cd "$tree"
git init -q -b "$branch"
git config user.name "$BOT_NAME"
git config user.email "$BOT_EMAIL"
git add -A
git commit -q -m "chore: generated files from ${GITHUB_SHA::7}"
git push -q --force "https://x-access-token:${GH_TOKEN}@github.com/${GITHUB_REPOSITORY}.git" "$branch"
echo "Pushed $branch."

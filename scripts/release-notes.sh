#!/usr/bin/env bash
# Prints release notes: when the release was built and where the files are.
# Usage: release-notes.sh <previous release dir> <new release dir> <unix time>
set -euo pipefail
now=$3

echo "- Updated on $(date -u -d "@$now" '+%A %Y-%m-%d %H:%M:%S UTC') from ${GITHUB_SHA::7}"
echo "- Always download from \`https://github.com/${GITHUB_REPOSITORY}/releases/latest/download/<file>\` to get latest version."
echo "- These are the app configs. The rule-sets they point at are on the [\`release\` branch](https://github.com/${GITHUB_REPOSITORY}/tree/release) and update daily."

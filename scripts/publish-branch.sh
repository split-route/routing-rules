#!/usr/bin/env bash
# Publishes every generated file as one orphan commit on the `release` branch, only when the
# content changed. The branch is force-pushed on purpose: it always holds a single commit, so
# thousands of files never pile up as history. One folder per client or purpose, and a folder
# holds only what that client reads. Layout:
#   shadowrocket/   RULE-SET .list files, shadowrocket.conf, routing-rules.sgmodule
#   surge/          DOMAIN-SET lists (*-domainset.txt)
#   sing-box/       geoip/, geosite/ (.srs: every upstream country and category from SagerNet, with ours added; a name in both
#                   is the two merged), source/ (the .json each of our .srs is compiled from), config/ (route, dns)
#   mihomo/         rule-set/ (.mrs), text/ (the text each .mrs is compiled from), config/ (clash.yaml, dns)
#   xray/           geosite.dat, geoip.dat, config/ (xray and v2rayN routing, dns)
#   karing/         karing.json
#   adguard/        AdGuard Home / Pi-hole blocklists;  hosts/  hosts-format blocklists
#   wireguard/ openvpn/ mikrotik/ cidr/ pac/   router, VPN and browser files
#   v2ray/              the full upstream geosite.dat (v2fly/domain-list-community) and geoip.dat (v2fly/geoip)
#   SHA256SUMS          every file, by its path in the branch
# A generated file this script has
# no folder for fails the run: a new output must be given its place here.
# Run it from the repo root after the build, compile and assemble steps.
# Needs REL, GH_TOKEN, GITHUB_REPOSITORY, GITHUB_SHA, BOT_NAME and BOT_EMAIL.
# PUBLISH_DRY_RUN=1 builds the tree and prints what it would do, without pushing.
set -euo pipefail

branch=release
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
tree=$work/tree
mkdir "$tree"

# fetch_geo <repo> <dir> <min files>: the rule-set branch of a SagerNet geo repo, checked before use.
# A failed or implausible fetch keeps the branch as it is: yesterday's lists beat none.
fetch_geo() {
  local repo=$1 dir=$2 min=$3 src=$work/$1.src
  git clone -q --depth 1 --branch rule-set "https://github.com/SagerNet/$repo.git" "$src" || return 1
  mkdir -p "$tree/$dir"
  find "$src" -maxdepth 1 -name '*.srs' -exec cp {} "$tree/$dir/" \;
  local n; n=$(find "$tree/$dir" -name '*.srs' | wc -l | tr -d ' ')
  [ "$n" -ge "$min" ] || { echo "::warning::$repo has only $n rule-sets (want $min+)"; return 1; }
  for f in "$tree/$dir"/*.srs; do   # "SRS" magic: a rule-set, not an HTML error page
    [ "$(head -c 3 "$f")" = "SRS" ] || { echo "::warning::$f is not a rule-set"; return 1; }
  done
}
# fetch_dat <repo> <asset> <name> <min bytes>: a v2fly release file, checked against its published sha256.
fetch_dat() {
  local url=https://github.com/v2fly/$1/releases/latest/download/$2 f=$tree/v2ray/$3
  mkdir -p "$tree/v2ray"
  curl -fsSL --retry 3 -o "$f" "$url" && curl -fsSL --retry 3 -o "$work/$3.sum" "$url.sha256sum" || return 1
  [ "$(sha256sum "$f" | cut -d' ' -f1)" = "$(cut -d' ' -f1 "$work/$3.sum")" ] || { echo "::warning::$3 does not match its sha256"; return 1; }
  [ "$(wc -c < "$f")" -ge "$4" ] || { echo "::warning::$3 is too small"; return 1; }
}
if ! { fetch_geo sing-geosite sing-box/geosite 1000 && fetch_geo sing-geoip sing-box/geoip 200 \
  && fetch_dat domain-list-community dlc.dat geosite.dat 1000000 && fetch_dat geoip geoip.dat geoip.dat 5000000; }; then
  echo "::warning::upstream geo sets unavailable; $branch branch left as it is"
  exit 0
fi

# Our files go in after the upstream sets are in place. A rule-set both publish (geoip-ir, geosite-private) is not overwritten but merged:
# the upstream .srs is decompiled, its rules and ours are put in one rule-set (rules are ORed, so that is the union), and compiled again.
merge=()

# place <file> <folder>: puts a generated file in its folder of the branch.
place() { mkdir -p "$tree/$2" && cp "$1" "$tree/$2/"; }
for f in "$REL"/*; do
  n=$(basename "$f")
  case "$n" in
    SHA256SUMS) ;;   # rebuilt below for the whole tree
    *-domainset.txt) place "$f" surge ;;
    adguard-*.txt) place "$f" adguard ;;
    hosts-*.txt) place "$f" hosts ;;
    *.list|shadowrocket.conf|routing-rules.sgmodule) place "$f" shadowrocket ;;
    geo*-*.json) place "$f" sing-box/source ;;   # a merged one replaces it below
    geo*-*.srs)
      if [ -e "$tree/sing-box/${n%%-*}/$n" ]; then merge+=("$n"); else place "$f" "sing-box/${n%%-*}"; fi ;;
    sing-box-*.json) place "$f" sing-box/config ;;
    *.mrs) place "$f" mihomo/rule-set ;;
    clash.yaml|clash-dns.yaml) place "$f" mihomo/config ;;
    geosite.dat|geoip.dat) place "$f" xray ;;
    xray-*.json|v2rayn-routing.json) place "$f" xray/config ;;
    karing.json) place "$f" karing ;;
    wireguard-*.txt) place "$f" wireguard ;;
    openvpn-*.txt) place "$f" openvpn ;;
    mikrotik-*.rsc) place "$f" mikrotik ;;
    ir-cidr4.txt|ir-cidr6.txt) place "$f" cidr ;;
    proxy.pac) place "$f" pac ;;
    *) echo "::error::$n has no folder in the release branch (add it to scripts/publish-branch.sh)"; exit 1 ;;
  esac
done
mkdir -p "$tree/mihomo/text" && cp out/clash/*.txt "$tree/mihomo/text/"

for n in ${merge[@]+"${merge[@]}"}; do
  command -v sing-box >/dev/null && command -v jq >/dev/null || { echo "::error::sing-box and jq are needed to merge $n"; exit 1; }
  dest=$tree/sing-box/${n%%-*}/$n
  sing-box rule-set decompile "$dest" -o "$work/up.json"
  # ponytail: whole rules are deduplicated, not their entries; merge entries of equal keys if the file size ever matters.
  jq -S -s '{version: (map(.version) | max), rules: (map(.rules) | add | unique)}' "$work/up.json" "$REL/${n%.srs}.json" > "$work/merged.json"
  sing-box rule-set compile --output "$dest" "$work/merged.json"
  cp "$work/merged.json" "$tree/sing-box/source/${n%.srs}.json"
  echo "merged $n with its upstream"
done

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
  (cd "$tree" && find . -mindepth 2 -type f ! -path "./sing-box/geo*" ! -path "./v2ray/*" | sed "s#^\./##" | sort)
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

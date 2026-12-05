#!/usr/bin/env bash
# Build summary for the person who approves the signing gate (card releasepath, docs/research/release-path-review-2026-12-04.md).
# The `sign` job waits for the `app-release` reviewer BEFORE any of its steps run, so this is called from the `build` job,
# whose job summary is on the run page the reviewer opens. Pure formatting: no network, no secrets, no signing.
#   release-review.sh DIDLE_OUT [PREV_DIR]
# DIDLE_OUT holds MANIFEST.json, SHA256SUMS and the archives; PREV_DIR (optional) the previous published release's
# MANIFEST.json (and MANIFEST.json.sig, with PREV_SIG=ok|FAILED|unchecked in the environment). Context from the
# environment: TAG VERSION CHANNEL SEQ BOT_COMMIT FORK_REPO FORK_TAG FORK_COMMIT FORK_RUN WORKFLOW_REF WORKFLOW_SHA ACTOR.
set -eu
out=${1:?usage: release-review.sh DIDLE_OUT [PREV_DIR]}
prev=${2:-}
man=$out/MANIFEST.json
[ -f "$man" ] || { echo "no $man" >&2; exit 1; }

echo "## Review before you approve the signing gate"
echo
echo "Approving signs \`MANIFEST.json\` with the release key. The manifest holds the sha256 of every archive, so this is the list of exactly what clients will install and trust. Check each line against what you meant to release; if anything is unexpected, reject the deployment."
echo
echo "| | |"
echo "|---|---|"
echo "| tag | \`${TAG:-?}\` (version ${VERSION:-?}, seq ${SEQ:-?}, channel ${CHANNEL:-?}) |"
echo "| bot commit | \`${BOT_COMMIT:-?}\` |"
echo "| engine (fork) | ${FORK_REPO:-?} tag \`${FORK_TAG:-?}\` commit \`${FORK_COMMIT:-?}\` run ${FORK_RUN:-?} |"
echo "| workflow | \`${WORKFLOW_REF:-?}\` at \`${WORKFLOW_SHA:-?}\`, started by ${ACTOR:-?} |"
echo "| manifest sha256 | \`$(sha256sum "$man" | cut -d' ' -f1)\` |"
echo

echo "### Bundles"
echo
echo "| os/arch | file | size | unpacked | previous size | delta | sha256 |"
echo "|---|---|---:|---:|---:|---:|---|"
jq -r '.assets | sort_by(.os, .arch)[] | [.os + "/" + .arch, .name, .size, .unpacked_size, .sha256] | @tsv' "$man" |
while IFS=$'\t' read -r plat name size unp sha; do
  psize=""
  if [ -n "$prev" ] && [ -f "$prev/MANIFEST.json" ]; then
    psize=$(jq -r --arg p "$plat" '[.assets[] | select(.os + "/" + .arch == $p) | .size][0] // empty' "$prev/MANIFEST.json")
  fi
  if [ -n "$psize" ]; then
    delta=$(awk -v a="$size" -v b="$psize" 'BEGIN { printf "%+d (%+.1f%%)", a - b, (a - b) * 100 / b }')
  else
    delta="new platform or no previous release"
    psize="-"
  fi
  actual=-
  [ -f "$out/$name" ] && actual=$(sha256sum "$out/$name" | cut -d' ' -f1)
  note=""
  [ "$actual" = "$sha" ] || note=" **FILE DIFFERS FROM MANIFEST: $actual**"
  echo "| $plat | $name | $size | $unp | $psize | $delta | \`$sha\`$note |"
done
echo
echo "### Files and checksums"
echo '```'
cat "$out/SHA256SUMS" 2>/dev/null || echo "(no SHA256SUMS)"
echo '```'
echo
echo "### Manifest compared with the previous release"
echo
if [ -n "$prev" ] && [ -f "$prev/MANIFEST.json" ]; then
  echo "Previous manifest signature check: ${PREV_SIG:-unchecked}."
  echo '```diff'
  diff -u <(jq -S . "$prev/MANIFEST.json") <(jq -S . "$man") | tail -n +3 || true
  echo '```'
else
  echo "No previous published didle release was found (first release, or the lookup failed): there is nothing to compare."
fi
echo
echo "### Source offer and licences"
echo '```'
jq -r '"bot:    " + .source.bot, "engine: " + .source.d2d, "offer:  " + .source.offer, "notes:  " + .notes' "$man"
echo '```'

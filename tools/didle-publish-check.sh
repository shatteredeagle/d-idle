#!/usr/bin/env bash
# After the owner presses Publish: check that the GitHub release flag, release/release.json and the signed manifest agree.
#   didle-publish-check.sh TAG [--repo-dir DIR] [--json FILE]
# Compares three values for TAG (didle-vX.Y.Z): (1) `gh release view` isPrerelease, (2) the prerelease flag of release.json
# at the tag (derived by tools/didle-release-meta.sh: defaults true for rc, false for stable), (3) channel in the release
# asset MANIFEST.json (rc means prerelease). Exit 0 and one `ok:` line only when all three agree and the release is
# published (not a draft); exit 1 and the differing values otherwise.
# --repo-dir DIR: git checkout to read release.json from (default: this repo). --json FILE: use FILE instead of git show
# (tests). GH_BIN overrides the gh command (tests). Not on the tag-build path: run by hand after Publish.
# Test: tools/didle-publish-check_test.sh.
set -eu
die() { echo "didle-publish-check: $*" >&2; exit 1; }
here=$(cd "$(dirname "$0")" && pwd)
gh=${GH_BIN:-gh}
tag=${1:-}; repo=$here/..; jsonfile=""
shift || true
while [ $# -gt 0 ]; do
  case $1 in
    --repo-dir) [ $# -ge 2 ] || die "--repo-dir needs a value"; repo=$2; shift 2 ;;
    --json) [ $# -ge 2 ] || die "--json needs a value"; jsonfile=$2; shift 2 ;;
    *) die "unknown argument: $1" ;;
  esac
done
[ -n "$tag" ] || die "usage: didle-publish-check.sh TAG [--repo-dir DIR] [--json FILE]"
printf '%s' "$tag" | grep -Eq '^didle-v[0-9]+\.[0-9]+\.[0-9]+$' || die "tag must look like didle-vX.Y.Z"
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT

if [ -z "$jsonfile" ]; then
  git -C "$repo" show "$tag:release/release.json" > "$tmp/release.json" 2>/dev/null || die "cannot read release/release.json at $tag in $repo"
  jsonfile=$tmp/release.json
fi
meta=$("$here/didle-release-meta.sh" "$tag" "$jsonfile") || die "release.json at $tag is not valid for the tag"
want_pre=$(printf '%s\n' "$meta" | sed -n 's/^prerelease=//p')

view=$("$gh" release view "$tag" --json isPrerelease,isDraft) || die "gh release view $tag failed"
draft=$(printf '%s' "$view" | jq -r .isDraft)
gh_pre=$(printf '%s' "$view" | jq -r .isPrerelease)
[ "$draft" = false ] || die "$tag is still a draft: press Publish first"

"$gh" release download "$tag" -p MANIFEST.json -O - > "$tmp/manifest.json" || die "cannot download MANIFEST.json of $tag"
mchan=$(jq -r .channel "$tmp/manifest.json") || die "MANIFEST.json is not JSON"
case $mchan in stable) man_pre=false ;; rc) man_pre=true ;; *) die "manifest channel must be stable or rc, got: $mchan" ;; esac

if [ "$gh_pre" = "$want_pre" ] && [ "$want_pre" = "$man_pre" ]; then
  echo "ok: $tag isPrerelease=$gh_pre release.json prerelease=$want_pre manifest channel=$mchan"
  exit 0
fi
echo "didle-publish-check: MISMATCH for $tag" >&2
echo "  github isPrerelease:        $gh_pre" >&2
echo "  release.json prerelease:    $want_pre" >&2
echo "  manifest channel:           $mchan (prerelease $man_pre)" >&2
exit 1

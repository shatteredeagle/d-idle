#!/usr/bin/env bash
# Release metadata of a d.idle tag, derived from release/release.json (.github/workflows/didle-release.yml, jobs build and draft).
#   didle-release-meta.sh TAG [RELEASE_JSON] [--dry-run]
# Prints key=value lines: version, seq, channel, prerelease, min_from, data_schema. Fails when the tag is not didle-vX.Y.Z,
# when its version differs from release.json, when channel is not stable|rc, when `prerelease` is set but not a boolean, or
# when channel rc is paired with prerelease=false (an rc must never be a normal release).
# `prerelease` is optional: it defaults to false for stable and true for rc.
# --dry-run also prints the `gh release create` line the draft job would run (nothing is created).
# Test: tools/didle-release-meta_test.sh.
set -eu
die() { echo "didle-release-meta: $*" >&2; exit 1; }
tag=${1:-}; json=release/release.json; dry=false
shift || true
for a in "$@"; do case $a in --dry-run) dry=true ;; *) json=$a ;; esac; done
[ -n "$tag" ] || die "usage: didle-release-meta.sh TAG [RELEASE_JSON] [--dry-run]"
printf '%s' "$tag" | grep -Eq '^didle-v[0-9]+\.[0-9]+\.[0-9]+$' || die "tag must look like didle-vX.Y.Z"
[ -f "$json" ] || die "no $json"
version=${tag#didle-v}
[ "$(jq -r .version "$json")" = "$version" ] || die "release.json version differs from the tag"
channel=$(jq -r .channel "$json")
case $channel in stable|rc) ;; *) die "channel must be stable or rc, got: $channel" ;; esac
pre=$(jq -r 'if has("prerelease") then (.prerelease | if type=="boolean" then tostring else "bad" end) else "unset" end' "$json")
case $pre in
  unset) [ "$channel" = rc ] && pre=true || pre=false ;;
  true|false) ;;
  *) die "prerelease must be a JSON boolean" ;;
esac
[ "$channel" = rc ] && [ "$pre" = false ] && die "channel rc needs prerelease true"
echo "version=$version"
echo "seq=$(jq -r .seq "$json")"
echo "channel=$channel"
echo "prerelease=$pre"
echo "min_from=$(jq -r .min_updatable_from "$json")"
echo "data_schema=$(jq -r .data_schema "$json")"
if [ "$dry" = true ]; then
  flag=""; [ "$pre" = true ] && flag=" --prerelease"
  echo "would run: gh release create $tag <files> --verify-tag --draft$flag --title \"d.idle $version\""
fi

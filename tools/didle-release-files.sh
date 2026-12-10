#!/usr/bin/env bash
# The file set of a d.idle draft release (.github/workflows/didle-release.yml, jobs build and draft). Offline, no network.
#   didle-release-files.sh sums  DIR VERSION           write DIR/SHA256SUMS over the archives present and SOURCE.txt, MANIFEST.json
#   didle-release-files.sh check DIR VERSION MAC DMG   verify DIR is exactly the release set; print the file paths, one per line
# The set: Linux tar.gz, Windows zip, SOURCE.txt, MANIFEST.json, MANIFEST.json.sig, SHA256SUMS (6 files); plus the macOS
# arm64 tar.gz when MAC=true (7); plus the notarized installer d.idle-VERSION.dmg when DMG=true (8, needs MAC=true).
# The dmg is a download only: it is in SHA256SUMS, never in MANIFEST.json (the updater ships the tar.gz).
# Test: tools/didle-release-files_test.sh.
set -eu
die() { echo "didle-release-files: $*" >&2; exit 1; }
mode=${1:-}
dir=${2:-}
ver=${3:-}
[ -n "$dir" ] && [ -n "$ver" ] || die "usage: didle-release-files.sh sums DIR VERSION | check DIR VERSION MAC DMG"
[ -d "$dir" ] || die "no folder $dir"
lin="didle-$ver-linux-x86_64.tar.gz"
win="didle-$ver-windows-x86_64.zip"
mac="didle-$ver-darwin-arm64.tar.gz"
dmg="d.idle-$ver.dmg"

case "$mode" in
  sums)
    sums="$lin $win"
    [ -f "$dir/$mac" ] && sums="$sums $mac"
    if [ -f "$dir/$dmg" ]; then
      [ -f "$dir/$mac" ] || die "$dmg without $mac: the dmg is only built with the macOS archive"
      sums="$sums $dmg"
    fi
    # shellcheck disable=SC2086
    ( cd "$dir" && sha256sum $sums SOURCE.txt MANIFEST.json > SHA256SUMS )
    ;;
  check)
    want_mac=${4:-}
    want_dmg=${5:-}
    [ "$want_dmg" != true ] || [ "$want_mac" = true ] || die "DMG=true needs MAC=true"
    summed="$lin $win"
    expect=6
    if [ "$want_mac" = true ]; then summed="$summed $mac"; expect=7; fi
    if [ "$want_dmg" = true ]; then summed="$summed $dmg"; expect=8; fi
    summed="$summed SOURCE.txt MANIFEST.json"
    want="$summed MANIFEST.json.sig SHA256SUMS"
    for f in $want; do
      [ -f "$dir/$f" ] || die "missing release file $dir/$f"
    done
    n=$(find "$dir" -mindepth 1 -maxdepth 1 | wc -l | tr -d ' ')
    if [ "$n" != "$expect" ]; then
      find "$dir" -mindepth 1 -maxdepth 1 >&2
      die "$dir holds $n top-level entries, expected $expect"
    fi
    # SHA256SUMS names exactly the summed files (no more, no fewer) and every line matches its file
    got=$(sed -n 's/^[0-9a-f]\{64\}  \*\{0,1\}//p' "$dir/SHA256SUMS" | sort)
    exp=$(printf '%s\n' $summed | sort)
    [ "$(wc -l < "$dir/SHA256SUMS" | tr -d ' ')" = "$(printf '%s\n' "$exp" | wc -l | tr -d ' ')" ] || die "SHA256SUMS has lines that are not 'sha256  name'"
    [ "$got" = "$exp" ] || die "SHA256SUMS lists: $(echo $got); expected: $(echo $exp)"
    ( cd "$dir" && sha256sum --quiet -c SHA256SUMS ) || die "a SHA256SUMS line does not match its file"
    for f in $want; do echo "$dir/$f"; done
    ;;
  *) die "unknown mode '$mode' (sums or check)" ;;
esac

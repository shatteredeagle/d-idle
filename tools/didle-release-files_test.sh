#!/usr/bin/env bash
# Offline test of tools/didle-release-files.sh: the 6/7/8-file draft sets and the SHA256SUMS rules, on fixture files.
set -u
cd "$(dirname "$0")/.."
s=tools/didle-release-files.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
ok()  { if "$@" >"$tmp/out" 2>"$tmp/err"; then :; else echo "FAIL (want ok): $*"; cat "$tmp/err"; fail=1; fi; }
bad() { if "$@" >"$tmp/out" 2>"$tmp/err"; then echo "FAIL (want error): $*"; fail=1; fi; }
V=9.8.7
# mk DIR [mac] [dmg]: the build job's output plus the sign job's .sig
mk() {
  d=$1; shift
  rm -rf "$d"; mkdir -p "$d"
  echo l > "$d/didle-$V-linux-x86_64.tar.gz"; echo w > "$d/didle-$V-windows-x86_64.zip"
  echo s > "$d/SOURCE.txt"; echo '{}' > "$d/MANIFEST.json"
  for x in "$@"; do
    case $x in mac) echo m > "$d/didle-$V-darwin-arm64.tar.gz" ;; dmg) echo g > "$d/d.idle-$V.dmg" ;; esac
  done
  bash $s sums "$d" "$V" || return 1
  echo sig > "$d/MANIFEST.json.sig"
}

# no Mac: exactly the six files, SHA256SUMS over 4 names (unchanged from before the dmg)
mk "$tmp/a"
ok bash $s check "$tmp/a" "$V" "" ""
[ "$(wc -l < "$tmp/out")" = 6 ] || { echo "FAIL: no-Mac set is not 6 files"; fail=1; }
[ "$(wc -l < "$tmp/a/SHA256SUMS")" = 4 ] || { echo "FAIL: no-Mac SHA256SUMS is not 4 lines"; fail=1; }
ok bash $s check "$tmp/a" "$V" false false
bad bash $s check "$tmp/a" "$V" true false

# Mac archive only (mac-sign off): seven
mk "$tmp/b" mac
ok bash $s check "$tmp/b" "$V" true false
[ "$(wc -l < "$tmp/out")" = 7 ] || { echo "FAIL: Mac set is not 7 files"; fail=1; }
bad bash $s check "$tmp/b" "$V" false false
bad bash $s check "$tmp/b" "$V" true true

# Mac archive and notarized dmg: eight, the dmg summed
mk "$tmp/c" mac dmg
ok bash $s check "$tmp/c" "$V" true true
[ "$(wc -l < "$tmp/out")" = 8 ] || { echo "FAIL: Mac+dmg set is not 8 files"; fail=1; }
grep -q "  d.idle-$V.dmg\$" "$tmp/c/SHA256SUMS" || { echo "FAIL: dmg not in SHA256SUMS"; fail=1; }
bad bash $s check "$tmp/c" "$V" true false
bad bash $s check "$tmp/c" "$V" false true

# dmg without the Mac archive is refused at sums time
rm -rf "$tmp/d"; mkdir -p "$tmp/d"
echo l > "$tmp/d/didle-$V-linux-x86_64.tar.gz"; echo w > "$tmp/d/didle-$V-windows-x86_64.zip"
echo s > "$tmp/d/SOURCE.txt"; echo '{}' > "$tmp/d/MANIFEST.json"; echo g > "$tmp/d/d.idle-$V.dmg"
bad bash $s sums "$tmp/d" "$V"

# dmg changed after the sums: checksum mismatch
mk "$tmp/e" mac dmg
echo changed > "$tmp/e/d.idle-$V.dmg"
bad bash $s check "$tmp/e" "$V" true true

# dmg with the wrong name (other version): missing file and stray entry
mk "$tmp/f" mac
echo g > "$tmp/f/d.idle-0.0.1.dmg"
bad bash $s check "$tmp/f" "$V" true true
bad bash $s check "$tmp/f" "$V" true false

# dmg present on disk but left out of SHA256SUMS
mk "$tmp/g" mac
echo g > "$tmp/g/d.idle-$V.dmg"
bad bash $s check "$tmp/g" "$V" true true

# a stray subfolder counts as an entry
mk "$tmp/h"
mkdir "$tmp/h/extra"
bad bash $s check "$tmp/h" "$V" false false

if [ $fail = 0 ]; then echo "didle-release-files_test: ok"; fi
exit $fail

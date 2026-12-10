#!/usr/bin/env bash
# Dry-run test of tools/macsign.sh (no Mac, no keychain, no network).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
b="$t/didle-1.2.3"; mkdir -p "$b/bin" "$b/d2d/lib"
macho() { printf '\317\372\355\376\014\000\000\001\000\000\000\000\002\000\000\000' > "$1"; head -c 64 /dev/zero >> "$1"; }
macho "$b/didle"; macho "$b/bin/d2bot"; macho "$b/d2d/d2d"; macho "$b/d2d/lib/libSDL3.0.dylib"; echo text > "$b/VERSION"
file -b "$b/didle" | grep -q Mach-O || { echo "macsign_test: skipped (file(1) does not know Mach-O here)"; exit 0; }

env -u MACSIGN_IDENTITY "$here/macsign.sh" --dry-run "$b" >/dev/null 2>&1 && fail "missing identity accepted"
MACSIGN_IDENTITY=- "$here/macsign.sh" --dry-run "$b" >/dev/null 2>&1 && fail "ad hoc identity accepted"
MACSIGN_IDENTITY="Apple Development: x (ABC)" "$here/macsign.sh" --dry-run "$b" >/dev/null 2>&1 && fail "Apple Development accepted"
MACSIGN_IDENTITY="Developer ID Application: T (ABC)" "$here/macsign.sh" --dry-run --notarize "$b" >/dev/null 2>&1 && fail "notarize without profile accepted"
CI=true "$here/macsign.sh" --dry-run --adhoc-test "$b" >/dev/null 2>&1 && fail "adhoc-test accepted in CI"
"$here/macsign.sh" --dry-run --adhoc-test --notarize "$b" >/dev/null 2>&1 && fail "adhoc-test notarize accepted"

o=$(MACSIGN_IDENTITY="Developer ID Application: T (ABC)" MACSIGN_NOTARY_PROFILE=p "$here/macsign.sh" --dry-run --notarize --dmg --tar "$t/x.tar.gz" "$b") || fail "dry-run"
case $o in *"codesign --force --options runtime --timestamp --sign Developer ID Application: T (ABC) $b/d2d/lib/libSDL3.0.dylib"*) ;; *) fail "no dylib sign line: $o" ;; esac
case $o in *"--sign Developer ID Application: T (ABC) $b/d2d/d2d"*) ;; *) fail "no d2d sign line" ;; esac
# inside-out: the dylib line comes before the d2d line
dl=$(printf '%s\n' "$o" | grep -n 'sign.*libSDL3' | head -1 | cut -d: -f1); el=$(printf '%s\n' "$o" | grep -n 'sign.*d2d/d2d$' | head -1 | cut -d: -f1)
[ "$dl" -lt "$el" ] || fail "dylib not signed before executables"
case $o in *"codesign --verify --strict"*"spctl -a -vvv -t exec"*"ditto -c -k --keepParent"*"notarytool submit"*"notarytool log"*"stapler staple"*"tar -czf"*) ;; *) fail "step order: $o" ;; esac
case $o in *"VERSION"*"sign"*) fail "a text file was signed" ;; esac
a=$("$here/macsign.sh" --dry-run --adhoc-test "$b") || fail "adhoc dry-run"
case $a in *"--timestamp=none --sign - "*) ;; *) fail "adhoc line: $a" ;; esac
case $a in *"--options runtime"*) fail "adhoc used the hardened runtime" ;; esac
echo "macsign_test: ok"

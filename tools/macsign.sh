#!/usr/bin/env bash
# Sign (and optionally notarize) a d.idle macOS bundle folder. Runs on a Mac. Design: docs/research/macos-signing-2026-12-04.md.
#
#   MACSIGN_IDENTITY=<name or hash of a "Developer ID Application" identity> \
#   MACSIGN_NOTARY_PROFILE=<keychain profile made once with `xcrun notarytool store-credentials`> \
#     tools/macsign.sh [--dry-run] [--sign-only] [--notarize] [--dmg] [--tar OUT.tar.gz] [--out DIR] [--entitlements FILE] BUNDLE_DIR
#
# Signs in place: pass a COPY. Never reads, prints or exports a certificate, key or password; the identity is only a name
# in the keychain and the notary credentials live in the keychain profile. Bash 3.2 compatible (macOS /bin/bash).
set -eu

here=$(cd "$(dirname "$0")" && pwd)
dry=0 notarize=0 dmg=0 adhoc=0 signonly=0 tarout="" out="" ent="$here/../release/macos/entitlements.plist" bundle=""

usage() { sed -n 2,9p "$0" | sed 's/^# \{0,1\}//'; exit "${1:-2}"; }
die() { echo "macsign: $*" >&2; exit 1; }

while [ $# -gt 0 ]; do
  case $1 in
    --dry-run) dry=1 ;;
    --notarize) notarize=1 ;;
    --dmg) dmg=1 ;;
    --sign-only) signonly=1 ;;   # sign and verify the Mach-O files, nothing else (tools/macapp.sh signs the app around them)
    --adhoc-test) adhoc=1 ;;   # testing the mechanics only: signs with "-", no timestamp, no runtime, refuses in CI
    --tar) shift; tarout=${1:?--tar needs a file} ;;
    --out) shift; out=${1:?--out needs a directory} ;;
    --entitlements) shift; ent=${1:?--entitlements needs a file} ;;
    -h|--help) usage 0 ;;
    -*) usage ;;
    *) [ -z "$bundle" ] || usage; bundle=$1 ;;
  esac
  shift
done
[ -n "$bundle" ] || usage
[ -d "$bundle" ] || die "$bundle is not a folder"
bundle=$(cd "$bundle" && pwd)
name=$(basename "$bundle")
[ -n "$out" ] || out="$(dirname "$bundle")/$name-signed-out"

if [ "$adhoc" = 1 ]; then
  [ -z "${CI:-}${GITHUB_ACTIONS:-}" ] || die "--adhoc-test is for local mechanics tests and refuses in CI"
  [ "$notarize" = 0 ] && [ "$dmg" = 0 ] || die "--adhoc-test cannot notarize or build a dmg"
  ident=-
else
  ident=${MACSIGN_IDENTITY:-}
  [ -n "$ident" ] || die "MACSIGN_IDENTITY is not set (name or hash of the Developer ID Application identity)"
  [ "$ident" != "-" ] || die "the ad hoc identity '-' is refused: it cannot be notarized"
  case $ident in "Apple Development"*) die "an Apple Development identity cannot sign a release: use Developer ID Application" ;; esac
  if [ "$notarize" = 1 ] || [ "$dmg" = 1 ]; then
    [ -n "${MACSIGN_NOTARY_PROFILE:-}" ] || die "MACSIGN_NOTARY_PROFILE is not set (keychain profile from notarytool store-credentials)"
  fi
fi

run() { echo "+ $*"; [ "$dry" = 1 ] || "$@"; }

# Mach-O files: dylibs first, then everything else (a signature seals the libraries it links by cdhash only at run time,
# but signing leaves first keeps `codesign --verify` on the executables meaningful and matches Apple's inside-out rule).
dylibs=() execs=()
while IFS= read -r f; do
  if file -b "$f" | grep -q 'Mach-O'; then
    case $f in *.dylib|*.so) dylibs+=("$f") ;; *) execs+=("$f") ;; esac
  fi
done < <(find "$bundle" -type f | LC_ALL=C sort)
[ $((${#dylibs[@]} + ${#execs[@]})) -gt 0 ] || die "no Mach-O file under $bundle"
echo "macsign: ${#dylibs[@]} dylib(s), ${#execs[@]} executable(s) under $bundle"

if [ "$adhoc" = 1 ]; then
  copts=(--force --timestamp=none --sign -)
else
  copts=(--force --options runtime --timestamp --sign "$ident")
fi

# Entitlements are passed only when the plist has an active key (the shipped one has none: see its comment).
entargs=()
if [ -f "$ent" ] && sed -e '/<!--/,/-->/d' "$ent" | grep -q '<key>'; then entargs=(--entitlements "$ent"); fi

# bash 3.2 + set -u: an empty array expands as unbound, so guard with ${a[@]+...}
for f in ${dylibs[@]+"${dylibs[@]}"}; do run codesign "${copts[@]}" "$f"; done
for f in ${execs[@]+"${execs[@]}"}; do run codesign "${copts[@]}" ${entargs[@]+"${entargs[@]}"} "$f"; done

# A plain folder is not a code bundle, so `codesign --verify --deep` on the folder itself does not apply (U on the Mac:
# the test run says); every Mach-O is verified on its own, strictly.
for f in ${dylibs[@]+"${dylibs[@]}"} ${execs[@]+"${execs[@]}"}; do run codesign --verify --strict --verbose=2 "$f"; done
if [ "$adhoc" = 0 ]; then
  for f in ${execs[@]+"${execs[@]}"}; do
    run codesign --display --verbose=2 "$f" 2>&1 | grep -E 'flags=|Timestamp|TeamIdentifier|Authority=Developer' || true
  done
fi

if [ "$signonly" = 1 ]; then echo "macsign: signed (sign-only)"; exit 0; fi

# spctl on a bare, not yet notarized Mach-O says "rejected": informational until the ticket exists.
spctl_check() { for f in ${execs[@]+"${execs[@]}"}; do run spctl -a -vvv -t exec "$f" || echo "macsign: spctl rejected $f ($1)"; done; }
spctl_check "expected before notarization"

run mkdir -p "$out"
zip="$out/$name.zip"
# notarytool takes .zip, .dmg or .pkg, never .tar.gz. ditto keeps modes, symlinks and signatures; --keepParent keeps the folder.
run ditto -c -k --keepParent "$bundle" "$zip"

notarize_file() {
  # $1 file; prints the log and fails when the status is not Accepted
  if [ "$dry" = 1 ]; then
    echo "+ xcrun notarytool submit $1 --keychain-profile \$MACSIGN_NOTARY_PROFILE --wait"
    echo "+ (on failure) xcrun notarytool log <submission id> --keychain-profile \$MACSIGN_NOTARY_PROFILE"
    return 0
  fi
  log=$(mktemp)
  xcrun notarytool submit "$1" --keychain-profile "$MACSIGN_NOTARY_PROFILE" --wait 2>&1 | tee "$log" || true
  id=$(sed -n 's/^ *id: *//p' "$log" | head -n 1)
  if grep -q 'status: Accepted' "$log"; then rm -f "$log"; return 0; fi
  [ -z "$id" ] || xcrun notarytool log "$id" --keychain-profile "$MACSIGN_NOTARY_PROFILE" || true
  rm -f "$log"
  die "notarization of $1 was not accepted (log above)"
}

if [ "$notarize" = 1 ]; then
  notarize_file "$zip"
  # A bare Mach-O cannot carry a stapled ticket; Gatekeeper finds the ticket online by the code directory hash.
  spctl_check "after notarization: should now be accepted (source=Notarized Developer ID)"
fi

if [ "$dmg" = 1 ]; then
  d="$out/$name.dmg"
  run hdiutil create -volname "$name" -srcfolder "$bundle" -ov -format UDZO "$d"
  run codesign --force --timestamp --sign "$ident" "$d"
  notarize_file "$d"
  run xcrun stapler staple "$d"
  run xcrun stapler validate "$d"
  run spctl -a -vvv -t open --context context:primary-signature "$d"
fi

if [ -n "$tarout" ]; then
  # The self-updater asset (internal/didleupdate takes .tar.gz for darwin): the SIGNED folder, so the notarized hashes match.
  # COPYFILE_DISABLE keeps ._ AppleDouble files out. The manifest must be built from THIS file (sha256, size).
  echo "+ COPYFILE_DISABLE=1 tar -czf $tarout -C $(dirname "$bundle") $name"
  [ "$dry" = 1 ] || COPYFILE_DISABLE=1 tar -czf "$tarout" -C "$(dirname "$bundle")" "$name"
fi
echo "macsign: done (dry-run=$dry, adhoc-test=$adhoc, notarize=$notarize, dmg=$dmg)"

#!/usr/bin/env bash
# Tests of tools/updatedrill-evidence.sh with sample pasted outputs: good, missing rollback, shasum mismatch, token line, empty.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
U=/Us""ers; H1=1111111111111111111111111111111111111111; H2=2222222222222222222222222222222222222222; H3=3333333333333333333333333333333333333333

# sample VARIANT: writes $tmp/VARIANT.txt
sample() {
  v=$1; f=$tmp/$v.txt
  hb="$H1  $U/someone/Library/Application Support/d.idle/bundle/data/save/Hero.d2s
$H2  $U/someone/Library/Application Support/d.idle/bundle/data/instances/main/active-char
$H3  $U/someone/Library/Application Support/d.idle/bundle/data/didle.json"
  ha=$hb; hr=$hb
  [ "$v" != mismatch ] || ha=$(printf '%s\n' "$hb" | sed "1s/^$H1/4444444444444444444444444444444444444444/")
  {
    echo "@@ platform"; echo "Darwin 25.1.0 arm64"
    echo "@@ version-before"; echo "didle 0.1.5"
    echo "@@ channel"; echo '  "update_channel": "rc",'
    echo "@@ shasum-before"; echo "$hb"
    echo "@@ check"; echo "Update 0.1.6 is available: run didle --update"
    echo "@@ update"; echo "downloading didle-0.1.6-darwin-arm64.tar.gz"; echo "signature verified, sha256 verified"; echo "installed 0.1.6"
    [ "$v" != token ] || echo "dashboard: http://127.0.0.1:8080/?token=abcdef0123456789"
    echo "@@ version-after-update"; echo "didle 0.1.6"
    echo "@@ shasum-after-update"; echo "$ha"
    if [ "$v" != norollback ]; then echo "@@ rollback"; echo "rolled back to 0.1.5"; fi
    echo "@@ version-after-rollback"; if [ "$v" = norollback ]; then echo "didle 0.1.6"; else echo "didle 0.1.5"; fi
    echo "@@ shasum-after-rollback"; echo "$hr"
  } > "$f"
}
run() { sample "$1"; mkdir -p "$tmp/o$1"; "$here/updatedrill-evidence.sh" "$tmp/$1.txt" --host macos --date 2026-12-11 --out-dir "$tmp/o$1" > "$tmp/$1.out" 2>&1 && echo 0 || echo $?; }
doc() { echo "$tmp/o$1/update-drill-real-2026-12-11-macos.md"; }

r=$(run good); [ "$r" = 0 ] || fail "good: want exit 0, got $r: $(cat "$tmp/good.out")"
grep -q '^GATE G5: MET' "$(doc good)" || fail "good: no MET line"
grep -q '@@ shasum-before' "$(doc good)" || fail "good: raw paste not embedded"
grep -q "$U/someone" "$(doc good)" && fail "good: home path leaked"

r=$(run norollback); [ "$r" != 0 ] || fail "norollback: want nonzero"
grep -q '^GATE G5: PARTIAL' "$(doc norollback)" || fail "norollback: no PARTIAL"
grep -q 'rollback output present' "$(doc norollback)" || fail "norollback: miss not listed"
grep -q 'GATE G5: MET' "$(doc norollback)" && fail "norollback: MET written"

r=$(run mismatch); [ "$r" != 0 ] || fail "mismatch: want nonzero"
grep -q '^GATE G5: PARTIAL' "$(doc mismatch)" || fail "mismatch: no PARTIAL"
grep -q 'shasum after update equals before' "$(doc mismatch)" || fail "mismatch: miss not listed"

r=$(run token); [ "$r" = 0 ] || fail "token: line is redacted, drill still MET (got $r)"
grep -q 'token=' "$(doc token)" && fail "token: login token leaked"
grep -q 'login token removed' "$(doc token)" || fail "token: no redaction marker"

printf 'nothing useful\n' > "$tmp/empty.txt"; mkdir "$tmp/oempty"
"$here/updatedrill-evidence.sh" "$tmp/empty.txt" --date 2026-12-11 --out-dir "$tmp/oempty" >/dev/null 2>&1 && fail "empty: want nonzero"
grep -q '^GATE G5: PARTIAL' "$tmp/oempty/update-drill-real-2026-12-11-macos.md" || fail "empty: no PARTIAL"
"$here/updatedrill-evidence.sh" "$tmp/nonexistent" >/dev/null 2>&1 && fail "missing file: want nonzero"
echo "updatedrill-evidence_test: all pass"

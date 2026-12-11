#!/usr/bin/env bash
# Self-test of tools/updatedrill.sh: a fake `didle` that talks to the drill's loopback mirror, no real bundle, no network,
# no game. A good fake must PASS; fakes that wipe the hero, move active-char or break rollback must FAIL.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/pk/didle-0.1.5-linux-x86_64" "$tmp/assets"
echo 0.1.5 > "$tmp/pk/didle-0.1.5-linux-x86_64/VERSION"
cat > "$tmp/pk/didle-0.1.5-linux-x86_64/didle" <<'F'
#!/bin/sh
b=$(cd "$(dirname "$0")" && pwd)
latest() { curl -sf "$DIDLE_UPDATE_BASE/repos/x/releases" | sed -n 's/.*"tag_name": *"[a-z-]*v\([0-9.]*\)".*/\1/p'; }
case $1 in
  --version) echo "didle $(cat "$b/VERSION")" ;;
  --update)
    n=$(latest); [ -n "$n" ] || { echo "no release"; exit 1; }
    if [ "$2" = --check ]; then echo "Update $n is available: run didle --update"; exit 0; fi
    read -r a; [ "$a" = y ] || exit 0
    mkdir -p "$b/.upd"; cp "$b/VERSION" "$b/.upd/VERSION.prev"; echo "$n" > "$b/.upd/staged"
    case ${FAKE:-} in
      wipe) rm -rf "$b/data/instances" ;;
      move) for f in "$b"/data/instances/*/active-char; do echo Other > "$f"; done ;;
      touch) echo x >> "$b/data/save/Drillhero.d2s" ;;
    esac
    echo "installed $n" ;;
  --console) # the next real start applies a staged update (startupApply)
    if [ -f "$b/.upd/staged" ] && [ "${FAKE:-}" != noapply ]; then mv "$b/.upd/staged" "$b/VERSION"; fi
    exit 0 ;;
  --rollback) [ "${FAKE:-}" = norollback ] || cp "$b/.upd/VERSION.prev" "$b/VERSION" ;;
esac
F
chmod +x "$tmp/pk/didle-0.1.5-linux-x86_64/didle"
tar czf "$tmp/old.tar.gz" -C "$tmp/pk" didle-0.1.5-linux-x86_64
echo archive > "$tmp/assets/didle-0.1.6-linux-x86_64.tar.gz"
run() { FAKE=${1:-} "$here/updatedrill.sh" --old "$tmp/old.tar.gz" --assets "$tmp/assets" --new-version 0.1.6 --timeout 20 2>&1; }

r=$(run) || fail "good fake: want exit 0: $r"
case $r in *"ALL PASS"*) ;; *) fail "good fake: no ALL PASS: $r" ;; esac
for m in wipe move touch norollback noapply; do
  rc=0; r=$(run $m) || rc=$?
  [ "$rc" = 1 ] || fail "$m: want exit 1, got $rc: $r"
  case $r in *"FAIL "*) ;; *) fail "$m: no FAIL line: $r" ;; esac
done
r=$(run wipe) || true; case $r in *"FAIL 4"*|*"FAIL 5"*) ;; *) fail "wipe not caught by 4 or 5: $r" ;; esac
r=$(run norollback) || true; case $r in *"FAIL 6 "*) ;; *) fail "norollback not caught by 6: $r" ;; esac
r=$(run noapply) || true; case $r in *"FAIL 3 "*) ;; *) fail "staged-only update not caught by 3: $r" ;; esac
# the old bundle being already the new version is a FAIL (nothing to drill)
rc=0; r=$("$here/updatedrill.sh" --old "$tmp/old.tar.gz" --assets "$tmp/assets" --new-version 0.1.5 --timeout 20 --start-timeout 5 2>&1) || rc=$?
[ "$rc" = 1 ] || fail "same version: want exit 1, got $rc"
# usage
rc=0; "$here/updatedrill.sh" >/dev/null 2>&1 || rc=$?; [ "$rc" = 2 ] || fail "no args: want exit 2, got $rc"
echo "updatedrill_test: ok"

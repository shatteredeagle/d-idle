#!/bin/sh
# Offline test of d2dbin.sh (card d2dbin): override, symlink, missing file is an ERROR.
h=$(cd "$(dirname "$0")" && pwd); t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
printf '#!/bin/sh\n' > "$t/real"; chmod +x "$t/real"; ln -s real "$t/cur"
[ "$(D2D_CURRENT=$t/cur "$h/d2dbin.sh")" = "$t/cur" ] || { echo FAIL symlink; exit 1; }
[ "$(D2D_LAB_BIN=$t/real D2D_CURRENT=/nonexist "$h/d2dbin.sh")" = "$t/real" ] || { echo FAIL override; exit 1; }
e=$(D2D_CURRENT=$t/gone "$h/d2dbin.sh" 2>&1) && { echo FAIL missing-ok; exit 1; }
case $e in *ERROR*"$t/gone"*) ;; *) echo "FAIL message: $e"; exit 1;; esac
ln -sfn nowhere "$t/cur"; D2D_CURRENT=$t/cur "$h/d2dbin.sh" >/dev/null 2>&1 && { echo FAIL dangling; exit 1; }
echo PASS

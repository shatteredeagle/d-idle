#!/usr/bin/env bash
# Dry-run test of tools/macdeploy.sh and tools/macsoak.sh (no ssh, no Mac needed).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }

o=$("$here/macdeploy.sh" --dry-run --host tester@testhost didle-1.2.3-darwin-arm64.tar.gz) || fail "deploy dry-run"
case $o in *"scp -p didle-1.2.3-darwin-arm64.tar.gz tester@testhost:/tmp/"*) ;; *) fail "no scp line: $o" ;; esac
case $o in *"com.apple.quarantine"*"didle-1.2.3"*) ;; *) fail "no xattr line" ;; esac
case $o in *"didle status"*) ;; *) fail "no next steps" ;; esac
DEPLOY_HOST=tester@testhost "$here/macdeploy.sh" --dry-run didle-1.2.3-darwin-arm64.tar.gz >/dev/null || fail "env host"
"$here/macdeploy.sh" --dry-run didle-1.2.3-darwin-arm64.tar.gz 2>/dev/null && fail "missing host accepted"
"$here/macdeploy.sh" --dry-run --host 'a;b' x-darwin-arm64.tar.gz 2>/dev/null && fail "bad host accepted"
"$here/macdeploy.sh" --dry-run --host me@mac foo.tar.gz 2>/dev/null && fail "bad file name accepted"

s=$("$here/macsoak.sh" --dry-run --bundle /b/didle-1.2.3 --game /g --name Soaka --class Sorceress --hours 1 --out /tmp/x) || fail "soak dry-run"
case $s in *"sample 6 times"*) ;; *) fail "sample count: $s" ;; esac
"$here/macsoak.sh" --dry-run --bundle /b 2>/dev/null && fail "soak missing args accepted"
echo "macdeploy_test: ok"

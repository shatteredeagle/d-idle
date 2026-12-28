#!/usr/bin/env bash
# Offline test of tools/didle-publish-check.sh with a fake gh (GH_BIN) and --json.
set -u
cd "$(dirname "$0")/.."
s=tools/didle-publish-check.sh
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
fail=0
cat > "$tmp/gh" <<'GH'
#!/usr/bin/env bash
# fake gh: FAKE_PRE, FAKE_DRAFT, FAKE_CHAN
case "$1 $2" in
  "release view") printf '{"isDraft":%s,"isPrerelease":%s}\n' "$FAKE_DRAFT" "$FAKE_PRE" ;;
  "release download") printf '{"channel":"%s","version":"x"}\n' "$FAKE_CHAN" ;;
  *) exit 2 ;;
esac
GH
chmod +x "$tmp/gh"
export GH_BIN=$tmp/gh
mk() { printf '{"version":"%s","seq":7,"channel":"%s"%s,"min_updatable_from":"0.1.0","data_schema":1}\n' "$1" "$2" "${3:-}" > "$tmp/r.json"; }
run() { FAKE_DRAFT=$1 FAKE_PRE=$2 FAKE_CHAN=$3; shift 3; export FAKE_DRAFT FAKE_PRE FAKE_CHAN; bash $s "$@" >"$tmp/out" 2>"$tmp/err"; }
ok()  { run "$@" || { echo "FAIL (want ok): $*"; cat "$tmp/err"; fail=1; }; grep -q '^ok:' "$tmp/out" || { echo "FAIL: no ok line"; fail=1; }; }
bad() { run "$@" && { echo "FAIL (want error): $*"; fail=1; }; return 0; }
errhas() { grep -q -e "$1" "$tmp/err" || { echo "FAIL: stderr lacks: $1"; cat "$tmp/err"; fail=1; }; }

mk 0.1.6 stable
ok false false stable didle-v0.1.6 --json "$tmp/r.json"
mk 0.1.7 rc
ok false true rc didle-v0.1.7 --json "$tmp/r.json"
# the 0.1.10 shape: published as a normal release, release.json and manifest say rc
mk 0.1.10 rc ',"prerelease":true'
bad false false rc didle-v0.1.10 --json "$tmp/r.json"
errhas 'github isPrerelease:  *false'; errhas 'release.json prerelease:  *true'; errhas 'manifest channel:  *rc'
# manifest stable but release.json rc
mk 0.1.7 rc
bad false true stable didle-v0.1.7 --json "$tmp/r.json"; errhas 'manifest channel:  *stable'
# draft
mk 0.1.6 stable
bad true false stable didle-v0.1.6 --json "$tmp/r.json"; errhas 'still a draft'
# bad tags and arguments
bad false false stable v0.1.6 --json "$tmp/r.json"
bad false false stable didle-v0.1.6-rc1 --json "$tmp/r.json"
bad false false stable didle-v0.1.7 --json "$tmp/r.json"
bad false false stable
bad false false stable didle-v0.1.6 --bogus
bad false false stable didle-v9.9.9 --repo-dir .
[ "$fail" = 0 ] && echo "didle-publish-check_test: ok"
exit $fail

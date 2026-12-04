#!/usr/bin/env bash
# Copy a didle macOS arm64 bundle tarball to a Mac over ssh and unpack it (card macdeploy).
#   DEPLOY_HOST=user@host tools/macdeploy.sh [--dry-run] didle-X.Y.Z-darwin-arm64.tar.gz
#   tools/macdeploy.sh [--dry-run] --host user@host didle-X.Y.Z-darwin-arm64.tar.gz
# Needs Remote Login (ssh) on the Mac and key or password login for that user. Never sends game files.
# Unpacks to ~/didle-<version>/ on the Mac, removes the quarantine attribute, and prints the manual next steps.
set -eu

dry=0
host=${DEPLOY_HOST:-}
tarball=""
while [ $# -gt 0 ]; do
  case $1 in
    --dry-run) dry=1 ;;
    --host) shift; host=${1:-} ;;
    -h|--help) sed -n '2,6p' "$0"; exit 0 ;;
    -*) echo "macdeploy: unknown option $1" >&2; exit 2 ;;
    *) tarball=$1 ;;
  esac
  shift
done

[ -n "$host" ] || { echo "macdeploy: set DEPLOY_HOST=user@host or pass --host user@host" >&2; exit 2; }
[ -n "$tarball" ] || { echo "macdeploy: give the didle-X.Y.Z-darwin-arm64.tar.gz path" >&2; exit 2; }
case $host in *[!A-Za-z0-9@._:-]*) echo "macdeploy: odd characters in the host" >&2; exit 2 ;; esac

base=$(basename "$tarball")
case $base in
  didle-*-darwin-arm64.tar.gz) ;;
  *) echo "macdeploy: $base is not a didle-<version>-darwin-arm64.tar.gz" >&2; exit 2 ;;
esac
ver=${base#didle-}
ver=${ver%-darwin-arm64.tar.gz}
case $ver in *[!0-9A-Za-z.-]*|"") echo "macdeploy: bad version in the file name" >&2; exit 2 ;; esac

run() {
  if [ "$dry" = 1 ]; then printf 'would run:'; printf ' %q' "$@"; printf '\n'; else "$@"; fi
}

if [ "$dry" = 0 ]; then
  [ -f "$tarball" ] || { echo "macdeploy: $tarball not found" >&2; exit 2; }
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$tarball"; else shasum -a 256 "$tarball"; fi
fi

dest="didle-$ver"
run scp -p "$tarball" "$host:/tmp/$base"
# one remote script; $dest and $base are fixed above, nothing here comes from the Mac
remote="set -eu; cd \"\$HOME\"; if [ -e $dest ]; then echo 'remote: ~/$dest exists; move it away first' >&2; exit 3; fi; \
tar xzf /tmp/$base; [ -x $dest/didle ] || { echo 'remote: no ~/$dest/didle after unpack' >&2; exit 4; }; \
xattr -dr com.apple.quarantine $dest 2>/dev/null || true; rm -f /tmp/$base; \
uname -sm; sw_vers -productVersion; $dest/didle --version | head -n 1"
run ssh "$host" "$remote"

cat <<NEXT

Next steps, by hand on the Mac (the bundle is ad hoc signed, not notarized):
  1. If macOS says the app cannot be opened (Gatekeeper): in Terminal run
       xattr -dr com.apple.quarantine ~/$dest
     (already done by this script; needed again only if you copy the folder in with a browser or AirDrop).
  2. Put the Diablo II 1.14d game folder on the Mac (not part of the bundle), e.g. ~/Games/Diablo II.
  3. First run, in a Terminal window:  ~/$dest/didle --terminal     (or ~/$dest/didle --setup)
     and answer the wizard: game data folder, hero name, class.
  4. Background run:  ~/$dest/didle --background      then check:  ~/$dest/didle status
  5. Stop with  ~/$dest/didle stop.  Soak sampling: tools/macsoak.sh (see docs/standalone-macos.md).
NEXT

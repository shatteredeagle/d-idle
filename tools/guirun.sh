#!/bin/bash
# Run a GUI command on its OWN private Xvfb, never on the owner's desktop (docs/process/gui-drill-isolation.md).
#   tools/guirun.sh [--display :N] [--size WxH] [--ttl SECS] -- cmd args...
#   tools/guirun.sh shot :N out.png      screenshot of a display this script started (registry check)
# The command gets a scrubbed environment: no WAYLAND_DISPLAY, no owner DISPLAY, no session bus, a fresh private
# XDG_RUNTIME_DIR. Xvfb and the command both run through tools/agentrun.sh (registered, reapable, TTL default 3600).
# Display numbers below 90 and any mention of the owner's display in the command line are refused (exit 2).
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
agentrun=${GUIRUN_AGENTRUN:-$here/agentrun.sh}
registry=${GUIRUN_REGISTRY:-$HOME/.cache/guirun/displays}
die() { echo "guirun: $*" >&2; exit 2; }

# display_ok :N -> 0 when N is a number >= 90
display_num() {
	case ${1:-} in
	:[0-9]*) local n=${1#:}; n=${n%%.*}; case $n in *[!0-9]*) return 1 ;; esac; echo "$((10#$n))" ;;
	*) return 1 ;;
	esac
}
need_owned() { # :N must be a live display recorded in the registry
	local n; n=$(display_num "$1") || die "bad display '$1'"
	[ "$n" -ge 90 ] || die "refusing display $1: below :90 may be the owner's"
	[ -r "$registry" ] || die "display $1 was not started by guirun (no registry)"
	local pid
	pid=$(awk -v n="$n" '$1==n{print $2}' "$registry" | tail -1)
	[ -n "$pid" ] || die "display $1 was not started by guirun"
	kill -0 "$pid" 2>/dev/null || die "display $1 is registered but its owner process is gone"
}

# refuse_cmdline ARGS...: any argument that names the owner's display or a wayland socket
refuse_cmdline() {
	local a n
	for a in "$@"; do
		case $a in
		*wayland-[0-9]*|*WAYLAND_DISPLAY*|*XDG_SESSION_TYPE=wayland*) die "command line mentions wayland: refused" ;;
		esac
		# :N as a whole argument, DISPLAY=:N, -display :N, --display=:N
		for n in $(grep -oE '(^|[=[:space:]])(:[0-9]+)(\.[0-9]+)?($|[[:space:]])' <<<"$a" | grep -oE '[0-9]+' | head -1); do
			[ "$n" -ge 90 ] || die "command line asks for display :$n (below :90): refused"
		done
	done
}

if [ "${1:-}" = shot ]; then
	[ $# -eq 3 ] || die "usage: guirun.sh shot :N out.png"
	need_owned "$2"
	out=$3
	if command -v import >/dev/null 2>&1; then
		env -i PATH="$PATH" HOME="$HOME" import -display "$2" -window root "$out"
	elif command -v xwd >/dev/null 2>&1 && command -v convert >/dev/null 2>&1; then
		env -i PATH="$PATH" HOME="$HOME" xwd -display "$2" -root | convert xwd:- "$out"
	else
		die "need import (ImageMagick) or xwd+convert"
	fi
	exit 0
fi

want= size=1280x800 ttl=3600
while [ $# -gt 0 ]; do
	case $1 in
	--display) want=${2:-}; shift 2 || die "--display needs :N" ;;
	--size) size=${2:-}; shift 2 || die "--size needs WxH" ;;
	--ttl) ttl=${2:-}; shift 2 || die "--ttl needs SECS" ;;
	--) shift; break ;;
	*) die "usage: guirun.sh [--display :N] [--size WxH] [--ttl SECS] -- cmd args..." ;;
	esac
done
[ $# -gt 0 ] || die "no command after --"
case $size in [0-9]*x[0-9]*) ;; *) die "bad --size $size" ;; esac
case $ttl in ''|*[!0-9]*) die "bad --ttl" ;; esac
refuse_cmdline "$@"

num=
if [ -n "$want" ]; then
	num=$(display_num "$want") || die "bad --display '$want'"
	[ "$num" -ge 90 ] || die "refusing display $want: below :90 may be the owner's"
	[ ! -e "/tmp/.X$num-lock" ] && [ ! -e "/tmp/.X11-unix/X$num" ] || die "display :$num is in use"
else
	for n in $(seq 90 189); do
		if [ ! -e "/tmp/.X$n-lock" ] && [ ! -e "/tmp/.X11-unix/X$n" ] && ! { [ -r "$registry" ] && awk -v n="$n" '$1==n{f=1}END{exit !f}' "$registry"; }; then num=$n; break; fi
	done
	[ -n "$num" ] || die "no free display in :90..:189"
fi
disp=:$num

mkdir -p "$(dirname "$registry")"
rt=$(mktemp -d "${TMPDIR:-/tmp}/guirun-rt.XXXXXX"); chmod 700 "$rt"
xpid= cpid=
cleanup() {
	trap '' TERM INT
	[ -z "$cpid" ] || kill -TERM "$cpid" 2>/dev/null || true
	[ -z "$xpid" ] || kill -TERM "$xpid" 2>/dev/null || true
	[ -z "$cpid" ] || wait "$cpid" 2>/dev/null || true
	[ -z "$xpid" ] || wait "$xpid" 2>/dev/null || true
	if [ -r "$registry" ]; then
		grep -v "^$num " "$registry" > "$registry.tmp" || true
		mv "$registry.tmp" "$registry"
	fi
	rm -rf "$rt"
}
trap cleanup EXIT
trap 'exit 143' TERM
trap 'exit 130' INT

# agentrun kills the whole Xvfb group on TERM; no pkill anywhere
"$agentrun" guirun --ttl "$ttl" -- Xvfb "$disp" -screen 0 "${size}x24" -nolisten tcp -noreset >/dev/null 2>&1 &
xpid=$!
echo "$num $xpid $(date +%s)" >> "$registry"
ok=
for _ in $(seq 1 100); do
	if env -i PATH="$PATH" xdpyinfo -display "$disp" >/dev/null 2>&1; then ok=1; break; fi
	kill -0 "$xpid" 2>/dev/null || die "Xvfb $disp died on start"
	sleep 0.1
done
[ -n "$ok" ] || die "Xvfb $disp did not come up in 10 s"

# allowlist, not a blacklist: nothing from the owner's session leaks through
envs=(PATH="$PATH" HOME="$HOME" DISPLAY="$disp" XDG_RUNTIME_DIR="$rt"
	GDK_BACKEND=x11 QT_QPA_PLATFORM=xcb SDL_VIDEODRIVER=x11 SLINT_BACKEND=winit-software WINIT_UNIX_BACKEND=x11
	XDG_SESSION_TYPE=x11 LIBGL_ALWAYS_SOFTWARE=1 GIO_USE_VFS=local NO_AT_BRIDGE=1)
for v in LANG LC_ALL TERM USER LOGNAME TMPDIR GOCACHE GOPATH GOFLAGS GOTMPDIR GOROOT CARGO_HOME RUSTUP_HOME PKG_CONFIG_PATH; do
	[ -z "${!v:-}" ] || envs+=("$v=${!v}")
done
"$agentrun" guirun --ttl "$ttl" -- env -i "${envs[@]}" "$@" &
cpid=$!
rc=0
wait "$cpid" || rc=$?
cpid=
exit "$rc"

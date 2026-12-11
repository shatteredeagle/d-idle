#!/bin/bash
# Tests for tools/guirun.sh with fake Xvfb/xdpyinfo/import/agentrun: no real display needed.
set -uo pipefail
here=$(cd "$(dirname "$0")" && pwd)
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir -p "$t/bin"
fail=0
ok() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fail=1; }

cat >"$t/bin/Xvfb" <<'F'
#!/bin/bash
echo "$@" >>"$FAKE_LOG"; exec sleep 30
F
cat >"$t/bin/xdpyinfo" <<'F'
#!/bin/bash
exit 0
F
cat >"$t/bin/import" <<F
#!/bin/bash
echo "import \$*" >>"$t/log"; last=\${!#}; : >"\$last"
F
# fake agentrun: AGENT [--ttl N] -- cmd...
cat >"$t/agentrun" <<'F'
#!/bin/bash
shift; [ "$1" = --ttl ] && shift 2; shift; exec "$@"
F
chmod +x "$t"/bin/* "$t/agentrun"
export PATH="$t/bin:$PATH" FAKE_LOG="$t/log" GUIRUN_AGENTRUN="$t/agentrun" GUIRUN_REGISTRY="$t/reg" HOME="$t"
g=$here/guirun.sh

refuses() { # name args...
	local n=$1; shift
	"$g" "$@" >"$t/out" 2>&1; local rc=$?
	if [ $rc -eq 2 ]; then ok "refuse $n"; else bad "refuse $n (rc=$rc: $(cat "$t/out"))"; fi
}
refuses display0 --display :0 -- true
refuses display89 --display :89 -- true
refuses cmd-display DISPLAY=:0 -- true
refuses cmd-display-arg -- app --display :1
refuses cmd-display-eq -- app --display=:0
refuses cmd-colon-arg -- xclock :0
refuses cmd-wayland -- app wayland-0
refuses nocmd --
refuses shot-unregistered shot :95 "$t/x.png"
refuses shot-low shot :0 "$t/x.png"

# env scrub: hostile environment in, only the private one out
out=$(WAYLAND_DISPLAY=wayland-0 DISPLAY=:0 XAUTHORITY=/x DBUS_SESSION_BUS_ADDRESS=unix:path=/x XDG_RUNTIME_DIR=/run/user/1000 \
	"$g" --display :91 -- env 2>&1); rc=$?
[ $rc -eq 0 ] && ok "run rc" || bad "run rc=$rc"
for v in WAYLAND_DISPLAY XAUTHORITY DBUS_SESSION_BUS_ADDRESS; do
	grep -q "^$v=" <<<"$out" && bad "leaked $v" || ok "scrubbed $v"
done
grep -q '^DISPLAY=:91$' <<<"$out" && ok "DISPLAY=:91" || bad "DISPLAY"
grep -q '^XDG_RUNTIME_DIR=/run/user' <<<"$out" && bad "owner XDG_RUNTIME_DIR kept" || ok "private XDG_RUNTIME_DIR"
for kv in GDK_BACKEND=x11 QT_QPA_PLATFORM=xcb SDL_VIDEODRIVER=x11 SLINT_BACKEND=winit-software WINIT_UNIX_BACKEND=x11; do
	grep -q "^$kv$" <<<"$out" && ok "$kv" || bad "$kv"
done
grep -q -- ':91' "$t/log" && ok "Xvfb started on :91" || bad "Xvfb not started"

# auto display is >= 90; exit code passes through; registry emptied on exit
"$g" -- sh -c 'echo $DISPLAY >'"$t"'/disp; exit 7'; rc=$?
[ $rc -eq 7 ] && ok "exit code" || bad "exit code $rc"
n=$(tr -d ':' <"$t/disp"); [ "${n:-0}" -ge 90 ] && ok "auto display $n" || bad "auto display '$n'"
[ ! -s "$t/reg" ] && ok "registry cleaned" || bad "registry not cleaned"

# shot works only for a registered live display
echo "95 $$ 0" >"$t/reg"
"$g" shot :95 "$t/s.png" && [ -e "$t/s.png" ] && grep -q 'import -display :95' "$t/log" && ok "shot registered" || bad "shot registered"
echo "95 999999 0" >"$t/reg"
refuses shot-dead shot :95 "$t/s2.png"
exit $fail

#!/usr/bin/env bash
# Tests for tools/night.sh with fake date, load, nproc and labrun. No network, no game, nothing started.
set -u
here=$(cd "$(dirname "$0")" && pwd); N=$here/night.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fails=0
ok() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fails=$((fails+1)); }
cat > "$T/date" <<'F'
#!/bin/sh
case "$*" in *%H%M*) echo "${FAKE_HM:-2200}" ;; *%H:%M*) echo "${FAKE_HM:-2200}" ;; *) /bin/date "$@" ;; esac
F
printf '#!/bin/sh\necho "fake labrun $*"\n' > "$T/labrun"; printf '#!/bin/sh\necho 4\n' > "$T/nproc"
chmod +x "$T/date" "$T/labrun" "$T/nproc"
# a repo with an origin whose main may or may not carry macsoakfix
mk() { # $1 name $2 yes|no
	git init -q --bare "$T/$1.git"; git clone -q "$T/$1.git" "$T/$1" 2>/dev/null
	mkdir -p "$T/$1/tools"; if [ "$2" = yes ]; then echo 'aborted=""; lastnote=""' > "$T/$1/tools/macsoak.sh"; else echo 'x=1' > "$T/$1/tools/macsoak.sh"; fi
	git -C "$T/$1" add -A; git -C "$T/$1" -c user.name=t -c user.email=t@t commit -qm c
	git -C "$T/$1" push -q origin HEAD:main 2>/dev/null; git -C "$T/$1" fetch -q origin
}
mk good yes; mk bad no
echo 0.1 0.1 0.1 1/1 1 > "$T/low"; echo 40.0 1 1 1/1 1 > "$T/high"
run() { NIGHT_DATE=$T/date NIGHT_NPROC=$T/nproc NIGHT_LABRUN=$T/labrun NIGHT_CACHE=$T/cache NIGHT_SOAK_DIR=$T/soak NIGHT_LABFORK=$T/fork \
	NIGHT_BASE=HEAD NIGHT_EFFCFG="echo bfaf8094fdc6" "$N" "$@" 2>&1; }

out=$(NIGHT_LOADAVG=$T/low NIGHT_WT=$T/good run pin --dry); rc=$?
[ $rc = 0 ] && echo "$out" | grep -q 'macsoakfix on origin/main' && echo "$out" | grep -q 'would run' && [ ! -e "$T/cache/night-engine-commit.txt" ] && ok "pin --dry prints and writes nothing" || bad "pin --dry: $out"
out=$(NIGHT_LOADAVG=$T/low NIGHT_WT=$T/bad run pin --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'macsoakfix is not on origin/main' && ok "pin refuses without macsoakfix" || bad "pin no-fix: $out"
out=$(NIGHT_LOADAVG=$T/high NIGHT_WT=$T/good run pin --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'load1/core above' && ok "pin refuses on high load" || bad "pin load: $out"
out=$(NIGHT_LOADAVG=$T/high NIGHT_WT=$T/good run pin --dry --force); rc=$?
[ $rc = 0 ] && ok "pin --force overrides load" || bad "pin force: $out"
out=$(NIGHT_LOADAVG=$T/low NIGHT_WT=$T/good run pin); rc=$?
[ $rc = 0 ] && [ -s "$T/cache/night-engine-commit.txt" ] && ok "pin records the engine commit" || bad "pin real: $out"

mkdir -p "$T/fork/bin"; touch "$T/fork/bin/d2d.line20261209-e882f88b-linuxbuild"; ln -s d2d.old "$T/fork/bin/d2d.current"
out=$(NIGHT_LOADAVG=$T/low run flip --dry)
echo "$out" | grep -q 'rollback: ln -sfn d2d.old' && [ "$(readlink "$T/fork/bin/d2d.current")" = d2d.old ] && ok "flip --dry changes nothing, prints rollback" || bad "flip dry: $out"
out=$(NIGHT_LOADAVG=$T/high run flip --go); rc=$?
[ $rc != 0 ] && [ "$(readlink "$T/fork/bin/d2d.current")" = d2d.old ] && ok "flip refuses on load" || bad "flip load: $out"
out=$(NIGHT_LOADAVG=$T/low run flip --go)
[ "$(readlink "$T/fork/bin/d2d.current")" = d2d.line20261209-e882f88b-linuxbuild ] && ok "flip --go switches" || bad "flip go: $out"

out=$(NIGHT_LOADAVG=$T/low FAKE_HM=0030 run drain --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'after 00:20 EST' && ok "drain refuses after 00:20" || bad "drain late: $out"
out=$(NIGHT_LOADAVG=$T/low FAKE_HM=0600 run drain --go); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'after 00:20 EST' && ok "drain --go refuses at 06:00" || bad "drain 0600: $out"

out=$(NIGHT_LOADAVG=$T/low run soak --dry); rc=$?
[ $rc != 0 ] && echo "$out" | grep -q 'does not exist' && ok "soak refuses without launch.sh" || bad "soak: $out"

out=$(NIGHT_LOADAVG=$T/low FAKE_HM=2315 MAC_LABRUN_HOST=mac run status | grep '^night: next'); echo "$out" | grep -q 'flip at 23:30' && ok "status next step by clock" || bad "status: $out"
[ "$fails" = 0 ] && echo "night_test: all ok" || { echo "night_test: $fails failed"; exit 1; }

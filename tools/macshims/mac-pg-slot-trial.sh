# Card macfleet. One accelerated Proving Ground slot on a Mac: d2scenario run of loadout.pallheld-t18 seed 101, TTL-capped, HOME pointed at ~/lab-trial.
# Needs tools/macshims (flock, setsid, agentrun.sh = agentrun-mac.sh, d2dslot.sh with the bash 3.2 patch) in ~/lab-trial/bin.
# one accelerated Proving Ground slot on the M4 (card macfleet). Everything under ~/lab-trial, HOME pointed there.
L=$HOME/lab-trial; export HOME=$L
cat > $L/bin/d2d-mac <<'EOF'
#!/bin/sh
# macOS userdir ignores XDG_CONFIG_HOME: point D2D_USER_DIR at the same place the Linux d2d reads
export D2D_USER_DIR="${XDG_CONFIG_HOME:?}/d2d"
exec "$(dirname "$0")/../build/eng-b/apps/d2d/d2d" "$@"
EOF
chmod +x $L/bin/d2d-mac
export PATH=$L/bin:/usr/bin:/bin:/usr/sbin:/sbin:$L/../.local/go/bin
export D2D_PROCS_DIR=$L/procs D2D_AGENT=macfleet D2D_SLOTS=3
export D2D_BIN=$L/bin/d2d-mac D2D_DATA="${D2D_DATA:-$L/../Games/Diablo II}" D2BOT_BIN=$L/bin/d2bot
export PG_HERO_CORPUS=$L/hero-corpus D2D_HOST_ROLE=mac-m4 SDL_AUDIODRIVER=dummy
export TMPDIR=/tmp
rm -rf $L/out-trial; cd $L
s=$(date +%s)
agentrun.sh macfleet --ttl ${TTL:-200} -- nice -n 19 d2scenario run -dir sc -id loadout.pallheld-t18 -class Paladin -seed 101 -parallel 1 -slot $L/bin/d2dslot.sh -bot $D2BOT_BIN -out $L/out-trial
echo "d2scenario rc=$? wall=$(( $(date +%s)-s ))"

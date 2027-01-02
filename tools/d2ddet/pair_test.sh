#!/bin/bash
# Offline self-test of tools/d2ddet/pair.sh --compare with small synthetic journals (no game, no worker host).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
pair="$here/pair.sh"
d=$(mktemp -d); trap 'rm -rf "$d"' EXIT
T=$'\t'
journal() { # journal FILE REPLY STATE_REPLY LAST_CMD
  {
    printf '# d2dctl journal v1 every=250\n'
    printf '>%s0%sstep 2%stick=2%ssite\n' "$T" "$T" "$T" "$T"
    printf '>%s2%sstate%s%s%ssite\n' "$T" "$T" "$T" "$2" "$T"
    printf '>%s2%scmd move 10 12%s%s%ssite\n' "$T" "$T" "$T" "$2" "$T"
    printf 'C%s250%s%s\n' "$T" "$3"
    printf '>%s250%s%s%sabc%ssite\n' "$T" "$T" "$4" "$T" "$T"
    printf '>%s251%sstep 1%stick=251%ssite\n' "$T" "$T" "$T" "$T"   # final tick: never compared
  } > "$1"
}
journal "$d/a.jnl" aaa h1 "cmd use 7"
journal "$d/same.jnl" aaa h1 "cmd use 7"
journal "$d/reads.jnl" zzz h9 "cmd use 7"   # only replies and the checkpoint differ: commands-only says identical
journal "$d/diff.jnl" aaa h1 "cmd use 8"    # a command differs at index 3
# pairrace: run A polls `labels status` at tick 0, run B at tick 3 (after step 3); the bot's commands are the same.
race() { # race FILE LABELS_FIRST(1|0)
  {
    printf '# d2dctl journal v1 every=250\n'
    printf '>%s0%sstep 2%stick=2%ssite\n' "$T" "$T" "$T" "$T"
    if [ "$2" = 1 ]; then printf '>%s0%slabels status%slabels=off%ssite\n' "$T" "$T" "$T" "$T"; fi
    printf '>%s3%sstep 3%stick=3%ssite\n' "$T" "$T" "$T" "$T"
    if [ "$2" = 0 ]; then printf '>%s3%slabels status%slabels=off%ssite\n' "$T" "$T" "$T" "$T"; fi
    printf '>%s4%scmd move 10 12%sok%ssite\n' "$T" "$T" "$T" "$T"
    printf '>%s5%sstep 1%stick=5%ssite\n' "$T" "$T" "$T" "$T"   # final tick: never compared
  } > "$1"
}
race "$d/race-a.jnl" 1
race "$d/race-b.jnl" 0
# a real divergence next to the same race: a labels write differs
sed 's/labels status/labels on/' "$d/race-a.jnl" > "$d/labels-on.jnl"
# pairfinaltick: commands at the final tick (9) race at the cutoff; earlier ones are strict.
fin() { # fin FILE CMD_AT_8 CMD_AT_9
  {
    printf '# d2dctl journal v1 every=250\n'
    printf '>%s2%scmd move 1 1%sok%ssite\n' "$T" "$T" "$T" "$T"
    printf '>%s8%s%s%sok%ssite\n' "$T" "$T" "$2" "$T" "$T"
    printf '>%s9%s%s%sok%ssite\n' "$T" "$T" "$3" "$T" "$T"
  } > "$1"
}
fin "$d/fin-a.jnl" "cmd use 1" "debug states"
fin "$d/fin-b.jnl" "cmd use 1" "cmd use 13"
fin "$d/fin-c.jnl" "cmd use 2" "debug states"   # real divergence one tick before the last
{ printf '# d2dctl journal v1 every=250\n'; printf '>%s9%scmd use 1%sok%ssite\n' "$T" "$T" "$T" "$T"; } > "$d/fin-only.jnl"
# pairfinaltick2: the tick column is non-monotone (a tick-900 record from another clock early in the file); the last command
# tick is 20, where the tail differs in order and extra reads. The old rule (max tick of any record, 900) compared it all.
nm() { # nm FILE EARLY_CMD TAIL
  {
    printf '# d2dctl journal v1 every=250\n'
    printf '>%s2%scmd move 1 1%sok%ssite\n' "$T" "$T" "$T" "$T"
    printf '>%s900%sclock%st=900%ssite\n' "$T" "$T" "$T" "$T"
    printf '>%s10%s%s%sok%ssite\n' "$T" "$T" "$2" "$T" "$T"
    printf '%b' "$3"
  } > "$1"
}
tl() { printf '>\t20\t%s\tok\tsite\n' "$1"; }
nm "$d/nm-a.jnl" "cmd use 1" "$(tl 'cmd use 11')
$(tl quit)
"
nm "$d/nm-b.jnl" "cmd use 1" "$(tl 'debug states')
$(tl quit)
$(tl 'cmd use 12')
"
nm "$d/nm-c.jnl" "cmd use 2" "$(tl quit)
"   # a real divergence before the last command tick
head -n 3 "$d/a.jnl" > "$d/prefix.jnl"
: > "$d/empty.jnl"

fail=0
check() { # check NAME WANT_RC GREP -- journals...
  name=$1 want=$2 pat=$3; shift 3
  rc=0; out=$("$pair" --compare "$@" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || ! printf '%s\n' "$out" | grep -q -- "$pat"; then
    echo "FAIL $name: rc $rc (want $want), pattern '$pat'"; printf '%s\n' "$out"; fail=1
  else echo "ok   $name"; fi
}
check identical 0 'IDENTICAL: 3 commands' "$d/a.jnl" "$d/same.jnl"
check header 0 'COMMANDS ONLY' "$d/a.jnl" "$d/same.jnl"
check reads-ignored 0 'IDENTICAL' "$d/a.jnl" "$d/reads.jnl"
check different 1 'DIFFERENT at command index 2' "$d/a.jnl" "$d/diff.jnl"
check different-cmd 1 'B: tick 250  cmd use 8' "$d/a.jnl" "$d/diff.jnl"
check prefix 3 'strict prefix' "$d/a.jnl" "$d/prefix.jnl"
check empty 3 'REFUSED: no command' "$d/a.jnl" "$d/empty.jnl"
check multi 1 'DIFFERENT' "$d/a.jnl" "$d/same.jnl" "$d/diff.jnl"
check race-masked 0 'IDENTICAL: 3 commands' "$d/race-a.jnl" "$d/race-b.jnl"
check labels-write-compared 1 'DIFFERENT' "$d/race-a.jnl" "$d/labels-on.jnl"
check final-tick-ignored 0 'IDENTICAL: 2 commands' "$d/fin-a.jnl" "$d/fin-b.jnl"
check final-tick-header 0 'final tick 9 ignored (1 commands in A, 1 in B)' "$d/fin-a.jnl" "$d/fin-b.jnl"
check before-final-strict 1 'DIFFERENT at command index 1' "$d/fin-a.jnl" "$d/fin-c.jnl"
check only-final-tick 3 'REFUSED: no command' "$d/fin-only.jnl" "$d/fin-only.jnl"
check only-final-vs-full 3 'REFUSED: no command' "$d/fin-a.jnl" "$d/fin-only.jnl"
check nonmonotone-tail 0 'IDENTICAL: 2 commands' "$d/nm-a.jnl" "$d/nm-b.jnl"
check nonmonotone-header 0 'final tick 20 ignored (2 commands in A, 3 in B)' "$d/nm-a.jnl" "$d/nm-b.jnl"
check nonmonotone-strict-before 1 'DIFFERENT at command index 1' "$d/nm-a.jnl" "$d/nm-c.jnl"
check missing 2 'No such file' "$d/a.jnl" "$d/none.jnl"
rc=0; "$pair" --compare "$d/a.jnl" >/dev/null 2>&1 || rc=$?
[ "$rc" = 2 ] && echo "ok   usage" || { echo "FAIL usage rc $rc"; fail=1; }
exit "$fail"

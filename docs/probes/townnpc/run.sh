#!/bin/bash
# townnpc: read-only town listings, ON THE WORKER from the worktree. usage: run.sh LABEL 'verb;verb;...' [SLOT]
# One lab-verbs d2d (lockstep, no save), throwaway hero; `debug goto N` is the only SETUP (position, declared); no
# rooms-up verb. Output: /tmp/townnpc-out/LABEL.txt (stdout).
export PATH=$PATH:$HOME/.local/bin
B=${D2D_LAB_BIN:-$HOME/d2d-lab/fork/bin/d2d.rebase-20261130-d7e6d776-linuxbuild}
go build -o /tmp/townnpc-d2drill ./cmd/d2drill || exit 1
mkdir -p /tmp/townnpc-out
D2D_AGENT=townnpc D2D_BIN=$B exec tools/agentrun.sh townnpc --ttl 3400 -- tools/d2dslot.sh run ${3:+-n $3} -w 3000 -t 3000 -- \
  nice -n 19 /tmp/townnpc-d2drill -seed "${SEED:-11}" -probe "$2" -label "$1" -out /tmp/townnpc-out -bin $B

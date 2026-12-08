#!/bin/sh
# d2dbin.sh: print the path of THE lab d2d binary (the one pointer, card d2dbin).
#   D2D_LAB_BIN=<file>   explicit override (a running job's pin, a test); must exist
#   else                 the symlink ${D2D_CURRENT:-$HOME/d2d-lab/fork/bin/d2d.current}
# Prints the path as given (the symlink is NOT resolved, so a switch is seen by the next call).
# Missing or not executable: ERROR naming the file on stderr, exit 1; never a silent fallback.
# Use in a script:  B=$("$(dirname "$0")/lib/d2dbin.sh") || exit 1
# The switch is `ln -sfn <binary name> d2d.current` in that directory (ops repo docs/fork-rebase-runbook.md).
f=${D2D_LAB_BIN:-${D2D_CURRENT:-$HOME/d2d-lab/fork/bin/d2d.current}}
if [ ! -e "$f" ]; then echo "d2dbin: ERROR: lab binary $f does not exist (D2D_LAB_BIN / D2D_CURRENT / d2d.current symlink)" >&2; exit 1; fi
if [ ! -x "$f" ]; then echo "d2dbin: ERROR: lab binary $f is not executable" >&2; exit 1; fi
printf '%s\n' "$f"

#!/bin/bash
# Rebuild ~/.cache/andyrecert/arms.sqlite; call after arms finish. One run at a time (flock, a second caller returns at once), nice 19, always exits 0. ARMSDB_SINCE=YYYY-MM-DD makes it incremental.
d=$HOME/.cache/andyrecert; mkdir -p "$d"; ( flock -n 9 || exit 0; nice -n 19 python3 -I "$(dirname "$0")/armsdb.py" build ${ARMSDB_SINCE:+--since "$ARMSDB_SINCE"} >>"$d/armsdb-refresh.log" 2>&1 ) 9>"$d/arms.sqlite.lock" || true; exit 0

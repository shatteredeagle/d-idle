#!/usr/bin/env python3
import os, sys, time
# Card gatecap. Read-only scan of the Go build cache: an action entry (xx/<actionid>-a, first line "v1 <actionid> <outputid> <size> <time>")
# whose output file (<outputid[:2]>/<outputid>-d) is gone is the damage gate failures showed. Prints them; with --delete removes
# those action entries only (Go then rebuilds them on the next miss), never an output file.
root = os.environ.get("GOCACHE") or os.path.expanduser("~/.cache/go-build")
delete = "--delete" in sys.argv
# entries younger than this are skipped: a build that runs now may not have finished writing its pair (first run on a healthy cache showed 103 fresh ones)
minage = int(os.environ.get("GOCACHE_CHECK_MIN_AGE", "900"))
now = time.time()
bad = total = 0
for d in os.scandir(root):
    if not d.is_dir() or len(d.name) != 2:
        continue
    for f in os.scandir(d.path):
        if not f.name.endswith("-a"):
            continue
        if now - f.stat().st_mtime < minage:
            continue
        total += 1
        try:
            p = open(f.path, "rb").read(200).split()
            out = p[2].decode()
        except (OSError, IndexError):
            out = None
        if out is None or not os.path.exists(os.path.join(root, out[:2], out + "-d")):
            bad += 1
            print(("removed " if delete else "damaged ") + f.path)
            if delete:
                os.unlink(f.path)
print(f"gocache-check: {bad} damaged of {total} action entries in {root}")
sys.exit(1 if bad and not delete else 0)

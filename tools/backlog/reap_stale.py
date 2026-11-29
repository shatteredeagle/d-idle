#!/usr/bin/env python3
"""Move stale In Progress cards to Deferred (drift.py category E). Dry run unless --apply.

  python3 -I tools/backlog/reap_stale.py [--repo DIR] [--ref origin/main] [--days 14] [--apply]

A card is stale when nothing shows life for --days days: no commit on its agent branch, no commit on --ref whose subject names the card
or the task, no open entry in the merge queue (~/.cache/d2-mergeq/queue.jsonl, read-only; D2_MERGEQ_QUEUE overrides the path).
--apply rewrites `status: In Progress` to `status: Deferred` and appends one note line to the card; nothing else changes and nothing is
committed. Standard library only. docs/backlog-howto.md, "The In Progress rule".
"""
import argparse
import re
import sys
import time
from datetime import date
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import drift  # noqa: E402


def apply_one(path, age, days, today):
    text = Path(path).read_text()
    new, n = re.subn(r"^status: In Progress[ \t]*$", "status: Deferred", text, count=1, flags=re.M)
    if not n:
        return False
    note = "\nDeferred %s by tools/backlog/reap_stale.py: no activity for %d days (limit %d), not in the merge queue. Set it back to In Progress when work restarts.\n" % (today, age, days)
    Path(path).write_text(new.rstrip("\n") + "\n" + note)
    return True


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--repo", default=".")
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--days", type=int, default=14)
    ap.add_argument("--apply", action="store_true", help="write the change (default: dry run)")
    a = ap.parse_args(argv)
    ref = a.ref
    if not drift.git(a.repo, "rev-parse", "--verify", "-q", ref).strip():
        ref = "HEAD"
    hits = drift.stale(a.repo, ref, drift.load(a.repo), a.days)
    today = date.fromtimestamp(time.time()).isoformat()
    for t, age, _ in hits:
        done = apply_one(t["path"], age, a.days, today) if a.apply else False
        print("%s %s %s: idle %d days%s" % ("deferred" if done else "would defer", t["id"], t["card"], age, "" if a.apply else " (dry run)"))
    if not hits:
        print("no stale In Progress cards")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

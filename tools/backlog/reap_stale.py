#!/usr/bin/env python3
"""Move stale In Progress cards off the board (drift.py category E). Dry run unless --apply.

  python3 -I tools/backlog/reap_stale.py [--repo DIR] [--ref origin/main] [--days 3] [--apply]

The rule (docs/backlog-howto.md, "The board and the In Progress rule"): In Progress means an unmerged commit on the card's agent branch
in the last --days days (default 3) or an open merge-queue entry (~/.cache/d2-mergeq/queue.jsonl, read-only; D2_MERGEQ_QUEUE overrides).
A card with neither is moved to
  To Do     when it is a partially merged slice (some box ticked, or its branch is already merged on --ref): one line
            "remaining: <open boxes>" is appended;
  (a card whose branch is merged on --ref, or whose owns: paths have commits on --ref since created_date, is left as it is and
            reported "kept": it needs closing, not resetting)
  Deferred  otherwise (nothing merged, nobody on it): one note line says why.
--apply rewrites the `status:` line and appends the note; nothing else changes and nothing is committed. Standard library only.
"""
import argparse
import re
import subprocess
import sys
import time
from datetime import date
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import drift  # noqa: E402


def open_boxes(text):
    return [m.group(1).strip() for m in re.finditer(r"^- \[ \] #\d+ (.*)$", text, re.M)]


def target(repo, ref, t):
    """'To Do' for a partially merged slice, else 'Deferred'."""
    merged = _branch_merged(repo, ref, drift.branch_of(t))
    return "To Do" if t["ticked"] or merged else "Deferred"


def _branch_merged(repo, ref, br):
    if not br:
        return False
    for r in (br, "origin/" + br):
        tip = drift.git(repo, "rev-parse", "--verify", "-q", r).strip()
        if tip and subprocess.run(["git", "-C", str(repo), "merge-base", "--is-ancestor", tip, ref], capture_output=True).returncode == 0:
            return True
    return False


def merged_work(repo, ref, t):
    """Short hash of work of this card already on `ref`, else ''. Either a merge commit naming its branch or card (the drift.py D test), or,
    for a card with owns: paths, a commit on `ref` touching them since the card was created. Such a card is not stale, it is merged
    and needs closing (drift.py D), so the reaper leaves it alone instead of resetting it to To Do."""
    br = drift.branch_of(t)
    pats = [br] if br else []
    pats.append(t["id"].replace("TASK-", "task-"))
    for p in pats:
        h = drift.git(repo, "log", "-1", "--merges", "--format=%h", "-i", "-E", r"--grep=(Merge .*\b|\b)" + re.escape(p) + r"\b", ref).strip()
        if h:
            return h
    owns = [o for o in t.get("owns", []) if not o.startswith("backlog/")]
    since = t.get("created", "")
    if owns and since:
        return drift.git(repo, "log", "-1", "--format=%h", "--since=" + since, ref, "--", *owns).strip()
    return ""


def apply_one(path, age, days, today, status="Deferred"):
    text = Path(path).read_text()
    new, n = re.subn(r"^status: In Progress[ \t]*$", "status: " + status, text, count=1, flags=re.M)
    if not n:
        return False
    if status == "To Do":
        rest = open_boxes(text)
        note = "\nremaining: %s. (To Do %s by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for %d days (limit %d), not in the merge queue; set In Progress when work restarts.)\n" % (
            "; ".join(r[:100] for r in rest) or "see the card", today, age, days)
    else:
        note = "\nDeferred %s by tools/backlog/reap_stale.py: no activity for %d days (limit %d), nothing merged, not in the merge queue. Set it back to In Progress when work restarts.\n" % (today, age, days)
    Path(path).write_text(new.rstrip("\n") + "\n" + note)
    return True


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--repo", default=".")
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--days", type=int, default=drift.DAYS)
    ap.add_argument("--apply", action="store_true", help="write the change (default: dry run)")
    a = ap.parse_args(argv)
    ref = a.ref
    if not drift.git(a.repo, "rev-parse", "--verify", "-q", ref).strip():
        ref = "HEAD"
    hits = drift.stale(a.repo, ref, drift.load(a.repo), a.days)
    today = date.fromtimestamp(time.time()).isoformat()
    for t, age, _ in hits:
        h = merged_work(a.repo, ref, t)
        if h:
            print("kept %s %s: merged work on %s (%s), close it (Done or Verify) instead of resetting" % (t["id"], t["card"], ref, h))
            continue
        st = target(a.repo, ref, t)
        done = apply_one(t["path"], age, a.days, today, st) if a.apply else False
        print("%s %s %s %s: %s%s" % ("moved to" if done else "would move to", st, t["id"], t["card"], "no unmerged branch commit" if age > 3650 else "idle %d days" % age, "" if a.apply else " (dry run)"))
    if not hits:
        print("no stale In Progress cards")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

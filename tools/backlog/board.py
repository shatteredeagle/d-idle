#!/usr/bin/env python3
"""Plain text board that leads with the CARD KEY (not TASK-N). Read-only.

  python3 -I tools/backlog/board.py [--repo DIR] [--ref origin/main] [--json] [--new N] [--days 7]

A milestone summary leads (tools/backlog/milestones.py board_header), then In Progress grouped by milestone, Queued (open merge-queue entry), Verify (merged, live check open, with its age), READY (dependencies all Done or Verify) and
BLOCKED (with "blocked by"), then Proposed / To Do counts with the newest few, then the cards
Done in the last --days days. Queue status comes from ~/.cache/d2-mergeq/queue.jsonl (read-only; D2_MERGEQ_QUEUE overrides).
Standard library only. docs/backlog-howto.md, "The board".
"""
import argparse
import json
import sys
import time
from datetime import datetime, timezone
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import drift  # noqa: E402
import milestones  # noqa: E402


def epoch(s):
    try:
        d = datetime.fromisoformat(str(s).replace("Z", "+00:00"))
    except ValueError:
        return 0
    return int((d if d.tzinfo else d.replace(tzinfo=timezone.utc)).timestamp())


def day(e):
    return datetime.fromtimestamp(e, timezone.utc).strftime("%Y-%m-%d") if e else "-"


def short(t, width=60):
    title = t["title"].replace("''", "'")
    if t["card"] and title.startswith(t["card"] + ":"):
        title = title[len(t["card"]) + 1:].strip()
    return title if len(title) <= width else title[:width - 1] + "..."


CLOSED = ("Done", "Verify")  # a dependency on a Verify card is satisfied: the code is merged


def build(repo, ref, new=10, days=7, now=None, queue=None, done_list=10):
    now = now or time.time()
    queue = drift.queue_entries() if queue is None else queue
    tasks = drift.load(repo)
    if not drift.git(repo, "rev-parse", "--verify", "-q", ref).strip():
        ref = "HEAD"
    status = {t["id"]: t["status"] for t in tasks}
    cards = {t["id"]: t["card"] or t["id"] for t in tasks}

    def blocked_by(t):
        return [cards.get(d, d) for d in t.get("deps", []) if status.get(d) not in CLOSED]

    def row(t, **extra):
        r = dict(card=t["card"] or t["id"], id=t["id"], title=short(t), status=t["status"], boxes="%d/%d" % (t["ticked"], t["total"]),
                 blocked_by=blocked_by(t))
        r.update(extra)
        return r

    mnames = milestones.load_milestones(Path(repo) / "backlog" / "milestones")
    mof = {c["id"]: mnames.get(c["milestone"], "") for c in milestones.cards(repo)}
    prog, queued = [], []
    for t in tasks:
        if t["status"] in ("In Progress", "Queued"):
            br = drift.branch_of(t)
            q = queue.get(br) or {}
            (prog if t["status"] == "In Progress" else queued).append(
                row(t, branch=br, last=day(drift.last_activity(repo, ref, t)), queue=q.get("status", "-"),
                    milestone=mof.get(str(t["id"]).upper(), "")))
    prog.sort(key=lambda r: r["last"], reverse=True)
    prog.sort(key=lambda r: (r["milestone"] == "", r["milestone"]))  # stable: newest first inside each milestone
    queued.sort(key=lambda r: r["last"], reverse=True)
    verify = [row(t, since=day(epoch(t["updated"])), age=max(0, int((now - epoch(t["updated"] or t["created"])) // 86400)))
              for t in tasks if t["status"] == "Verify"]
    verify.sort(key=lambda r: r["age"], reverse=True)
    open_ = [t for t in tasks if t["status"] in ("Proposed", "To Do")]
    counts = {s: sum(1 for t in open_ if t["status"] == s) for s in ("To Do", "Proposed")}
    newest = [row(t, created=day(epoch(t["created"]))) for t in sorted(open_, key=lambda t: epoch(t["created"]), reverse=True)[:new]]
    ready = [row(t) for t in open_ if t.get("deps") and not blocked_by(t)]
    blocked = [row(t) for t in open_ + [t for t in tasks if t["status"] == "In Progress"] if blocked_by(t)]
    done = [row(t, updated=day(epoch(t["updated"]))) for t in tasks
            if t["status"] == "Done" and epoch(t["updated"]) >= now - days * 86400]
    done.sort(key=lambda r: r["updated"], reverse=True)
    dark = [r for r in milestones.dark_now(repo) if r["status"] in ("dark", "trial", "enabled")]
    return {"milestones": milestones.board_header(repo) if mnames else [], "dark": dark, "in_progress": prog, "queued": queued, "verify": verify, "ready": ready, "blocked": blocked,
            "open_counts": counts, "open_newest": newest,
            "deferred": sum(1 for t in tasks if t["status"] == "Deferred"), "done_days": days, "done_count": len(done), "done_recent": done[:done_list]}


def blk(r):
    return "  (blocked by %s)" % ", ".join(r["blocked_by"]) if r["blocked_by"] else ""


def text(b):
    out = []
    if b.get("milestones"):
        out += ["MILESTONES (python3 -I tools/backlog/milestones.py for the full page)"] + ["  " + x for x in b["milestones"]] + [""]
    out.append("IN PROGRESS (%d)  active branch, not queued yet; idle ones belong in Deferred (reap_stale.py)" % len(b["in_progress"]))
    grouped, cur = any(r.get("milestone") for r in b["in_progress"]), None
    for r in b["in_progress"]:
        if grouped and r.get("milestone") != cur:
            cur = r.get("milestone")
            out.append(" [%s]" % (cur or "no milestone"))
        out.append("  %-28s %-5s %s%s" % (r["card"], r["boxes"], r["title"], blk(r)))
        out.append("  %-28s branch %s, last %s, queue %s" % ("", r["branch"] or "-", r["last"], r["queue"]))
    out += ["", "QUEUED (%d)  open merge-queue entry (mergeq add)" % len(b["queued"])]
    for r in b["queued"]:
        out.append("  %-28s %-5s %s  [%s, queue %s]" % (r["card"], r["boxes"], r["title"], r["branch"] or "-", r["queue"]))
    out += ["", "DARK (%d)  knob exists, not graduated (ledger rows in data/darklaunch; tools/darklaunch/ledger.py)" % len(b["dark"])]
    for r in b["dark"]:
        out.append("  %-28s %-8s since %-10s review by %s" % (r["name"], r["status"], r["dark_since"] or "?", r["review_by"] or "?"))
    out += ["", "VERIFY (%d)  merged, not yet checked live; oldest first (drift F after 14 days)" % len(b["verify"])]
    for r in b["verify"]:
        out.append("  %-28s %3dd %s" % (r["card"], r["age"], r["title"]))
    out += ["", "READY (%d)  open cards whose dependencies are all Done or Verify" % len(b["ready"])]
    for r in b["ready"]:
        out.append("  %-28s %-9s %s" % (r["card"], r["status"], r["title"]))
    out += ["", "BLOCKED (%d)  open cards waiting for a dependency" % len(b["blocked"])]
    for r in b["blocked"]:
        out.append("  %-28s %-9s %s%s" % (r["card"], r["status"], r["title"], blk(r)))
    c = b["open_counts"]
    out += ["", "TO DO %d, PROPOSED %d (Deferred %d); newest %d:" % (c["To Do"], c["Proposed"], b["deferred"], len(b["open_newest"]))]
    for r in b["open_newest"]:
        out.append("  %-28s %-9s %s %s%s" % (r["card"], r["status"], r["created"], r["title"], blk(r)))
    out += ["", "DONE in the last %d days: %d (newest %d listed)" % (b["done_days"], b["done_count"], len(b["done_recent"]))]
    for r in b["done_recent"]:
        out.append("  %-28s %s %s" % (r["card"], r["updated"], r["title"]))
    return "\n".join(out)


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--repo", default=".")
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--new", type=int, default=10, help="how many of the newest Proposed/To Do cards to list")
    ap.add_argument("--days", type=int, default=7, help="Done window")
    ap.add_argument("--done-list", type=int, default=10, help="how many of the newest Done cards to list")
    a = ap.parse_args(argv)
    b = build(a.repo, a.ref, a.new, a.days, done_list=a.done_list)
    print(json.dumps(b, sort_keys=True) if a.json else text(b))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

#!/usr/bin/env python3
"""Read-only drift report: backlog tasks whose status disagrees with git. Never writes, always exits 0.

  python3 -I tools/backlog/drift.py [--repo DIR] [--ref origin/main] [--days 3]

One line per finding, "<code> TASK-N <card> [<status>]: <what>":
  A  status Proposed/In Progress but every acceptance box is ticked (close it?)
  B  status Done but some acceptance box is unticked
  C  In Progress, owns: paths exist, no commit on --ref (or HEAD) touched them in the last 14 days
  E  In Progress with no activity for --days days (default 3: no unmerged commit on its agent branch, no open entry in the merge
     queue); `tools/backlog/reap_stale.py` moves these to To Do (partially merged) or Deferred
  D  a merge subject on --ref names the task (Merge agent/<card>, or task-N / TASK-N) but the task is not Done (or Verify);
     a merge that changed only backlog/ and generated shared files (BACKLOG, CHANGELOG, INDEX, OWNERS, STATUS) is skipped
  F  Verify for more than 14 days (merged, never checked live): run the live check and set Done, or reopen it
Every form also reports the cards merged less than 7 days ago and still not Done (a real miss).
--summary prints the one-line CI form (tools/ci/check.sh; a warning only, the exit code is always 0).
--json prints {"ref", "total", "counts": {code: n}, "ids": {code: [TASK-N, ...]}, "recent_open": [TASK-N, ...]} for a timer or loop to read.
D matches every card of a branch group (several cards with the same `branch:`), not only one.
Standard library only. docs/backlog-howto.md, "Drift report".
"""
import argparse
import json
import re
import os
import subprocess
import sys
import time
from datetime import datetime, timezone
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from check import parse  # noqa: E402

DAYS = 3  # the In Progress rule: an unmerged branch commit in the last 3 days, or an open merge-queue entry


def git(repo, *a):
    r = subprocess.run(["git", "-C", str(repo)] + list(a), capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else ""


def boxes(text):
    m = re.search(r"<!-- AC:BEGIN -->(.*?)<!-- AC:END -->", text, re.S)
    if not m:
        return 0, 0
    items = re.findall(r"^- \[([ xX])\]", m.group(1), re.M)
    return len(items), sum(1 for i in items if i != " ")


def load(repo):
    out = []
    for f in sorted((Path(repo) / "backlog" / "tasks").glob("task-*.md")):
        text = f.read_text()
        fm = parse(f)
        if fm is None:
            continue
        tid = fm.get("id", "").upper() or "TASK-" + re.sub(r"\D.*", "", f.name[5:])
        card = fm.get("card") or fm.get("title", "").split(":", 1)[0].strip()
        total, ticked = boxes(text)
        out.append(dict(id=tid, card=card, branch=fm.get("branch", ""), status=fm.get("status", ""), total=total, ticked=ticked,
                        owns=fm["_lists"].get("owns", []), deps=[d.upper() for d in fm["_lists"].get("dependencies", [])], title=fm.get("title", ""), created=fm.get("created_date", ""), updated=fm.get("updated_date", ""), path=f,
                        mirror=fm.get("mirror", "")))
    return out


def queue_path():
    return Path(os.environ.get("D2_MERGEQ_QUEUE") or Path.home() / ".cache" / "d2-mergeq" / "queue.jsonl")


def queue_entries(path=None):
    """Last record per branch of the merge queue (read-only; {} when the file is absent). Open = status not merged/dropped."""
    out = {}
    try:
        for ln in Path(path or queue_path()).read_text().splitlines():
            try:
                d = json.loads(ln)
            except ValueError:
                continue
            if d.get("branch"):
                out[d["branch"]] = d
    except OSError:
        pass
    return out


def branch_of(t):
    return t["branch"] or ("agent/" + t["card"] if t["card"] else "")


def stamp_epoch(stamp):
    """Epoch of a card date ('2026-11-29', '2026-11-29 10:00' or ISO); 0 when empty or unparsable."""
    try:
        c = datetime.fromisoformat(str(stamp).strip().replace("Z", "+00:00"))
    except ValueError:
        return 0
    return int((c if c.tzinfo else c.replace(tzinfo=timezone.utc)).timestamp())


def last_activity(repo, ref, t):
    """Epoch of the newest sign of life of a card, 0 when NOTHING is known (callers treat 0 as unknown, never as 1970): the newest
    of an UNMERGED commit on its agent branch (local or remote), the newest commit on `ref` touching its owns paths, and its
    updated_date. A card with none of those, no branch ref and no merge of its branch on `ref` falls back to its created_date
    (a grace period for a card just started). Commits on `ref` that merely name the card never count."""
    best = 0
    br = branch_of(t)
    refs = [r for r in (br, "origin/" + br) if br and git(repo, "rev-parse", "--verify", "-q", r).strip()]
    for r in refs:
        v = git(repo, "log", "-1", "--format=%ct", r, "^" + ref).strip()
        best = max(best, int(v) if v.isdigit() else 0)
    if t.get("owns"):
        v = git(repo, "log", "-1", "--format=%ct", ref, "--", *t["owns"]).strip()
        best = max(best, int(v) if v.isdigit() else 0)
    best = max(best, stamp_epoch(t.get("updated", "")))
    merged = br and git(repo, "log", "-1", "--merges", "--format=%h", "-E", "--grep=Merge .*" + br.replace(".", r"\.") + r"\b", ref).strip()
    if not best and not refs and not merged:
        best = stamp_epoch(t.get("created", ""))
    return best


def stale(repo, ref, tasks, days=DAYS, now=None, queue=None):
    """In Progress cards with known activity older than `days` days and no open merge-queue entry: [(task, age_days, last_epoch)]."""
    now = now or time.time()
    queue = queue_entries() if queue is None else queue
    out = []
    for t in tasks:
        if t["status"] != "In Progress":  # Dark mirror cards (darkcards.py) have their own status and never match
            continue
        q = queue.get(branch_of(t))
        if q and q.get("status") not in ("merged", "dropped"):
            continue
        last = last_activity(repo, ref, t)
        if not last:  # nothing known (no commit, no card date): unknown is not stale
            continue
        if now - last > days * 86400:
            out.append((t, int((now - last) // 86400), last))
    return out


def age_days(stamp, now=None):
    """Whole days since a card date ('2026-11-29', '2026-11-29 10:00' or ISO); None when it does not parse."""
    try:
        d = datetime.fromisoformat(str(stamp).strip().replace("Z", "+00:00"))
    except ValueError:
        return None
    d = d if d.tzinfo else d.replace(tzinfo=timezone.utc)
    return int(((now or time.time()) - d.timestamp()) // 86400)


CARD_ONLY = ("backlog/", "docs/BACKLOG.md", "CHANGELOG.md", "docs/INDEX.md", "docs/OWNERS", "docs/plan/STATUS.md")


def card_only(files):
    """True when every path is a card or a generated shared file (backlog/ incl. merge-lines, BACKLOG, CHANGELOG, INDEX, OWNERS, STATUS)."""
    return bool(files) and all(f.startswith(CARD_ONLY[0]) or f in CARD_ONLY[1:] for f in files)


def merged_hits(repo, ref, tasks):
    """[(task, subject, merge_epoch, card_only)] for every merge on `ref` whose subject names a card, branch or task-N.
    card_only: the merge changed (against its first parent) only backlog/ and generated shared files, so it merged no work."""
    by_card = {t["card"]: t for t in tasks if t["card"]}
    by_branch = {}
    for t in tasks:
        if t["branch"]:
            by_branch.setdefault(t["branch"], []).append(t)
    by_id = {t["id"]: t for t in tasks}
    out = []
    for ln in git(repo, "log", ref, "--merges", "--format=%H%x09%ct%x09%s").splitlines():
        h, ct, subj = (ln.split("\t", 2) + ["", ""])[:3]
        hits = []
        for b in re.findall(r"\b(agent/[\w.-]+)", subj):
            hits += by_branch.get(b) or [by_card.get(b[len("agent/"):])]
        for n in re.findall(r"\btask-(\d+)\b", subj, re.I):
            hits.append(by_id.get("TASK-" + n))
        hits = [t for t in hits if t]
        if not hits:
            continue
        co = card_only(git(repo, "diff", "--name-only", h + "^1", h).splitlines())
        out += [(t, subj, int(ct) if ct.isdigit() else 0, co) for t in hits]
    return out


def recent_open(repo, ref, tasks=None, days=7, now=None):
    """Ids of cards whose work merged on `ref` less than `days` days ago (card-only merges excluded) and that are not Done yet."""
    repo = Path(repo)
    if ref is None or not git(repo, "rev-parse", "--verify", "-q", ref).strip():
        ref = "HEAD"
    now = now or time.time()
    ids = []
    for t, _, ct, co in merged_hits(repo, ref, load(repo) if tasks is None else tasks):
        if not co and t["status"] != "Done" and now - ct < days * 86400 and t["id"] not in ids:
            ids.append(t["id"])
    return ids


def report(repo, ref=None, days=DAYS, queue=None, c_days=14, now=None, f_days=14):
    repo = Path(repo)
    if ref is None or not git(repo, "rev-parse", "--verify", "-q", ref).strip():
        ref = "HEAD"
    tasks = load(repo)
    lines = []

    def add(code, t, msg):
        lines.append("%s %s %s [%s]: %s" % (code, t["id"], t["card"], t["status"], msg))

    for t in tasks:
        st = t["status"]
        if st in ("Proposed", "In Progress") and t["total"] and t["ticked"] == t["total"]:
            add("A", t, "all %d acceptance boxes ticked" % t["total"])
        if st == "Done" and t["ticked"] < t["total"]:
            add("B", t, "%d of %d acceptance boxes unticked" % (t["total"] - t["ticked"], t["total"]))
        if st == "In Progress" and t["owns"]:
            if not git(repo, "log", "-1", "--since=%d.days" % c_days, "--format=%h", ref, "--", *t["owns"]).strip():
                add("C", t, "no commit touching its owns paths in the last %d days" % c_days)
        if st == "Verify":
            age = age_days(t["updated"] or t["created"], now)
            if age is not None and age > f_days:
                add("F", t, "in Verify for %d days (merged, not checked live): run the live check, then -s Done with a verified: line" % age)
    for t, age, _ in stale(repo, ref, tasks, days, queue=queue):
        add("E", t, "no activity for %d days (no unmerged branch commit, not in the merge queue)" % age)
    seen = set()
    for t, subj, _, card_only in merged_hits(repo, ref, tasks):
        if card_only:
            continue
        if t["status"] not in ("Done", "Verify") and t["id"] not in seen:
            seen.add(t["id"])
            add("D", t, "merged on %s (%s) but not Done" % (ref, subj[:60]))
    return lines


def as_json(lines, ref):
    ids = {c: [ln.split()[1] for ln in lines if ln.startswith(c + " ")] for c in "ABCDEF"}
    return {"ref": ref, "total": len(lines), "counts": {c: len(v) for c, v in ids.items()}, "ids": ids}


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--repo", default=".")
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--days", type=int, default=DAYS)
    ap.add_argument("--summary", action="store_true", help="CI warning form: counts per code and the first findings, prefixed 'WARN drift'")
    ap.add_argument("--json", action="store_true", help="counts and task ids per code as one JSON object")
    a = ap.parse_args(argv)
    lines = report(a.repo, a.ref, a.days)
    if a.json:
        j = as_json(lines, a.ref)
        j["recent_open"] = recent_open(a.repo, a.ref)
        print(json.dumps(j, sort_keys=True))
        return 0
    if not a.summary:
        for ln in lines:
            print(ln)
        n = len(recent_open(a.repo, a.ref))
        if n:  # a clean tree still prints nothing
            print("merged < 7 days ago, not Done: %d" % n)
        return 0
    counts = {c: sum(1 for ln in lines if ln.startswith(c + " ")) for c in "ABCDEF"}
    print("WARN drift: %d finding(s) (A all boxes ticked but open %d, B Done with open boxes %d, C In Progress idle %d, D merged but not Done %d, E In Progress stale %d, F Verify too long %d); "
          "merged <7d ago, not Done %d; full list: python3 -I tools/backlog/drift.py" % (len(lines), counts["A"], counts["B"], counts["C"], counts["D"], counts["E"], counts["F"], len(recent_open(a.repo, a.ref))))
    for ln in lines[:5]:
        print("WARN drift: " + ln)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

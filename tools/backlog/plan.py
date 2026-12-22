#!/usr/bin/env python3
"""Read-only plan view of the backlog: what is now, next, waiting on the owner, blocked, overdue, stale, dark.

  python3 -I tools/backlog/plan.py [--lane X] [--epic CARD] [--json] [--days 14] [--ref origin/main] [--today YYYY-MM-DD]
  python3 -I tools/backlog/plan.py --write docs/plan/QUEUE.md     # generated page, do not edit by hand

Lane of a card: its `lane:` key (now next later blocked waiting-owner parked); without one an In Progress card is
`now` (also Queued), a Deferred card `parked` and anything else open `next`. A card in lane next whose branch (or id) is named by a merge commit on --ref is not next: it is listed as MERGED, OPEN BOXES (--lane merged). A card in lane next/now whose native `dependencies` are not all Done or Verify is
shown as BLOCKED (with the open ids). Done and Verify cards never appear (board.py lists Verify). STALE = In Progress or To Do whose `owns:` paths
have no commit on --ref in --days days (same test as drift.py code C). Never writes a task. Standard library only.
"""
import argparse
import json
import re
import subprocess
import sys
from datetime import date
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from check import LANES, parse  # noqa: E402
from drift import git  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]
PRIO = {"high": 0, "medium": 1, "low": 2}


def tid_num(t):
    return int(re.sub(r"\D", "", t["id"]) or 0)


def load(repo):
    out = []
    for f in sorted((Path(repo) / "backlog" / "tasks").glob("task-*.md")):
        fm = parse(f)
        if not fm or fm.get("status") in ("Done", "Verify"):
            continue
        L = fm["_lists"]
        text = f.read_text()
        lane = fm.get("lane") or {"In Progress": "now", "Queued": "now", "Deferred": "parked"}.get(fm.get("status"), "next")
        out.append(dict(
            id=fm.get("id", "").upper(), card=fm.get("card") or fm.get("title", "").split(":", 1)[0].strip(),
            title=fm.get("title", "").split(":", 1)[-1].strip(), status=fm.get("status", ""), lane=lane,
            explicit="lane" in fm, prio=fm.get("priority", "medium"), owner=",".join(L.get("assignee", [])) or "-",
            due=fm.get("due", ""), epic=fm.get("epic", ""), note=fm.get("lane_note", ""), deps=[d.upper() for d in L.get("dependencies", [])],
            boxes=len(re.findall(r"^\s*- \[[ xX]\]", text, re.M)),
            umbrella=bool(re.search(r"\bumbrella\b", text, re.I)) or "umbrella" in L.get("labels", []),
            owns=L.get("owns", []), branch=fm.get("branch", ""), updated=str(fm.get("updated_date") or fm.get("created_date", ""))[:10]))
    return out


def done_ids(repo):
    ids = set()
    for f in (Path(repo) / "backlog" / "tasks").glob("task-*.md"):
        fm = parse(f)
        if fm and fm.get("status") in ("Done", "Verify"):
            ids.add(fm.get("id", "").upper())
    return ids


def key(t):
    return (PRIO.get(t["prio"], 1), t["due"] or "9999-12-31", tid_num(t))


def merge_subjects(repo, ref):
    """Subjects of the merge commits on `ref` (one git call), lowercased."""
    return [x.lower() for x in git(repo, "log", "--merges", "--format=%s", ref).splitlines()]


def merged_on_ref(t, subjects):
    """True when a merge commit on the ref names the card's branch (`branch:` key, else agent/<card>) or the card id
    (same match as reap_stale.merged_work, without its owns-path fallback: that one also fires on cards still being worked)."""
    pats = [t["branch"] or ("agent/" + t["card"] if t["card"] else ""), t["id"].replace("TASK-", "task-")]
    for p in pats:
        if p and re.compile(r"(merge .*\b|\b)" + re.escape(p.lower()) + r"\b").search("\n".join(subjects)):
            return True
    return False


def card_only_merge(repo, ref, t):
    """True when every merge commit on `ref` that names the card changed only backlog/ files (the card itself, no work)."""
    pats = [t["branch"] or ("agent/" + t["card"] if t["card"] else ""), t["id"].replace("TASK-", "task-")]
    found = False
    for line in git(repo, "log", "--merges", "--format=%H %s", ref).splitlines():
        h, _, subj = line.partition(" ")
        if not any(p and re.search(r"(merge .*\b|\b)" + re.escape(p.lower()) + r"\b", subj.lower()) for p in pats):
            continue
        found = True
        files = git(repo, "diff", "--name-only", h + "^1", h).splitlines()
        if not files or any(not f.startswith("backlog/") for f in files):
            return False
    return found


def build(repo, today, days=14, ref="origin/main", lane=None, epic=None):
    repo = Path(repo)
    if not git(repo, "rev-parse", "--verify", "-q", ref).strip():
        ref = "HEAD"
    done = done_ids(repo)
    tasks = load(repo)
    if epic:
        tasks = [t for t in tasks if t["epic"] == epic or t["card"] == epic]
    for t in tasks:
        t["open_deps"] = [d for d in t["deps"] if d not in done]
        eff = t["lane"]
        if eff in ("now", "next") and t["open_deps"]:
            eff = "blocked"
        t["eff"] = eff
        t["age"] = max(0, (today - date.fromisoformat(t["updated"])).days) if t["updated"] else None
    sec = {k: [] for k in ("now", "next", "merged", "waiting-owner", "blocked", "later", "parked", "overdue", "stale")}
    subjects = merge_subjects(repo, ref)
    for t in sorted(tasks, key=key):
        if t["eff"] == "next" and t["status"] != "In Progress" and merged_on_ref(t, subjects):
            if t["boxes"] == 0 or t["umbrella"] or card_only_merge(repo, ref, t):
                continue
            t["eff"] = "merged"
        sec[t["eff"]].append(t)
        if t["due"] and t["due"] < today.isoformat():
            sec["overdue"].append(t)
        if t["status"] in ("In Progress", "To Do") and t["owns"] and not git(repo, "log", "-1", f"--since={days}.days", "--format=%h", ref, "--", *t["owns"]).strip():
            sec["stale"].append(t)
    if lane:
        sec = {k: (v if k == lane or lane == "all" else []) for k, v in sec.items()}
    return sec


def dark_lines(repo):
    rep = Path(repo) / "tools" / "darklaunch" / "report.py"
    if not rep.exists():
        return []
    r = subprocess.run([sys.executable, "-I", str(rep)], capture_output=True, text=True, cwd=repo)
    return [x for x in r.stdout.splitlines() if x.strip()] if r.returncode == 0 else ["(darklaunch report failed)"]


def fmt(t, extra=""):
    due = f" due {t['due']}" if t["due"] else ""
    age = f" {t['age']}d" if t["age"] is not None and t["status"] == "In Progress" else ""
    return f"  {t['id']:<9}{t['card'][:22]:<23}{t['prio'][:3]:<4}{t['owner'][:13]:<14}{t['status'][:11]:<12}{age}{due}{extra}"


def render(sec, dark, limit=12):
    out = []

    def block(title, items, extra=lambda t: "", cap=None):
        if not items:
            return
        out.append(f"{title} ({len(items)})")
        for t in items[:cap]:
            out.append(fmt(t, extra(t)))
        if cap and len(items) > cap:
            out.append(f"  ... {len(items) - cap} more (plan.py --lane {title.split()[0].lower()})")

    block("NOW", sec["now"])
    block("NEXT", sec["next"], cap=limit)
    block("MERGED, OPEN BOXES (live/follow-up)", sec["merged"], lambda t: "  work is on the main ref; close it or tick the live boxes")
    block("WAITING ON OWNER", sec["waiting-owner"], lambda t: f"  {t['note']}"[:60])
    block("BLOCKED", sec["blocked"], lambda t: "  waits for " + (" ".join(t["open_deps"]) or t["note"] or "?"))
    block("OVERDUE", sec["overdue"])
    block("STALE (no commit on owns)", sec["stale"], lambda t: f"  lane {t['lane']}")
    if sec["later"] or sec["parked"]:
        out.append(f"LATER {len(sec['later'])}, PARKED {len(sec['parked'])} (plan.py --lane later|parked)")
    if dark:
        out.append("DARK-LAUNCH")
        out += ["  " + x for x in dark[:12]]
    return out


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("--repo", default=str(ROOT))
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--days", type=int, default=14)
    ap.add_argument("--today", default=date.today().isoformat())
    ap.add_argument("--lane", choices=sorted(LANES) + ["merged", "overdue", "stale"], help="show one section in full")
    ap.add_argument("--epic")
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--write", metavar="FILE", help="write the page (generated, do not edit)")
    a = ap.parse_args(argv)
    sec = build(a.repo, date.fromisoformat(a.today), a.days, a.ref, a.lane if a.lane in LANES else None, a.epic)
    if a.lane in ("merged", "overdue", "stale"):
        sec = {k: (v if k == a.lane else []) for k, v in sec.items()}
    if a.json:
        slim = {k: [{x: t[x] for x in ("id", "card", "status", "lane", "eff", "prio", "owner", "due", "epic", "note", "open_deps", "age")} for t in v] for k, v in sec.items()}
        print(json.dumps(slim, indent=1))
        return 0
    limit = 1000 if a.lane or a.write else 12
    lines = render(sec, [] if a.lane else dark_lines(a.repo), limit)
    if a.write:
        head = ["# Queue (generated: do not edit)", "", "Generated by `python3 -I tools/backlog/plan.py --write docs/plan/QUEUE.md`; lanes and rules: docs/backlog-howto.md, \"Planning lanes\".", "", "```"]
        Path(a.write).write_text("\n".join(head + lines + ["```", ""]))
        return 0
    print(f"PLAN {a.today}" + (f"  lane={a.lane}" if a.lane else "") + (f"  epic={a.epic}" if a.epic else ""))
    print("\n".join(lines))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

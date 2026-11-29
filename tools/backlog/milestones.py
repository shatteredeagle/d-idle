#!/usr/bin/env python3
"""Where every milestone stands, and what ships dark right now.

  python3 -I tools/backlog/milestones.py [--json | --md] [--all] [--root DIR]
  python3 -I tools/backlog/milestones.py --write     rewrite docs/MILESTONES.md (status.py status --write also does, at merge)
  python3 -I tools/backlog/milestones.py --check     exit 1 when docs/MILESTONES.md is not what --write would write

First the DARK NOW section, one line per open row of the dark-launch ledger (data/darklaunch/*.json, status dark, trial,
enabled or by_design) with status, dark_since, review_by and the enable criteria, sorted by review_by. Then one line per
milestone: cards total, Done, In Progress, To Do + Proposed, percent Done, the newest card date, the open acceptance
boxes of the cards not Done, and the next three open cards (In Progress first, then To Do, then Proposed; high
priority first). Milestones whose cards are all Done are listed at the end (text output: only with --all).
Byte-stable for the same tree (no clock). Standard library only.
"""
import argparse
import json
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from check import parse  # noqa: E402
from milestone_map import load_milestones  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]
DOC = "docs/MILESTONES.md"
DARK_OPEN = ("dark", "trial", "enabled", "by_design")
NEXT_ORDER = {"In Progress": 0, "Queued": 0, "To Do": 1, "Proposed": 2}
PRIO = {"high": 0, "medium": 1, "low": 2}


def open_boxes(text):
    m = re.search(r"<!-- AC:BEGIN -->(.*?)<!-- AC:END -->", text, re.S)
    return len(re.findall(r"^- \[ \]", m.group(1), re.M)) if m else 0


def task_num(tid):
    m = re.search(r"(\d+)", tid or "")
    return int(m.group(1)) if m else 0


def cards(root):
    out = []
    for f in sorted((Path(root) / "backlog" / "tasks").glob("task-*.md")):
        fm = parse(f)
        if not fm:
            continue
        out.append({
            "id": fm.get("id", "").upper(),
            "card": fm.get("card") or fm.get("title", "").split(":", 1)[0].strip(),
            "status": fm.get("status", ""),
            "priority": fm.get("priority", ""),
            "milestone": fm.get("milestone", ""),
            "created": str(fm.get("created_date", ""))[:10],
            "open_boxes": open_boxes(f.read_text()) if fm.get("status") != "Done" else 0,
        })
    return out


def summary(root):
    """-> list of milestone dicts, active ones first (newest card first), then the finished ones."""
    names = load_milestones(Path(root) / "backlog" / "milestones")
    by = {mid: [] for mid in names}
    for c in cards(root):
        by.setdefault(c["milestone"] or "(none)", []).append(c)
    out = []
    for mid, cs in by.items():
        st = [c["status"] for c in cs]
        nxt = sorted((c for c in cs if c["status"] in NEXT_ORDER),
                     key=lambda c: (NEXT_ORDER[c["status"]], PRIO.get(c["priority"], 3), task_num(c["id"])))
        done = st.count("Done")
        out.append({
            "id": mid,
            "name": names.get(mid, "no milestone" if mid == "(none)" else f"unknown milestone {mid}"),
            "total": len(cs),
            "done": done,
            "in_progress": st.count("In Progress"),
            "queued": st.count("Queued"),
            "verify": st.count("Verify"),
            "dark": st.count("Dark"),
            "todo": st.count("To Do") + st.count("Proposed"),
            "deferred": st.count("Deferred"),
            "percent": round(100 * done / len(cs)) if cs else 0,
            "newest": max((c["created"] for c in cs), default=""),
            "open_boxes": sum(c["open_boxes"] for c in cs),
            "next": [f"{c['id']} {c['card']}" for c in nxt[:3]],
        })
    out.sort(key=lambda m: (m["total"] > 0 and m["done"] == m["total"], -int(m["newest"].replace("-", "")) if m["newest"] else 0, task_num(m["id"])))
    return out


def dark_now(root):
    d = Path(root) / "data" / "darklaunch"
    rows = [json.loads(f.read_text()) for f in sorted(d.glob("*.json"))] if d.is_dir() else []
    rows = [r for r in rows if r.get("status") in DARK_OPEN]
    return sorted(({k: r.get(k, "") for k in ("name", "status", "dark_since", "review_by", "enable_criteria", "owner")} for r in rows),
                  key=lambda r: (r["review_by"] or "9999", r["name"]))


def board_header(root=ROOT):
    """Short milestone summary lines for the top of tools/backlog/board.py (active milestones only)."""
    return [f"{m['id']} {m['name']}: {m['done']}/{m['total']} done ({m['percent']}%), {m['in_progress']} in progress, {m['queued']} queued, {m['verify']} to verify, {m['dark']} dark, {m['todo']} to do"
            for m in summary(root) if m["total"] and m["done"] < m["total"]]


def in_progress_by_milestone(root=ROOT):
    """{milestone title: ["TASK-N card", ...]} of the In Progress cards, for board.py's grouped In Progress column."""
    names = load_milestones(Path(root) / "backlog" / "milestones")
    out = {}
    for c in sorted(cards(root), key=lambda c: task_num(c["id"])):
        if c["status"] == "In Progress":
            out.setdefault(names.get(c["milestone"], "no milestone"), []).append(f"{c['id']} {c['card']}")
    return dict(sorted(out.items()))


def one_line(s, n=None):
    s = re.sub(r"\s+", " ", str(s)).strip()
    return s if n is None or len(s) <= n else s[: n - 3] + "..."


def text(ms, dark, show_all=False):
    lines = ["DARK NOW (data/darklaunch, sorted by review_by)"]
    for r in dark:
        lines.append(f"  {r['name']:<28} {r['status']:<9} since {r['dark_since'] or '?':<10} review {r['review_by'] or '?':<10} "
                     f"{one_line(r['enable_criteria'], 110)}")
    if not dark:
        lines.append("  (nothing dark)")
    lines += ["", f"{'milestone':<38} {'total':>5} {'done':>5} {'prog':>5} {'queu':>5} {'veri':>5} {'dark':>5} {'todo':>5} {'%':>4} {'newest':<10} {'boxes':>5}  next"]
    hidden = 0
    for m in ms:
        if not show_all and m["total"] and m["done"] == m["total"]:
            hidden += 1
            continue
        lines.append(f"{(m['id'] + ' ' + m['name'])[:38]:<38} {m['total']:>5} {m['done']:>5} {m['in_progress']:>5} {m['queued']:>5} {m['verify']:>5} {m['dark']:>5} {m['todo']:>5} "
                     f"{m['percent']:>3}% {m['newest']:<10} {m['open_boxes']:>5}  {', '.join(m['next']) or '-'}")
    if hidden:
        lines.append(f"({hidden} finished milestone(s) hidden, --all shows them)")
    return "\n".join(lines) + "\n"


def cell(s):
    return one_line(s).replace("|", "\\|")


def markdown(ms, dark):
    out = ["# Milestones", "",
           "> status: GENERATED by `python3 -I tools/backlog/milestones.py --write` (also run by `tools/backlog/status.py status --write`"
           " at merge); do not edit by hand. One milestone per initiative: docs/backlog-howto.md, \"Milestones: one per initiative\".", "",
           "## Dark now", "",
           "Open rows of the dark-launch ledger (data/darklaunch/*.json, the source of truth), sorted by review-by date."
           " Mirror cards: milestone Dark ledger.", "",
           "| Knob | Status | Since | Review by | Enable criteria |", "|---|---|---|---|---|"]
    out += [f"| {r['name']} | {r['status']} | {r['dark_since']} | {r['review_by']} | {cell(r['enable_criteria'])} |" for r in dark] or ["| (none) | | | | |"]
    out += ["", "## Milestones", "",
            "Active first (newest card first), then the finished ones. `boxes` = open acceptance boxes of the cards not Done.", "",
            "| Milestone | Cards | Done | In Progress | Queued | Verify | Dark | To Do / Proposed | Done % | Newest card | Boxes | Next open cards |",
            "|---|---|---|---|---|---|---|---|---|---|---|---|"]
    for m in ms:
        out.append(f"| {m['id']} {cell(m['name'])} | {m['total']} | {m['done']} | {m['in_progress']} | {m['queued']} | {m['verify']} | {m['dark']} | {m['todo']} | {m['percent']}% | "
                   f"{m['newest']} | {m['open_boxes']} | {cell(', '.join(m['next'])) or '-'} |")
    out += ["", "Look one up: `python3 -I tools/backlog/milestones.py`, `backlog milestone list`, or `backlog task list -m <id> --plain`.", ""]
    return "\n".join(out)


def write(root=ROOT):
    p = Path(root) / DOC
    new = markdown(summary(root), dark_now(root))
    if not p.exists() or p.read_text() != new:
        p.write_text(new)
        return True
    return False


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    g = ap.add_mutually_exclusive_group()
    g.add_argument("--json", action="store_true")
    g.add_argument("--md", action="store_true")
    g.add_argument("--write", action="store_true")
    g.add_argument("--check", action="store_true")
    ap.add_argument("--all", action="store_true", help="text output: also list the finished milestones")
    ap.add_argument("--root", default=str(ROOT))
    a = ap.parse_args(argv)
    ms, dark = summary(a.root), dark_now(a.root)
    if a.json:
        print(json.dumps({"dark_now": dark, "milestones": ms}, indent=1, ensure_ascii=False))
    elif a.md:
        print(markdown(ms, dark), end="")
    elif a.write:
        print(f"{DOC} " + ("rewritten" if write(a.root) else "unchanged"))
    elif a.check:
        p = Path(a.root) / DOC
        if not p.exists() or p.read_text() != markdown(ms, dark):
            print(f"{DOC} is stale: run python3 -I tools/backlog/milestones.py --write")
            return 1
        print(f"{DOC} current")
    else:
        print(text(ms, dark, a.all), end="")
    return 0


if __name__ == "__main__":
    sys.exit(main())

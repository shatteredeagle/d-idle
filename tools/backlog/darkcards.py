#!/usr/bin/env python3
"""Keep the Dark ledger milestone in step with the dark-launch ledger (data/darklaunch/<knob>.json, the source of truth).

  python3 -I tools/backlog/darkcards.py sync [--dry-run] [--root DIR]

One mirror card per ledger row (card id `dark-<knob>`, milestone `Dark ledger`, `mirror: darklaunch`):
  - dark, trial, enabled (on a sandbox, not graduated): status In Progress, label `dark`
  - by_design (a permanent default the owner gates): status Deferred, labels `dark` and `by-design`
  - default-on, retired: status Done, box ticked, no `dark` label
A mirror card is created for every row that is not default-on or retired; a row that graduates or retires updates its
existing mirror card. Cards that name the knob in `knob:` (ship: dark cards) carry the `dark` label while the row is
open. Only status, labels, the box and the `result:` line are rewritten; edit the ledger, never the mirror card.
tools/darklaunch/ledger.py status runs this after it writes a status word. Standard library only.
"""
import argparse
import json
import re
import sys
from datetime import datetime, timezone
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from check import parse  # noqa: E402
from milestone_map import load_milestones  # noqa: E402

ROOT = Path(__file__).resolve().parents[2]
MILESTONE = "Dark ledger"
OPEN = ("dark", "trial", "enabled")
CLOSED = ("default-on", "retired")
STATUS = {"dark": "In Progress", "trial": "In Progress", "enabled": "In Progress", "by_design": "Deferred",
          "default-on": "Done", "retired": "Done"}
WATCH_PREFIXES = ("watch.",)


def ledger(root):
    d = Path(root) / "data" / "darklaunch"
    return [json.loads(f.read_text()) for f in sorted(d.glob("*.json"))] if d.is_dir() else []


def labels_for(row, current=()):
    """Labels of a mirror card (or, with current, of a ship: dark card) for this ledger row."""
    st = row.get("status")
    keep = [x for x in current if x not in ("dark", "by-design")]
    if not current:
        keep = ["watch" if row["name"].startswith(WATCH_PREFIXES) else "bot", "feature"]
    if st in OPEN or st == "by_design":
        keep.append("dark")
    if st == "by_design":
        keep.append("by-design")
    return keep


def q(v):
    return '"' + str(v).replace("\\", "\\\\").replace('"', '\\"').replace("\n", " ") + '"'


def new_card(tid, row, mid, now):
    st = row.get("status")
    status = STATUS.get(st, "In Progress")
    labels = labels_for(row)
    done = status == "Done"
    result = f"\nresult: {q('ledger row ' + st + ', synced from data/darklaunch by darkcards.py (not verified live)')}" if done else ""
    assignee = "user" if row.get("owner") == "owner" else "credit-runner"
    lines = [
        "---",
        f"id: TASK-{tid}",
        f"title: 'dark-{row['name']}: dark-launch knob {row['name']} (ledger mirror)'",
        f"status: {status}",
        "assignee:",
        f"  - {assignee}",
        f"created_date: '{now}'",
        "labels:",
        *[f"  - {x}" for x in labels],
        f"milestone: {mid}",
        "dependencies: []",
        "priority: medium",
        f"card: {q('dark-' + row['name'])}",
        "mirror: darklaunch",
        "knob:",
        f"  - {q(row['name'])}",
        "owns:",
        f"  - {q('data/darklaunch/' + row['name'] + '.json')}",
        "exclusive: []",
        "contracts: []" + result,
        "---",
        "",
        "## Description",
        "",
        "<!-- SECTION:DESCRIPTION:BEGIN -->",
        "Size: S",
        "",
        f"Mirror of data/darklaunch/{row['name']}.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. "
        f"Built by: {row.get('built_by', 'U')}. Why off: {row.get('why_off', 'U')} "
        f"Enable criteria: {row.get('enable_criteria', 'U')} Review by: {row.get('review_by', 'U')}.",
        "<!-- SECTION:DESCRIPTION:END -->",
        "",
        "## Acceptance Criteria",
        "<!-- AC:BEGIN -->",
        f"- [{'x' if done else ' '}] #1 the ledger row graduates (default-on, knob deleted) or retires",
        "<!-- AC:END -->",
        "",
    ]
    return "\n".join(lines)


def set_fm(text, key, value):
    """Set a scalar front matter key (add it before the closing --- when absent)."""
    m = re.match(r"(---\n)(.*?\n)(---\n)", text, re.S)
    fm = m.group(2)
    line = f"{key}: {value}\n"
    if re.search(rf"^{key}:.*\n", fm, re.M):
        fm = re.sub(rf"^{key}:.*\n", lambda _: line, fm, count=1, flags=re.M)
    else:
        fm += line
    return m.group(1) + fm + text[m.end(2):]


def set_labels(text, labels):
    m = re.match(r"(---\n)(.*?\n)(---\n)", text, re.S)
    fm = m.group(2)
    block = "labels:\n" + "".join(f"  - {x}\n" for x in labels) if labels else "labels: []\n"
    fm, n = re.subn(r"^labels:(?: \[\])?\n(?:\s+- .*\n)*", lambda _: block, fm, count=1, flags=re.M)
    if not n:
        fm += block
    return m.group(1) + fm + text[m.end(2):]


def tick(text, done):
    return re.sub(r"^- \[[ xX]\] #1 ", f"- [{'x' if done else ' '}] #1 ", text, count=1, flags=re.M)


def next_id(root):
    n = 0
    for d in ("backlog/tasks", "backlog/archive/tasks", "backlog/completed"):
        for f in (Path(root) / d).glob("task-*.md"):
            m = re.match(r"task-(\d+)", f.name)
            if m:
                n = max(n, int(m.group(1)))
    return n + 1


def slug(s):
    return re.sub(r"[^A-Za-z0-9.]+", "-", s).strip("-")


def sync(root=ROOT, write=True, now=None):
    """-> list of change lines. Creates and updates mirror cards; adds or drops `dark` on ship: dark cards."""
    root = Path(root)
    tasks = root / "backlog" / "tasks"
    mid = {t: i for i, t in load_milestones(root / "backlog" / "milestones").items()}.get(MILESTONE)
    if not mid:
        raise SystemExit(f"darkcards: no milestone {MILESTONE!r} in backlog/milestones")
    rows = {r["name"]: r for r in ledger(root) if r.get("name")}
    cards = [(f, parse(f)) for f in sorted(tasks.glob("task-*.md"))]
    mirrors = {fm.get("card"): (f, fm) for f, fm in cards if fm and fm.get("mirror") == "darklaunch"}
    now = now or datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    out, nid = [], next_id(root)
    for name, row in sorted(rows.items()):
        st = row.get("status")
        key = "dark-" + name
        if key not in mirrors:
            if st in CLOSED:
                continue
            path = tasks / f"task-{nid} - {slug(key)}-ledger-mirror.md"
            out.append(f"create TASK-{nid} {key} ({st})")
            if write:
                path.write_text(new_card(nid, row, mid, now))
            nid += 1
            continue
        f, fm = mirrors[key]
        text = f.read_text()
        status = STATUS.get(st, "In Progress")
        new = set_labels(set_fm(text, "status", status), labels_for(row, fm["_lists"].get("labels", []) or ["bot", "feature"]))
        new = tick(new, status == "Done")
        if status == "Done" and not fm.get("result"):
            new = set_fm(new, "result", q(f"ledger row {st}, synced from data/darklaunch by darkcards.py (not verified live)"))
        if new != text:
            out.append(f"update {fm.get('id', f.name)} {key} -> {status} ({st})")
            if write:
                f.write_text(new)
    for f, fm in cards:
        if not fm or fm.get("mirror") == "darklaunch":
            continue
        knobs = fm["_lists"].get("knob") or ([fm["knob"]] if fm.get("knob", "").strip() else [])
        if fm.get("ship") != "dark" or not knobs:
            continue
        is_open = any(rows.get(k, {}).get("status") in OPEN + ("by_design",) for k in knobs)
        labels = fm["_lists"].get("labels", [])
        want = [x for x in labels if x != "dark"] + (["dark"] if is_open and fm.get("status") != "Done" else [])
        if want != labels:
            out.append(f"label {fm.get('id', f.name)} {fm.get('card', '')} dark={'on' if 'dark' in want else 'off'}")
            if write:
                f.write_text(set_labels(f.read_text(), want))
    return out


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("cmd", choices=["sync"])
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--root", default=str(ROOT))
    a = ap.parse_args(argv)
    lines = sync(a.root, write=not a.dry_run)
    for ln in lines:
        print(ln)
    print(f"darkcards: {len(lines)} change(s)" + (" (dry run)" if a.dry_run else ""))
    return 0


if __name__ == "__main__":
    sys.exit(main())

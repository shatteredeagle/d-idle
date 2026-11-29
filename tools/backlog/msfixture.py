"""Test fixture: a throwaway repo with backlog/milestones, backlog/tasks and data/darklaunch (used by the milestone tests)."""
import json
import shutil
import tempfile
from pathlib import Path

MILESTONES = {"m-0": "Gate 2 pass", "m-5": "Vault tabs", "m-10": "Backlog and merge tooling", "m-13": "Dark ledger",
              "m-19": "Watch screen and UI", "m-21": "Bot core and arbiter"}


def card(n, title, status="Done", labels=("bot", "feature"), milestone=None, extra="", boxes=("[x] a",), created="2026-11-20"):
    ms = f"milestone: {milestone}\n" if milestone else ""
    lab = "".join(f"  - {x}\n" for x in labels)
    ac = "".join(f"- {b[:3]} #{k} {b[4:]}\n" for k, b in enumerate(boxes, 1))
    return (f"---\nid: TASK-{n}\ntitle: '{title}'\nstatus: {status}\nassignee:\n  - credit-runner\ncreated_date: '{created}T10:00:00Z'\n"
            f"labels:\n{lab}{ms}dependencies: []\npriority: medium\ncard: \"{title.split(':')[0]}\"\nowns:\n  - \"x/\"\n{extra}---\n\n"
            f"## Description\n\n<!-- SECTION:DESCRIPTION:BEGIN -->\nSize: S\n\nwhy\n<!-- SECTION:DESCRIPTION:END -->\n\n"
            f"## Acceptance Criteria\n<!-- AC:BEGIN -->\n{ac}<!-- AC:END -->\n")


def repo(test, cards=(), rows=()):
    d = Path(tempfile.mkdtemp())
    test.addCleanup(shutil.rmtree, d)
    (d / "backlog" / "tasks").mkdir(parents=True)
    (d / "backlog" / "milestones").mkdir()
    (d / "data" / "darklaunch").mkdir(parents=True)
    (d / "docs").mkdir()
    for mid, t in MILESTONES.items():
        (d / "backlog" / "milestones" / f"{mid} - x.md").write_text(f"---\nid: {mid}\ntitle: \"{t}\"\n---\n\n## Description\n\nx\n")
    for n, text in cards:
        (d / "backlog" / "tasks" / f"task-{n} - c.md").write_text(text)
    for r in rows:
        (d / "data" / "darklaunch" / (r["name"] + ".json")).write_text(json.dumps(r))
    return d


def row(name, status, review_by="2026-12-09", since="2026-11-20", crit="drill green", owner="coordinator"):
    return {"name": name, "built_by": "x", "dark_since": since, "why_off": "risky.", "enable_criteria": crit,
            "owner": owner, "review_by": review_by, "status": status}

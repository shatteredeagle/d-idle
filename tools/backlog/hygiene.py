#!/usr/bin/env python3
"""Backlog hygiene report with a ratchet baseline (docs/process/backlog-hygiene.md). Read-only; never edits a card.

  python3 -I tools/backlog/hygiene.py [--repo DIR] [--ref origin/main] [--json]   report, exit 0
  python3 -I tools/backlog/hygiene.py --check                                     exit 1 when a count is above the baseline
  python3 -I tools/backlog/hygiene.py --write-baseline                            write tools/backlog/hygiene-baseline.json

Each metric prints its count and the first 10 task ids. "Open" means any status except Done. The baseline holds counts only;
a count may fall, never rise (a metric missing from the baseline counts as baseline 0). Standard library only.
"""
import argparse
import json
import re
import subprocess
import sys
import time
from collections import defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import check as cardcheck  # noqa: E402
import drift  # noqa: E402
import importlib.util  # noqa: E402

_spec = importlib.util.spec_from_file_location("lanes_check", HERE.parent / "lanes" / "check.py")
lanes_check = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(lanes_check)

BASELINE = HERE / "hygiene-baseline.json"
VERIFY_DAYS, PROPOSED_DAYS, PROGRESS_DAYS = 21, 60, 7

METRICS = [  # (key, description)
    ("no_lane_label", "open cards without a lane-* label"),
    ("lane_mismatch", "open cards whose lane-* label disagrees with the lane of their owns"),
    ("verify_old_unchecked", "Verify cards older than %d days with no live_check: or controls:" % VERIFY_DAYS),
    ("verify_all_ticked", "Verify cards with every acceptance box ticked (should be Done)"),
    ("done_unticked", "Done cards with unticked boxes and no partial: true"),
    ("stale_proposed", "Proposed or To Do cards untouched for %d days" % PROPOSED_DAYS),
    ("dead_dependency", "open cards waiting on a dependency that is Done, missing or Deferred"),
    ("in_progress_idle", "In Progress cards with no unmerged agent branch, or no commit for %d days" % PROGRESS_DAYS),
    ("waiting_no_question", "waiting-owner cards without a lane_note question"),
    ("parked_no_note", "Deferred or parked cards without lane_note"),
    ("duplicate_titles", "open cards sharing a title with another open card"),
    ("empty_owns", "open cards with empty owns:"),
    ("scheme", "label-scheme gaps check.py does not fail (no lane: key, Deferred not parked)"),
]


def git(repo, *a):
    r = subprocess.run(["git", "-C", str(repo)] + list(a), capture_output=True, text=True)
    return r.stdout if r.returncode == 0 else ""


def load(repo):
    """drift.load plus the raw keys the metrics need."""
    out = []
    for t in drift.load(repo):
        fm = cardcheck.parse(t["path"]) or {}
        labels = fm["_lists"].get("labels", []) if fm else []
        t.update(labels=labels, lane=fm.get("lane", ""), lane_note=fm.get("lane_note", ""), live_check=fm.get("live_check", ""),
                 controls=fm.get("controls", ""), partial=fm.get("partial", "").lower() == "true", has_owns="owns" in (fm.get("_lists") or {}) or "owns" in fm)
        out.append(t)
    return out


def card_age(t, now):
    for k in ("updated", "created"):
        a = drift.age_days(t.get(k, ""), now)
        if a is not None:
            return a
    return None


def lane_of_owns(owns, rules):
    return {lanes_check.match(o, rules)[0] for o in owns} & set(lanes_check.CODE + ("core",))


def compute(tasks, rules, ref_fns, now=None):
    """-> {metric: [TASK-N, ...]}. ref_fns: touched(t) -> days since the card file changed or None; idle(t) -> bool for In Progress."""
    now = now or time.time()
    res = {k: [] for k, _ in METRICS}
    ids = {t["id"]: t for t in tasks}
    by_title = defaultdict(list)
    for t in tasks:
        st, i = t["status"], t["id"]
        lane_labels = [x for x in t["labels"] if x.startswith("lane-")]
        if st != "Done":
            if not lane_labels:
                res["no_lane_label"].append(i)
            elif t["owns"]:
                lanes = lane_of_owns(t["owns"], rules)
                if lanes and not {x[5:] for x in lane_labels} & lanes:
                    res["lane_mismatch"].append(i)
            if not t["owns"]:
                res["empty_owns"].append(i)
            if t["lane"] == "waiting-owner" and not t["lane_note"]:
                res["waiting_no_question"].append(i)
            if (st == "Deferred" or t["lane"] == "parked") and not t["lane_note"]:
                res["parked_no_note"].append(i)
            if not t["lane"] or (st == "Deferred" and t["lane"] != "parked"):
                res["scheme"].append(i)
            if any(d not in ids or ids[d]["status"] in ("Done", "Deferred") for d in t["deps"]):
                res["dead_dependency"].append(i)
            by_title[re.sub(r"\s+", " ", t["title"]).strip().lower()].append(i)
        if st == "Verify":
            a = card_age(t, now)
            if a is not None and a > VERIFY_DAYS and not (t["live_check"] or t["controls"]):
                res["verify_old_unchecked"].append(i)
            if t["total"] and t["ticked"] == t["total"]:
                res["verify_all_ticked"].append(i)
        if st == "Done" and t["total"] > t["ticked"] and not t["partial"]:
            res["done_unticked"].append(i)
        if st in ("Proposed", "To Do"):
            d = ref_fns["touched"](t)
            if d is not None and d > PROPOSED_DAYS:
                res["stale_proposed"].append(i)
        if st == "In Progress" and ref_fns["idle"](t):
            res["in_progress_idle"].append(i)
    res["duplicate_titles"] = sorted(i for v in by_title.values() if len(v) > 1 for i in v)
    return res


def git_fns(repo, ref, now):
    queue = drift.queue_entries()

    stamps = {}  # one pass over history: newest commit time per card file (a per-file git log takes minutes on 3000 cards)
    cur = 0
    for ln in git(repo, "log", "--format=%ct", "--name-only", ref, "--", "backlog/tasks").splitlines():
        if ln.isdigit():
            cur = int(ln)
        elif ln and ln not in stamps:
            stamps[ln] = cur

    def touched(t):
        v = stamps.get(str(t["path"].relative_to(repo)))
        return int((now - v) // 86400) if v else None

    def idle(t):
        br = drift.branch_of(t)
        q = queue.get(br)
        if q and q.get("status") not in ("merged", "dropped"):
            return False
        refs = [r for r in (br, "origin/" + br) if br and git(repo, "rev-parse", "--verify", "-q", r).strip()]
        if not any(git(repo, "log", "-1", "--format=%h", r, "^" + ref).strip() for r in refs):
            return True
        last = drift.last_activity(repo, ref, t)
        return bool(last) and now - last > PROGRESS_DAYS * 86400

    return {"touched": touched, "idle": idle}


def report(repo, ref=None, now=None):
    repo = Path(repo).resolve()
    now = now or time.time()
    if ref is None or not git(repo, "rev-parse", "--verify", "-q", ref).strip():
        ref = "HEAD"
    rules, _ = lanes_check.load(str(repo / "tools" / "lanes" / "lanes.tsv")) if (repo / "tools" / "lanes" / "lanes.tsv").exists() else ([], [])
    return compute(load(repo), rules, git_fns(repo, ref, now), now)


def worse(res, baseline):
    return [(k, len(res[k]), baseline.get(k, 0)) for k, _ in METRICS if len(res[k]) > baseline.get(k, 0)]


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--repo", default=str(HERE.parent.parent))
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--baseline", default=str(BASELINE))
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--check", action="store_true")
    ap.add_argument("--write-baseline", action="store_true")
    a = ap.parse_args(argv)
    res = report(a.repo, a.ref)
    counts = {k: len(res[k]) for k, _ in METRICS}
    if a.write_baseline:
        Path(a.baseline).write_text(json.dumps(counts, indent=2) + "\n")
        print("baseline written: " + a.baseline)
        return 0
    try:
        base = json.loads(Path(a.baseline).read_text())
    except (OSError, ValueError):
        base = {}
    if a.json:
        print(json.dumps({"counts": counts, "baseline": base, "ids": {k: res[k][:10] for k, _ in METRICS}}, indent=1))
    else:
        for k, desc in METRICS:
            b = base.get(k)
            print("%-22s %5d%s  %s" % (k, counts[k], "" if b is None else " (baseline %d)" % b, desc))
            if res[k]:
                print("    " + " ".join(res[k][:10]) + (" ..." if len(res[k]) > 10 else ""))
    bad = worse(res, base)
    for k, n, b in bad:
        print("WORSE hygiene %s: %d > baseline %d" % (k, n, b))
    if a.check:
        if bad:
            print("backlog hygiene FAILED: fix the new cards, or (coordinator only) re-ratchet with --write-baseline after a cleanup")
            return 1
        print("backlog hygiene ok (no metric above baseline)")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))

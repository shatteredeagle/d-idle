#!/usr/bin/env python3
"""Backlog hygiene report with a ratchet baseline (docs/process/backlog-hygiene.md). Read-only; never edits a card.

  python3 -I tools/backlog/hygiene.py [--repo DIR] [--ref origin/main] [--json]   report, exit 0
  python3 -I tools/backlog/hygiene.py --check [--vs origin/main]                  WARN-ONLY delta (owner 2027-01-01): prints WARN, exit 0, when a metric is worse than
                                                                                   the --vs ref; --strict or HYGIENE_STRICT=1 restores exit 1
  python3 -I tools/backlog/hygiene.py --check-baseline                            WARN-ONLY reference: exit 1 when a count is above the committed baseline
  python3 -I tools/backlog/hygiene.py --write-baseline                            write tools/backlog/hygiene-baseline.json

Each metric prints its count and the first 10 task ids. "Open" means any status except Done. The committed baseline holds counts
only (a metric missing from it counts as 0) and is only the warn-only reference (.github/workflows/hygiene-baseline.yml); the
blocking gate is the delta against the base ref, so a branch is judged on what it adds, not on how far main has drifted.
The clock-driven metrics (CLOCK_METRICS) read the wall clock, local queue files and local branch refs that a CI clone lacks: they
are enforced in the delta only on the worker host (queue file present, or HYGIENE_CLOCK=1) and are report-only elsewhere
(HYGIENE_CLOCK=0 forces report-only). Standard library only.
"""
import argparse
import json
import re
import os
import subprocess
import sys
import tempfile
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
# Metrics that move with the clock or with local state (queue file, branch refs): report-only unless clock_enforced().
CLOCK_METRICS = ("verify_old_unchecked", "stale_proposed", "in_progress_idle")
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
                 controls=fm.get("controls", ""), card=fm.get("card", "").strip("'\" "), partial=fm.get("partial", "").lower() == "true", has_owns="owns" in (fm.get("_lists") or {}) or "owns" in fm)
        out.append(t)
    return out


def live_open(root):
    """Labels ('TASK-n card') with an open row in docs/live-checks.md (ops auto_done.py live_rows writes them; the last column says open)."""
    p = Path(root) / "docs" / "live-checks.md"
    out = set()
    if p.exists():
        for ln in p.read_text(encoding="utf-8").splitlines():
            c = [x.strip() for x in ln.strip().strip("|").split("|")]
            if ln.startswith("|") and len(c) >= 5 and c[0].startswith("TASK-") and c[-1] == "open":
                out.add(c[0])
    return out


def card_age(t, now):
    for k in ("updated", "created"):
        a = drift.age_days(t.get(k, ""), now)
        if a is not None:
            return a
    return None


def lane_of_owns(owns, rules):
    return {lanes_check.match(o, rules)[0] for o in owns} & set(lanes_check.CODE + ("core",))


def compute(tasks, rules, ref_fns, now=None, live=()):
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
                if not t["card"].startswith("epic-"):  # epics are lane-agnostic (docs/backlog-howto.md, owner 2026-12-17)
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
            if t["total"] and t["ticked"] == t["total"] and "%s %s" % (i, t.get("card", "")) not in live:  # a live-checks row keeps a play-change card in Verify on purpose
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


def git_fns(repo, ref, now, root=None):
    root = Path(root or repo)
    queue = drift.queue_entries()

    stamps = {}  # one pass over history: newest commit time per card file (a per-file git log takes minutes on 3000 cards)
    cur = 0
    for ln in git(repo, "log", "--format=%ct", "--name-only", ref, "--", "backlog/tasks").splitlines():
        if ln.isdigit():
            cur = int(ln)
        elif ln and ln not in stamps:
            stamps[ln] = cur

    def touched(t):
        v = stamps.get(str(t["path"].relative_to(root)))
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


def resolve(repo, ref):
    return ref if ref and git(repo, "rev-parse", "--verify", "-q", ref + "^{commit}").strip() else None


def report(repo, ref=None, now=None, root=None, hist=None):
    """Metrics of the card tree at `root` (default: repo's working tree); `ref` is the history the clock metrics read."""
    repo = Path(repo).resolve()
    root = Path(root).resolve() if root else repo
    now = now or time.time()
    ref = resolve(repo, hist or ref) or "HEAD"
    lanes_tsv = root / "tools" / "lanes" / "lanes.tsv"
    rules, _ = lanes_check.load(str(lanes_tsv)) if lanes_tsv.exists() else ([], [])
    return compute(load(root), rules, git_fns(repo, ref, now, root), now, live_open(root))


def base_report(repo, vs, now=None, hist=None):
    """Metrics of the tree at git ref `vs`, exported to a temp dir and judged by this same code in this same environment."""
    repo = Path(repo).resolve()
    with tempfile.TemporaryDirectory() as tmp:
        arc = subprocess.run(["git", "-C", str(repo), "archive", vs, "backlog/tasks", "tools/lanes/lanes.tsv"], capture_output=True)
        if arc.returncode != 0:  # lanes.tsv absent at that ref: card files alone
            arc = subprocess.run(["git", "-C", str(repo), "archive", vs, "backlog/tasks"], capture_output=True)
        if arc.returncode != 0:
            raise RuntimeError("git archive %s failed: %s" % (vs, arc.stderr.decode(errors="replace").strip()))
        subprocess.run(["tar", "-x", "-C", tmp], input=arc.stdout, check=True)
        return report(repo, vs, now, root=tmp, hist=hist or vs)


def worse(res, baseline, skip=()):
    return [(k, len(res[k]), baseline.get(k, 0)) for k, _ in METRICS if k not in skip and len(res[k]) > baseline.get(k, 0)]


def clock_enforced():
    """Clock metrics gate only on the worker host (it has the merge-queue file and the agent branch refs they read)."""
    v = os.environ.get("HYGIENE_CLOCK")
    if v in ("0", "1"):
        return v == "1"
    return drift.queue_path().exists()


def delta(res, base_res, enforce_clock=None):
    """-> (blocking [(metric, n, base_n)], report_only [(metric, n, base_n)]): metrics where this tree is worse than the base."""
    ec = clock_enforced() if enforce_clock is None else enforce_clock
    base = {k: len(base_res[k]) for k, _ in METRICS}
    skip = () if ec else CLOCK_METRICS
    blocking = [w for w in worse(res, base) if w[0] not in skip]
    info = [w for w in worse(res, base) if w[0] in skip]
    return blocking, info


def worse_summary(blocking, res, base_res, vs):
    """One line naming each worse metric and its first ten card ids that the fork point does not have (else the first ten of the metric)."""
    parts = []
    for k, n, b in blocking:
        new = [i for i in res[k] if i not in set(base_res[k])] or res[k]
        parts.append("%s %d > %d (%s%s)" % (k, n, b, " ".join(new[:10]), " ..." if len(new) > 10 else ""))
    return "this branch makes a metric worse than its fork point with %s: %s" % (vs, "; ".join(parts))


def strict():
    return os.environ.get("HYGIENE_STRICT") == "1"


def check_delta(a, res, counts, base):
    vs = resolve(a.repo, a.vs)
    if not vs and resolve(a.repo, "main"):
        vs = "main"
        print("WARN hygiene: %s not found; using the local ref main" % a.vs)
    if not vs:
        print("WARN hygiene: base ref %s not found; falling back to the committed baseline (clock metrics report-only)" % a.vs)
        bad = worse(res, base, skip=CLOCK_METRICS)
        for k, n, b in bad:
            print("WORSE hygiene %s: %d > committed baseline %d" % (k, n, b))
        return 1 if bad else 0
    # The base is the commit the branch forked from, not the current tip of --vs: cards main fixed or broke after the fork are not
    # this branch's doing. In the merge gate HEAD already contains main, so merge-base == origin/main and nothing changes there.
    mb = git(a.repo, "merge-base", "HEAD", vs).strip()
    if not mb:
        print("WARN hygiene: no merge-base with %s; comparing with its tree" % vs)
        mb = vs
    if mb == git(a.repo, "rev-parse", "HEAD").strip() and not git(a.repo, "status", "--porcelain", "--", "backlog/tasks").strip():
        print("backlog hygiene ok (HEAD is on %s: nothing to compare)" % vs)
        return 0
    now = time.time()
    res = report(a.repo, vs, now)
    base_res = base_report(a.repo, mb, now, hist=vs)
    blocking, info = delta(res, base_res)
    for k, n, b in info:
        print("INFO hygiene %s: %d > %d on %s (clock metric, report-only here)" % (k, n, b, vs))
    for k, n, b in blocking:
        print("WORSE hygiene %s: %d > %d on %s" % (k, n, b, vs))
    if blocking:
        print("%s: %s; fix the cards it touches (docs/process/backlog-hygiene.md)" % (
            "backlog hygiene FAILED" if strict() else "WARN backlog hygiene (warn-only, HYGIENE_STRICT=1 blocks)",
            worse_summary(blocking, res, base_res, vs)))
        return 1
    print("backlog hygiene ok (no metric worse than the fork point with %s)" % vs)
    return 0


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--repo", default=str(HERE.parent.parent))
    ap.add_argument("--ref", default="origin/main")
    ap.add_argument("--baseline", default=str(BASELINE))
    ap.add_argument("--json", action="store_true")
    ap.add_argument("--check", action="store_true", help="blocking delta gate against --vs")
    ap.add_argument("--check-baseline", action="store_true", help="warn-only reference: compare with the committed baseline")
    ap.add_argument("--strict", action="store_true", help="--check exits 1 on a worse metric (same as HYGIENE_STRICT=1); default is warn, exit 0")
    ap.add_argument("--vs", default="origin/main", help="base ref of the delta gate (default origin/main)")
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
    if a.check:
        if a.strict:
            os.environ["HYGIENE_STRICT"] = "1"
        rc = check_delta(a, res, counts, base)
        if rc and not strict():
            print("WARN backlog hygiene: a metric is worse (see WORSE lines above); warn-only in the merge queue, exit 0")
            return 0
        return rc
    skip = () if clock_enforced() else CLOCK_METRICS
    bad = worse(res, base, skip=skip)
    for k, n, b in bad:
        print("WORSE hygiene %s: %d > baseline %d" % (k, n, b))
    for k, n, b in worse(res, base):
        if k in skip:
            print("INFO hygiene %s: %d > baseline %d (clock metric, report-only here)" % (k, n, b))
    if a.check_baseline:
        if bad:
            print("backlog hygiene (committed baseline) is above the reference; warn-only, the blocking gate is the delta (--check)")
            return 1
        print("backlog hygiene ok (no metric above the committed baseline)")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
